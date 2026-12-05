package logo

import "strings"

// ensembles nommes, globaux comme les listes de proprietes : des elements sans
// doublon, compares par la cle keyOf (celle de MEMORISE et ACCESSIBLES : casse
// ignoree, nombres par valeur, listes element par element, un tableau seul par
// identite). appartenance en temps constant, ordre d'ajout garde. RAZ les vide,
// VE non
type ensemble struct {
	index    map[string]bool
	items    []Value
	octets   int  // taille des cles, pour le budget commun
	tableaux bool // un element est une liste contenant un tableau
}

// budget commun a tous les ensembles : au-dela, un programme a sans doute perdu
// le controle, on s'arrete avant de remplir la memoire
const (
	maxEnsemble        = maxArrayCells // elements
	maxOctetsEnsembles = 256 << 20     // octets de cles
)

// une liste qui contient un tableau (a n'importe quelle profondeur) : sa cle
// suit le contenu du tableau, que FIXEITEM peut changer
func listeAvecTableau(ds []Datum, depth int) bool {
	if depth >= maxDataDepth {
		return false
	}
	for _, d := range ds {
		switch {
		case d.Kind == DArray && d.Arr != nil:
			return true
		case d.Kind == DList && listeAvecTableau(d.List, depth+1):
			return true
		}
	}
	return false
}

// copie dont les tableaux contenus sont recopies : l'ensemble garde l'etat vu a
// l'ajout, et ce qu'il rend ne permet pas de le modifier
func figeListe(v Value) Value {
	return ListValue(deepCopyDatums(v.List, map[*Array]*Array{}))
}

func (i *Interp) registerEnsembles() {
	nomEnsemble := func(v Value) (string, error) {
		name, err := toWord(v)
		if err != nil {
			return "", err
		}
		return strings.ToUpper(name), nil
	}

	// AJOUTEENSEMBLE nom valeur : sans effet si la valeur y est deja
	i.register(cmd(2, func(in *Interp, a []Value) error {
		name, err := nomEnsemble(a[0])
		if err != nil {
			return err
		}
		key, err := keyOf(a[1])
		if err != nil {
			return err
		}
		e := in.ensembles[name]
		if e == nil {
			e = &ensemble{index: map[string]bool{}}
			in.ensembles[name] = e
		}
		if e.index[key] {
			return nil
		}
		if in.ensElements >= maxEnsemble || in.ensOctets+len(key) > maxOctetsEnsembles {
			return errPlusDePlace
		}
		v := a[1]
		if v.Kind == KList && listeAvecTableau(v.List, 0) {
			v, e.tableaux = figeListe(v), true
		}
		e.index[key] = true
		e.items = append(e.items, v)
		e.octets += len(key)
		in.ensElements++
		in.ensOctets += len(key)
		return nil
	}), "AJOUTEENSEMBLE")

	// DANSENSEMBLE? nom valeur : VRAI si la valeur est dans l'ensemble
	i.register(&primitive{arity: 2, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		name, err := nomEnsemble(a[0])
		if err != nil {
			return Value{}, err
		}
		key, err := keyOf(a[1])
		if err != nil {
			return Value{}, err
		}
		e := in.ensembles[name]
		return BoolValue(e != nil && e.index[key]), nil
	}}, "DANSENSEMBLE?")

	// ENSEMBLE nom : les elements, dans l'ordre d'ajout ([] si l'ensemble est vide)
	i.register(&primitive{arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		name, err := nomEnsemble(a[0])
		if err != nil {
			return Value{}, err
		}
		e := in.ensembles[name]
		if e == nil {
			return ListValue(nil), nil
		}
		if !e.tableaux {
			return valuesToList(e.items), nil
		}
		items := make([]Value, len(e.items))
		for k, v := range e.items {
			if v.Kind == KList && listeAvecTableau(v.List, 0) {
				v = figeListe(v)
			}
			items[k] = v
		}
		return valuesToList(items), nil
	}}, "ENSEMBLE")

	// TAILLEENSEMBLE nom : le nombre d'elements
	i.register(&primitive{arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		name, err := nomEnsemble(a[0])
		if err != nil {
			return Value{}, err
		}
		n := 0
		if e := in.ensembles[name]; e != nil {
			n = len(e.items)
		}
		return intResultFromInt64(int64(n)), nil
	}}, "TAILLEENSEMBLE")

	// VIDEENSEMBLE nom : oublie tous les elements
	i.register(cmd(1, func(in *Interp, a []Value) error {
		name, err := nomEnsemble(a[0])
		if err != nil {
			return err
		}
		if e := in.ensembles[name]; e != nil {
			in.ensElements -= len(e.items)
			in.ensOctets -= e.octets
			delete(in.ensembles, name)
		}
		return nil
	}), "VIDEENSEMBLE")
}
