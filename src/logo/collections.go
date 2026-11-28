package logo

import "strings"

// regrouper, compter, memoriser : des tables indexees par la cle structurelle des
// valeurs (cf keyOf). l'ordre des resultats est celui de la premiere apparition

// au-dela, un cache de MEMORISE a sans doute perdu le controle (cle qui change a
// chaque appel) : on s'arrete avant de remplir la memoire
const maxMemoEntries = maxArrayCells

// une valeur gardee par MEMORISE, avec sa cle : un tableau-cle reste ainsi vivant
// (sa cle est son adresse, cf keyOf)
type memoEntry struct {
	key, val Value
}

// elements a regrouper ou compter : membres d'une liste ou d'un tableau,
// caracteres d'un mot
func groupItems(v Value) ([]Value, error) {
	if items, ok := seqValues(v); ok {
		return items, nil
	}
	out := []Value{}
	for _, d := range iterDatums(v) {
		x, err := datumToValue(d)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, nil
}

// regroupe items selon la cle de chacun (keys) : rend les groupes dans l'ordre de
// premiere apparition, chacun avec la cle de son premier membre
func (i *Interp) groupBy(items, keys []Value) ([]Value, [][]Value, error) {
	index := map[string]int{}
	var heads []Value
	var groups [][]Value
	for k, v := range items {
		if i.brk.Load() {
			return nil, nil, ErrInterrompu
		}
		key, err := keyOf(keys[k])
		if err != nil {
			return nil, nil, err
		}
		g, ok := index[key]
		if !ok {
			g = len(groups)
			index[key] = g
			heads = append(heads, keys[k])
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], v)
	}
	return heads, groups, nil
}

func (i *Interp) registerCollections() {
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}

	// REGROUPE liste [ cle ] : range les elements par cle (:? = element) et rend
	// [ [cle1 [elements...]] [cle2 [...]] ... ]
	op(2, func(in *Interp, a []Value) (Value, error) {
		items, err := groupItems(a[0])
		if err != nil {
			return Value{}, err
		}
		tmpl, err := templateArg(a[1])
		if err != nil {
			return Value{}, err
		}
		keys, err := in.templateKeys(items, tmpl)
		if err != nil {
			return Value{}, err
		}
		heads, groups, err := in.groupBy(items, keys)
		if err != nil {
			return Value{}, err
		}
		out := make([]Datum, len(groups))
		for k, g := range groups {
			out[k] = Datum{Kind: DList, List: []Datum{valueToDatum(heads[k]), valueToDatum(valuesToList(g))}}
		}
		return ListValue(out), nil
	}, "REGROUPE")

	// FREQUENCES liste : combien de fois chaque element apparait, en
	// [ [element nombre] ... ]. sur un mot, compte ses caracteres
	op(1, func(in *Interp, a []Value) (Value, error) {
		items, err := groupItems(a[0])
		if err != nil {
			return Value{}, err
		}
		heads, groups, err := in.groupBy(items, items)
		if err != nil {
			return Value{}, err
		}
		out := make([]Datum, len(groups))
		for k, g := range groups {
			out[k] = Datum{Kind: DList, List: []Datum{valueToDatum(heads[k]), valueToDatum(intResultFromInt64(int64(len(g))))}}
		}
		return ListValue(out), nil
	}, "FREQUENCES")

	// MEMORISE nom cle [ expr ] : la valeur deja calculee pour cle dans le cache nom,
	// sinon celle du gabarit, gardee pour la prochaine fois. une erreur n'est pas
	// gardee. dans une procedure recursive, chaque cas n'est calcule qu'une fois
	op(3, func(in *Interp, a []Value) (Value, error) {
		name, err := toWord(a[0])
		if err != nil {
			return Value{}, err
		}
		key, err := keyOf(a[1])
		if err != nil {
			return Value{}, err
		}
		tmpl, err := templateArg(a[2])
		if err != nil {
			return Value{}, err
		}
		cache := in.memos[strings.ToUpper(name)]
		if e, ok := cache[key]; ok {
			return e.val, nil
		}
		v, err := in.evalExpr(tmpl)
		if err != nil {
			return Value{}, err
		}
		// le gabarit a pu vider ou remplir le cache entre-temps : on le reprend
		cache = in.memos[strings.ToUpper(name)]
		if cache == nil {
			cache = map[string]memoEntry{}
			in.memos[strings.ToUpper(name)] = cache
		}
		if len(cache) >= maxMemoEntries {
			return Value{}, errPlusDePlace
		}
		cache[key] = memoEntry{a[1], v}
		return v, nil
	}, "MEMORISE")

	// VIDEMEMO nom : oublie tout ce que MEMORISE a garde dans le cache nom
	// (a faire avant de traiter d'autres donnees avec le meme cache)
	i.register(cmd(1, func(in *Interp, a []Value) error {
		name, err := toWord(a[0])
		if err != nil {
			return err
		}
		delete(in.memos, strings.ToUpper(name))
		return nil
	}), "VIDEMEMO")
}
