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
	n := uint64(longueur(seq)) // controle avant de convertir un tableau
	if n < 2 {
		return ListValue(nil), nil
	}
	if n > 2*maxCombinaisons || n*(n-1)/2 > maxCombinaisons {
		return Value{}, fmt.Errorf("TROP DE PAIRES")
	}
	ds := iterDatums(seq)
	out := make([]Datum, 0, n*(n-1)/2)
	for i := range ds {
		for _, b := range ds[i+1:] {
			out = append(out, Datum{Kind: DList, List: []Datum{ds[i], b}})
		}
	}
	return ListValue(out), nil
}

// nombre d'elements d'une liste ou d'un tableau
func longueur(v Value) int {
	if v.Kind == KArray {
		return len(v.Arr.Items)
	}
	return len(v.List)
}

// PRODUITCARTESIEN liste n : les n-uplets d'elements de la liste ;
// (PRODUITCARTESIEN l1 l2 ...) : un element de chaque liste. ordre du
// dictionnaire, le dernier element varie le plus vite. tailles controlees
// avant toute conversion
func produitCartesien(a []Value) (Value, error) {
	trop := fmt.Errorf("PRODUIT CARTESIEN TROP GRAND")
	puissance := len(a) == 2 && a[1].Kind != KList && a[1].Kind != KArray
	sources := a
	if puissance {
		sources = a[:1]
	}
	for _, v := range sources {
		if v.Kind != KList && v.Kind != KArray {
			return Value{}, &badData{v.String()}
		}
	}
	var k int          // elements par n-uplet
	total := uint64(1) // nombre de n-uplets
	if puissance {
		n, err := intArg(a[1])
		if err != nil {
			return Value{}, err
		}
		if n < 0 {
			return Value{}, &badData{a[1].String()}
		}
		l := uint64(longueur(a[0]))
		switch {
		case n == 0:
			return ListValue([]Datum{{Kind: DList}}), nil
		case l == 0:
			return ListValue(nil), nil
		case n > maxCasesCombinaisons:
			return Value{}, trop
		}
		for range n {
			if total > maxCombinaisons/l {
				return Value{}, trop
			}
			total *= l
		}
		k = n
	} else {
		for _, v := range a { // un facteur vide, ou qu'il soit : aucun n-uplet
			if longueur(v) == 0 {
				return ListValue(nil), nil
			}
		}
		for _, v := range a {
			if l := uint64(longueur(v)); total > maxCombinaisons/l {
				return Value{}, trop
			}
			total *= uint64(longueur(v))
		}
		k = len(a)
	}
	if total*uint64(k) > maxCasesCombinaisons {
		return Value{}, trop
	}
	facteurs := make([][]Datum, k)
	if puissance {
		ds := iterDatums(a[0])
		for j := range facteurs {
			facteurs[j] = ds
		}
	} else {
		for j, v := range a {
			facteurs[j] = iterDatums(v)
		}
	}
	out := make([]Datum, 0, total)
	pos := make([]int, k)
	for {
		t := make([]Datum, k)
		for j, f := range facteurs {
			t[j] = f[pos[j]]
		}
		out = append(out, Datum{Kind: DList, List: t})
		j := k - 1
		for ; j >= 0; j-- { // compteur : le dernier rang avance, avec retenue
			if pos[j]++; pos[j] < len(facteurs[j]) {
				break
			}
			pos[j] = 0
		}
		if j < 0 {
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
