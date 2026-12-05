package logo

import "fmt"

// plafond des combinaisons construites d'un coup (PAIRES...) : un million de
// petites listes, comme INTERVALLE
const maxCombinaisons = 1_000_000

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

func (i *Interp) registerCombinaisons() {
	i.register(&primitive{arity: 1, reporter: true,
		fn: func(in *Interp, a []Value) (Value, error) { return paires(a[0]) }}, "PAIRES")
}
