package logo

import "strings"

// ensembles nommes, globaux comme les listes de proprietes : des elements sans
// doublon, compares comme EGAL? (casse ignoree, nombres par valeur : cle keyOf,
// la meme que MEMORISE et ACCESSIBLES). appartenance en temps constant, ordre
// d'ajout garde. RAZ les vide, VE non
type ensemble struct {
	index map[string]bool
	items []Value
}

// au-dela, un ensemble a sans doute perdu le controle : on s'arrete avant de
// remplir la memoire (meme plafond que MEMORISE)
const maxEnsemble = maxArrayCells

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
		if len(e.items) >= maxEnsemble {
			return errPlusDePlace
		}
		e.index[key] = true
		e.items = append(e.items, a[1])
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
		return valuesToList(e.items), nil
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
		delete(in.ensembles, name)
		return nil
	}), "VIDEENSEMBLE")
}
