package logo

import (
	"strconv"
	"time"
)

// le temps : MILLISECONDES et CHRONOMETRE lisent une horloge qui ne fait
// qu'avancer (pas de saut au changement d'heure ni a minuit) ; HEURE et DATE
// donnent l'heure et le jour du calendrier

// millisecondes ecoulees depuis le demarrage de l'interpreteur
func (i *Interp) millisecondes() int64 {
	return time.Since(i.debut).Milliseconds()
}

// TEXTEDUREE ms : [1 MIN 23 S 456 MS], de la plus grande unite non nulle jusqu'aux
// millisecondes
func texteDuree(v Value) (Value, error) {
	n, err := toNumber(v)
	if err != nil || n < 0 || n != n || n > 1e15 {
		return Value{}, nAimePas(v)
	}
	ms := int64(n)
	unites := []struct {
		nom string
		val int64
	}{{"H", 3600000}, {"MIN", 60000}, {"S", 1000}, {"MS", 1}}
	var out []Datum
	for _, u := range unites {
		q := ms / u.val
		ms -= q * u.val
		if q == 0 && out == nil && u.nom != "MS" {
			continue
		}
		out = append(out, Datum{Kind: DNumber, Num: float64(q), Text: strconv.FormatInt(q, 10)},
			Datum{Kind: DWord, Text: u.nom})
	}
	return ListValue(out), nil
}

func entiers(ns ...int) Value {
	out := make([]Datum, len(ns))
	for k, n := range ns {
		out[k] = valueToDatum(intResultFromInt64(int64(n)))
	}
	return ListValue(out)
}

func (i *Interp) registerTemps() {
	i.register(&primitive{arity: 0, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		return intResultFromInt64(in.millisecondes()), nil
	}}, "MILLISECONDES")

	// CHRONOMETRE [ instructions ] : execute les instructions et rend leur duree en
	// millisecondes. une erreur (ou STOP) dans le bloc passe, sans duree
	i.register(&primitive{arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		if a[0].Kind != KList {
			return Value{}, nAimePas(a[0])
		}
		t0 := time.Now()
		if _, err := in.evalCode(a[0].List, false); err != nil {
			return Value{}, err
		}
		return intResultFromInt64(time.Since(t0).Milliseconds()), nil
	}}, "CHRONOMETRE")

	i.register(&primitive{arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		return texteDuree(a[0])
	}}, "TEXTEDUREE")

	// HEURE : [heures minutes secondes] ; DATE : [jour mois annee]
	i.register(&primitive{arity: 0, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		t := time.Now()
		return entiers(t.Hour(), t.Minute(), t.Second()), nil
	}}, "HEURE")
	i.register(&primitive{arity: 0, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		t := time.Now()
		return entiers(t.Day(), int(t.Month()), t.Year()), nil
	}}, "DATE")
}
