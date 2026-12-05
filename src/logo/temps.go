package logo

import (
	"fmt"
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

// duree en millisecondes entieres : positive, au plus 1e15 (31 000 ans)
func dureeMs(v Value) (int64, error) {
	n, err := toNumber(v)
	if err != nil || n < 0 || n != n || n > 1e15 {
		return 0, nAimePas(v)
	}
	return int64(n), nil
}

// DUREEHMS ms : 08:00:00.000 ; les heures ne repartent pas a 0 apres 24
func dureeHMS(v Value) (Value, error) {
	ms, err := dureeMs(v)
	if err != nil {
		return Value{}, err
	}
	return WordValue(fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)), nil
}

// TEXTEDUREE ms : [1 MIN 23 S 456 MS], de la plus grande unite non nulle jusqu'aux
// millisecondes
func texteDuree(v Value) (Value, error) {
	ms, err := dureeMs(v)
	if err != nil {
		return Value{}, err
	}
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
	i.register(&primitive{arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		return dureeHMS(a[0])
	}}, "DUREEHMS")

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
