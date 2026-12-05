package logo

import "fmt"

// plafond d'INTERVALLE : une liste d'un million d'entiers pese deja ~90 Mo.
// au-dela, REPETEPOUR parcourt les memes valeurs sans construire de liste
const maxIntervalle = 1_000_000

// INTERVALLE debut fin (pas) : les entiers de debut a fin compris, de pas en pas
func intervalle(a []Value) (Value, error) {
	debut, err := intArg(a[0])
	if err != nil {
		return Value{}, err
	}
	fin, err := intArg(a[1])
	if err != nil {
		return Value{}, err
	}
	pas := 1
	if len(a) > 2 {
		if pas, err = intArg(a[2]); err != nil {
			return Value{}, err
		}
		if pas == 0 {
			return Value{}, &badData{"0"}
		}
	}
	// nombre d'elements en non signe : fin - debut ne deborde pas
	var ecart, upas uint64
	switch {
	case pas > 0 && fin >= debut:
		ecart, upas = uint64(fin)-uint64(debut), uint64(pas)
	case pas < 0 && fin <= debut:
		ecart, upas = uint64(debut)-uint64(fin), uint64(-(pas+1))+1
	default:
		return ListValue(nil), nil // sens oppose au pas : liste vide
	}
	q := ecart / upas // n = q + 1 deborderait sur tout l'int64
	if q >= maxIntervalle {
		return Value{}, fmt.Errorf("INTERVALLE TROP GRAND")
	}
	out := make([]Datum, q+1)
	v := int64(debut)
	for k := range out {
		out[k] = valueToDatum(intResultFromInt64(v))
		v += int64(pas) // le dernier pas peut deborder : il n'est jamais lu
	}
	return ListValue(out), nil
}

// TROUVE liste [ condition ] : le premier element pour lequel la condition (:? =
// l'element) rend VRAI, ou la liste vide. on s'arrete au premier trouve
func (in *Interp) trouve(seq, tmpl Value) (Value, error) {
	if seq.Kind != KList && seq.Kind != KArray {
		return Value{}, &badData{seq.String()}
	}
	if tmpl.Kind != KList {
		return Value{}, &badData{tmpl.String()}
	}
	for _, d := range iterDatums(seq) {
		if in.brk.Load() {
			return Value{}, ErrInterrompu
		}
		v, err := datumToValue(d)
		if err != nil {
			return Value{}, err
		}
		in.pushSlots(map[string]Value{"?": v})
		r, err := in.evalExpr(tmpl.List)
		in.popSlot()
		if err != nil {
			return Value{}, err
		}
		if r.IsTrue() {
			return v, nil
		}
	}
	return ListValue(nil), nil
}

func (i *Interp) registerIntervalles() {
	i.register((&primitive{name: "INTERVALLE", arity: 2, reporter: true, variadic: true,
		fn: func(in *Interp, a []Value) (Value, error) { return intervalle(a) }}).argRange(2, 3), "INTERVALLE")
	i.register(&primitive{name: "TROUVE", arity: 2, reporter: true,
		fn: func(in *Interp, a []Value) (Value, error) { return in.trouve(a[0], a[1]) }}, "TROUVE")
}
