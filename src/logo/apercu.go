package logo

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// apercu d'une valeur pour un message d'erreur : une liste entre crochets, un
// mot ou une liste vide visibles ("" et []), et une taille bornee pendant
// l'ecriture (une liste qui se partage elle-meme s'ecrirait en temps
// exponentiel : on s'arrete avant)

const maxApercu = 120 // octets, avant "..."

type apercuW struct {
	b     strings.Builder
	reste int
	coupe bool
}

func (w *apercuW) ecris(s string) bool {
	if w.coupe {
		return false
	}
	if len(s) > w.reste {
		k := w.reste
		for k > 0 && !utf8.RuneStart(s[k]) {
			k--
		}
		w.b.WriteString(s[:k])
		w.b.WriteString("...")
		w.coupe = true
		return false
	}
	w.b.WriteString(s)
	w.reste -= len(s)
	return true
}

func apercu(v Value) string {
	w := &apercuW{reste: maxApercu}
	switch v.Kind {
	case KWord:
		if v.Word == "" {
			return `""`
		}
		w.ecris(v.Word)
	case KList:
		w.liste(v.List, 0, "[", "]")
	case KArray:
		w.tableau(v.Arr, 0)
	default:
		w.ecris(v.String())
	}
	return w.b.String()
}

func (w *apercuW) liste(ds []Datum, depth int, ouvre, ferme string) {
	if depth >= maxDataDepth {
		w.ecris(ouvre + "..." + ferme)
		return
	}
	if !w.ecris(ouvre) {
		return
	}
	for k, d := range ds {
		if k > 0 && !w.ecris(" ") {
			return
		}
		w.datum(d, depth+1)
		if w.coupe {
			return
		}
	}
	w.ecris(ferme)
}

func (w *apercuW) datum(d Datum, depth int) {
	switch d.Kind {
	case DList, DGroup:
		w.liste(d.List, depth, "[", "]")
	case DArray:
		if d.Arr != nil {
			w.tableau(d.Arr, depth)
			return
		}
		w.liste(d.List, depth, "{", "}")
		if d.Origin != 1 {
			w.ecris("@" + strconv.Itoa(d.Origin))
		}
	default:
		w.ecris(d.str(depth))
	}
}

// comme Array.str : les listes contenues s'ecrivent sans crochets
func (w *apercuW) tableau(a *Array, depth int) {
	if depth >= maxDataDepth {
		w.ecris("{...}")
		return
	}
	if !w.ecris("{") {
		return
	}
	for k, e := range a.Items {
		if k > 0 && !w.ecris(" ") {
			return
		}
		switch e.Kind {
		case KArray:
			w.tableau(e.Arr, depth+1)
		case KList:
			for j, d := range e.List {
				if j > 0 && !w.ecris(" ") {
					return
				}
				w.datum(d, depth+2)
				if w.coupe {
					return
				}
			}
		default:
			w.ecris(e.String())
		}
		if w.coupe {
			return
		}
	}
	if w.ecris("}") && a.Origin != 1 {
		w.ecris("@" + strconv.Itoa(a.Origin))
	}
}

func apercuDatum(d Datum) string {
	if d.Kind == DWord && d.Text == "" {
		return `""`
	}
	w := &apercuW{reste: maxApercu}
	w.datum(d, 0)
	return w.b.String()
}

// "N'AIME PAS" avec l'apercu de la valeur
func nAimePas(v Value) *badData { return &badData{apercu(v)} }
