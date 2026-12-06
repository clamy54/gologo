package logo

import "strings"

// groupes nommes (union-find) : REUNIS "nom a b met a et b dans le meme groupe,
// avec tout ce qui etait deja relie a l'un ou a l'autre. elements compares par
// keyOf, comme les ensembles, avec le meme budget. RAZ les vide, VE non
type groupesNommes struct {
	index    map[string]int
	vals     []Value
	parent   []int
	taille   []int
	nb       int // nombre de groupes
	octets   int
	tableaux bool // un element est une liste contenant un tableau
}

func (g *groupesNommes) chef(k int) int {
	for g.parent[k] != k {
		g.parent[k] = g.parent[g.parent[k]]
		k = g.parent[k]
	}
	return k
}

// le numero de v, ajoute seul dans son groupe s'il est nouveau
func (i *Interp) membreGroupe(g *groupesNommes, v Value, key string) (int, error) {
	if k, ok := g.index[key]; ok {
		return k, nil
	}
	if i.ensElements >= maxEnsemble || i.ensOctets+len(key) > maxOctetsEnsembles {
		return 0, errPlusDePlace
	}
	if v.Kind == KList && listeAvecTableau(v.List, 0) {
		v, g.tableaux = figeListe(v), true
	}
	k := len(g.vals)
	g.index[key] = k
	g.vals = append(g.vals, v)
	g.parent = append(g.parent, k)
	g.taille = append(g.taille, 1)
	g.nb++
	g.octets += len(key)
	i.ensElements++
	i.ensOctets += len(key)
	return k, nil
}

// ce que rend un groupe : une copie, pour qu'on ne puisse pas le modifier
func (g *groupesNommes) valeur(k int) Value {
	v := g.vals[k]
	if g.tableaux && v.Kind == KList && listeAvecTableau(v.List, 0) {
		return figeListe(v)
	}
	return v
}

func (i *Interp) registerGroupes() {
	nomGroupes := func(v Value) (string, error) {
		name, err := toWord(v)
		if err != nil {
			return "", err
		}
		return strings.ToUpper(name), nil
	}
	// le groupe nomme et la cle de v ; g nil si aucun groupe de ce nom
	lis := func(in *Interp, a []Value) (*groupesNommes, string, error) {
		name, err := nomGroupes(a[0])
		if err != nil {
			return nil, "", err
		}
		key, err := keyOf(a[1])
		if err != nil {
			return nil, "", err
		}
		return in.groupes[name], key, nil
	}
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}

	// REUNIS nom a b : un seul groupe pour a, b et ce qui leur etait relie
	i.register(cmd(3, func(in *Interp, a []Value) error {
		name, err := nomGroupes(a[0])
		if err != nil {
			return err
		}
		ka, err := keyOf(a[1])
		if err != nil {
			return err
		}
		kb, err := keyOf(a[2])
		if err != nil {
			return err
		}
		// tout ou rien : la place des nouveaux membres avant d'en ajouter un
		g := in.groupes[name]
		nouveaux, octets := 0, 0
		for n, k := range []string{ka, kb} {
			if n == 1 && kb == ka {
				break
			}
			if g != nil {
				if _, ok := g.index[k]; ok {
					continue
				}
			}
			nouveaux++
			octets += len(k)
		}
		if nouveaux > 0 && (in.ensElements+nouveaux > maxEnsemble || in.ensOctets+octets > maxOctetsEnsembles) {
			return errPlusDePlace
		}
		if g == nil {
			g = &groupesNommes{index: map[string]int{}}
			in.groupes[name] = g
		}
		x, err := in.membreGroupe(g, a[1], ka)
		if err != nil {
			return err
		}
		y, err := in.membreGroupe(g, a[2], kb)
		if err != nil {
			return err
		}
		x, y = g.chef(x), g.chef(y)
		if x == y {
			return nil
		}
		if g.taille[x] < g.taille[y] {
			x, y = y, x
		}
		g.parent[y] = x
		g.taille[x] += g.taille[y]
		g.nb--
		return nil
	}), "REUNIS")

	// MEMEGROUPE? nom a b : VRAI si a et b sont relies (une valeur l'est a elle-meme)
	op(3, func(in *Interp, a []Value) (Value, error) {
		g, ka, err := lis(in, a[:2])
		if err != nil {
			return Value{}, err
		}
		kb, err := keyOf(a[2])
		if err != nil {
			return Value{}, err
		}
		if ka == kb {
			return BoolValue(true), nil
		}
		if g == nil {
			return BoolValue(false), nil
		}
		x, ok1 := g.index[ka]
		y, ok2 := g.index[kb]
		return BoolValue(ok1 && ok2 && g.chef(x) == g.chef(y)), nil
	}, "MEMEGROUPE?")

	// GROUPE nom a : les membres du groupe de a, dans l'ordre ou ils sont arrives ;
	// [a] si a n'a jamais ete relie
	op(2, func(in *Interp, a []Value) (Value, error) {
		g, key, err := lis(in, a)
		if err != nil {
			return Value{}, err
		}
		if g == nil {
			return valuesToList([]Value{a[1]}), nil
		}
		k, ok := g.index[key]
		if !ok {
			return valuesToList([]Value{a[1]}), nil
		}
		c := g.chef(k)
		out := make([]Value, 0, g.taille[c])
		for m := range g.vals {
			if m&0xfff == 0xfff && in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			if g.chef(m) == c {
				out = append(out, g.valeur(m))
			}
		}
		return valuesToList(out), nil
	}, "GROUPE")

	// TAILLEGROUPE nom a : le nombre de membres du groupe de a (1 si a est seul)
	op(2, func(in *Interp, a []Value) (Value, error) {
		g, key, err := lis(in, a)
		if err != nil {
			return Value{}, err
		}
		n := 1
		if g != nil {
			if k, ok := g.index[key]; ok {
				n = g.taille[g.chef(k)]
			}
		}
		return intResultFromInt64(int64(n)), nil
	}, "TAILLEGROUPE")

	// GROUPES nom : tous les groupes, chacun dans l'ordre d'arrivee, dans l'ordre
	// de leur premier membre
	op(1, func(in *Interp, a []Value) (Value, error) {
		name, err := nomGroupes(a[0])
		if err != nil {
			return Value{}, err
		}
		g := in.groupes[name]
		if g == nil {
			return ListValue(nil), nil
		}
		rang := map[int]int{}
		var out [][]Datum
		for m := range g.vals {
			if m&0xfff == 0xfff && in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			c := g.chef(m)
			r, ok := rang[c]
			if !ok {
				r = len(out)
				rang[c] = r
				out = append(out, nil)
			}
			out[r] = append(out[r], valueToDatum(g.valeur(m)))
		}
		res := make([]Datum, len(out))
		for k, l := range out {
			res[k] = Datum{Kind: DList, List: l}
		}
		return ListValue(res), nil
	}, "GROUPES")

	// NBGROUPES nom : le nombre de groupes
	op(1, func(in *Interp, a []Value) (Value, error) {
		name, err := nomGroupes(a[0])
		if err != nil {
			return Value{}, err
		}
		n := 0
		if g := in.groupes[name]; g != nil {
			n = g.nb
		}
		return intResultFromInt64(int64(n)), nil
	}, "NBGROUPES")

	// VIDEGROUPES nom : oublie tous les groupes de ce nom
	i.register(cmd(1, func(in *Interp, a []Value) error {
		name, err := nomGroupes(a[0])
		if err != nil {
			return err
		}
		if g := in.groupes[name]; g != nil {
			in.ensElements -= len(g.vals)
			in.ensOctets -= g.octets
			delete(in.groupes, name)
		}
		return nil
	}), "VIDEGROUPES")
}
