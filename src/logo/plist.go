package logo

import "strings"

// une propriete d'objet (nom tel que donne, valeur). gardees dans l'ordre
// d'insertion pour que PLIST soit deterministe
type propEntry struct {
	name Value   // nom de propriete tel que donne (mot, casse preservee, ou liste)
	key  propIdx // cle de comparaison, cf propKey
	val  Value
	gone bool // effacee par EFPROP (la place est reprise au prochain tassement)
}

// les proprietes d'un objet : la liste dans l'ordre d'insertion, plus un index
// nom -> rang. PROP/DONNEPROP en temps constant, meme avec des milliers de
// proprietes (un objet sert souvent de dictionnaire)
type propList struct {
	entries []propEntry
	index   map[propIdx]int
	dead    int // entrees effacees encore presentes dans entries
}

// upperKey rend la cle d'objet en MAJUSCULES, mais sans allouer quand c'est
// inutile : un nom deja sans minuscule ASCII (chiffres, "75-70-1", "ABC"...) est
// rendu tel quel. ToUpper n'est appele que s'il y a une minuscule ou du non-ASCII.
// dans les boucles serrees qui s'en servent comme d'un dictionnaire, ca evite
// une allocation a chaque PROP/DONNEPROP.
func upperKey(s string) string {
	for k := 0; k < len(s); k++ {
		c := s[k]
		if (c >= 'a' && c <= 'z') || c >= 0x80 {
			return strings.ToUpper(s)
		}
	}
	return s
}

// cle d'une propriete : un mot (le mot en MAJ, comme toujours) ou une liste, par
// exemple des coordonnees [3 4] (cle structurelle, cf keyOf). list separe les
// deux domaines : aucun mot ne peut prendre la cle d'une liste
type propIdx struct {
	list bool
	key  string
}

func propKey(v Value) (Value, propIdx, error) {
	if v.Kind == KList {
		k, err := keyOf(v)
		if err != nil {
			return Value{}, propIdx{}, err
		}
		return v, propIdx{true, k}, nil
	}
	w, err := toWord(v)
	if err != nil {
		return Value{}, propIdx{}, err
	}
	return WordValue(w), propIdx{false, upperKey(w)}, nil
}

// la valeur de propKey sur objKey (cle d'objet deja repliee en MAJ)
func (i *Interp) getProp(objKey string, propKey propIdx) (Value, bool) {
	pl := i.plists[objKey]
	if pl == nil {
		return Value{}, false
	}
	k, ok := pl.index[propKey]
	if !ok {
		return Value{}, false
	}
	return pl.entries[k].val, true
}

// pose propKey=val sur objKey : remplace, ou ajoute en fin d'ordre
func (i *Interp) setProp(objKey string, name Value, propKey propIdx, val Value) {
	pl := i.plists[objKey]
	if pl == nil {
		pl = &propList{index: map[propIdx]int{}}
		i.plists[objKey] = pl
	}
	if k, ok := pl.index[propKey]; ok {
		pl.entries[k].val = val
		return
	}
	pl.index[propKey] = len(pl.entries)
	pl.entries = append(pl.entries, propEntry{name: name, key: propKey, val: val})
}

// efface propKey de objKey. plus aucune prop -> l'objet disparait
func (i *Interp) remProp(objKey string, propKey propIdx) {
	pl := i.plists[objKey]
	if pl == nil {
		return
	}
	k, ok := pl.index[propKey]
	if !ok {
		return
	}
	delete(pl.index, propKey)
	pl.entries[k] = propEntry{gone: true}
	pl.dead++
	if len(pl.index) == 0 {
		delete(i.plists, objKey)
		return
	}
	// plus de la moitie de places mortes : on tasse (cout amorti constant)
	if pl.dead > len(pl.entries)/2 {
		live := make([]propEntry, 0, len(pl.index))
		for _, e := range pl.entries {
			if !e.gone {
				pl.index[e.key] = len(live)
				live = append(live, e)
			}
		}
		pl.entries, pl.dead = live, 0
	}
}

func (i *Interp) registerPlist() {
	// DONNEPROP obj prop valeur (PPROP) : pose prop=valeur sur obj
	// remplace si elle existe, sinon ajout en fin de liste
	i.register(cmd(3, func(in *Interp, a []Value) error {
		obj, err := toWord(a[0])
		if err != nil {
			return err
		}
		name, pk, err := propKey(a[1])
		if err != nil {
			return err
		}
		in.setProp(upperKey(obj), name, pk, a[2])
		return nil
	}), "DONNEPROP")

	// PROP obj prop (GPROP) : valeur de prop sur obj, ou [ ] si absente
	i.register(&primitive{name: "PROP", arity: 2, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		obj, err := toWord(a[0])
		if err != nil {
			return Value{}, err
		}
		_, pk, err := propKey(a[1])
		if err != nil {
			return Value{}, err
		}
		if v, ok := in.getProp(upperKey(obj), pk); ok {
			return v, nil
		}
		return ListValue(nil), nil
	}}, "PROP")

	// EFPROP obj prop (REMPROP) : efface prop de obj. plus aucune prop -> l'objet disparait
	i.register(cmd(2, func(in *Interp, a []Value) error {
		obj, err := toWord(a[0])
		if err != nil {
			return err
		}
		_, pk, err := propKey(a[1])
		if err != nil {
			return err
		}
		in.remProp(upperKey(obj), pk)
		return nil
	}), "EFPROP")

	// LISTEPROP obj (PLIST) : rend [ prop1 val1 prop2 val2 ... ], ou [ ] si rien
	i.register(&primitive{name: "LISTEPROP", arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		obj, err := toWord(a[0])
		if err != nil {
			return Value{}, err
		}
		pl := in.plists[upperKey(obj)]
		if pl == nil {
			return ListValue(nil), nil
		}
		items := make([]Datum, 0, len(pl.index)*2)
		for _, e := range pl.entries {
			if !e.gone {
				items = append(items, valueToDatum(e.name), valueToDatum(e.val))
			}
		}
		return ListValue(items), nil
	}}, "LISTEPROP")

	// ACTUALISE obj prop defaut [ expr ] : recalcule prop sur obj d'apres sa valeur
	// actuelle (:?), ou defaut si elle n'existe pas encore. un compteur :
	// ACTUALISE "VUS :MOT 0 [ :? + 1 ]. si le gabarit echoue, rien ne change
	i.register(cmd(4, func(in *Interp, a []Value) error {
		obj, err := toWord(a[0])
		if err != nil {
			return err
		}
		name, pk, err := propKey(a[1])
		if err != nil {
			return err
		}
		tmpl, err := templateArg(a[3])
		if err != nil {
			return err
		}
		key := upperKey(obj)
		cur, ok := in.getProp(key, pk)
		if !ok {
			cur = a[2]
		}
		v, err := in.evalTemplate(tmpl, map[string]Value{"?": cur})
		if err != nil {
			return err
		}
		in.setProp(key, name, pk, v)
		return nil
	}), "ACTUALISE")
}
