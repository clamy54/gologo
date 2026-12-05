package logo

import "fmt"

// plafond des combinaisons construites d'un coup (PAIRES, PRODUITCARTESIEN) :
// un million de petites listes, comme INTERVALLE
const (
	maxCombinaisons      = 1_000_000
	maxCasesCombinaisons = 4_000_000 // elements de tous les n-uplets
)

// PAIRES liste : les paires [a b] d'elements a des positions differentes, a
// avant b dans la liste. n elements donnent n(n-1)/2 paires
func paires(seq Value) (Value, error) {
	if seq.Kind != KList && seq.Kind != KArray {
		return Value{}, &badData{seq.String()}
	}
	ds := iterDatums(seq)
	n := uint64(len(ds))
	if n < 2 {
		return ListValue(nil), nil
	}
	if n*(n-1)/2 > maxCombinaisons {
		return Value{}, fmt.Errorf("TROP DE PAIRES")
	}
	out := make([]Datum, 0, n*(n-1)/2)
	for i := range ds {
		for _, b := range ds[i+1:] {
			out = append(out, Datum{Kind: DList, List: []Datum{ds[i], b}})
		}
	}
	return ListValue(out), nil
}

// PRODUITCARTESIEN liste n : les n-uplets d'elements de la liste ;
// (PRODUITCARTESIEN l1 l2 ...) : un element de chaque liste. ordre du
// dictionnaire, le dernier element varie le plus vite
func produitCartesien(a []Value) (Value, error) {
	var facteurs [][]Datum
	if len(a) == 2 && a[1].Kind != KList && a[1].Kind != KArray {
		if a[0].Kind != KList && a[0].Kind != KArray {
			return Value{}, &badData{a[0].String()}
		}
		n, err := intArg(a[1])
		if err != nil {
			return Value{}, err
		}
		if n < 0 {
			return Value{}, &badData{a[1].String()}
		}
		ds := iterDatums(a[0])
		switch {
		case n > 0 && len(ds) == 0:
			return ListValue(nil), nil
		case n > maxCasesCombinaisons, len(ds) > 1 && n >= 64: // avant d'allouer
			return Value{}, fmt.Errorf("PRODUIT CARTESIEN TROP GRAND")
		}
		facteurs = make([][]Datum, n)
		for k := range facteurs {
			facteurs[k] = ds
		}
	} else {
		for _, v := range a {
			if v.Kind != KList && v.Kind != KArray {
				return Value{}, &badData{v.String()}
			}
			facteurs = append(facteurs, iterDatums(v))
		}
	}
	// nombre de n-uplets et de cases, bornes avant de construire
	total := uint64(1)
	for _, f := range facteurs {
		if len(f) == 0 {
			return ListValue(nil), nil
		}
		total *= uint64(len(f))
		if total > maxCombinaisons {
			return Value{}, fmt.Errorf("PRODUIT CARTESIEN TROP GRAND")
		}
	}
	if total*uint64(len(facteurs)) > maxCasesCombinaisons {
		return Value{}, fmt.Errorf("PRODUIT CARTESIEN TROP GRAND")
	}
	out := make([]Datum, 0, total)
	pos := make([]int, len(facteurs))
	for {
		t := make([]Datum, len(facteurs))
		for k, f := range facteurs {
			t[k] = f[pos[k]]
		}
		out = append(out, Datum{Kind: DList, List: t})
		k := len(pos) - 1
		for ; k >= 0; k-- { // compteur : le dernier rang avance, avec retenue
			if pos[k]++; pos[k] < len(facteurs[k]) {
				break
			}
			pos[k] = 0
		}
		if k < 0 {
			return ListValue(out), nil
		}
	}
}

func (i *Interp) registerCombinaisons() {
	i.register(&primitive{arity: 1, reporter: true,
		fn: func(in *Interp, a []Value) (Value, error) { return paires(a[0]) }}, "PAIRES")
	i.register((&primitive{name: "PRODUITCARTESIEN", arity: 2, reporter: true, variadic: true,
		fn: func(in *Interp, a []Value) (Value, error) { return produitCartesien(a) }}).argRange(1, 0), "PRODUITCARTESIEN")
}
