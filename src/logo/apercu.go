package logo

import (
	"math/big"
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
	en    bool // booleens en TRUE/FALSE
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

func apercu(v Value) string { return apercuLangue(v, false) }

// apercu avec les booleens dans la langue de l'interpreteur (en : anglais)
func apercuLangue(v Value, en bool) string {
	w := &apercuW{reste: maxApercu, en: en}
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
	case KInt:
		w.ecris(texteEntier(v.Int))
	case KRat:
		w.ecris(texteEntier(v.Rat.Num()) + "/" + texteEntier(v.Rat.Denom()))
	default:
		w.ecris(v.texte(w.en))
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
		if d.Kind == DNumber && d.Big != nil {
			w.ecris(texteEntier(d.Big))
			return
		}
		if d.Kind == DNumber && d.Rat != nil {
			w.ecris(texteEntier(d.Rat.Num()) + "/" + texteEntier(d.Rat.Denom()))
			return
		}
		w.ecris(d.texte(depth, w.en))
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
		case KInt:
			w.ecris(texteEntier(e.Int))
		case KRat:
			w.ecris(texteEntier(e.Rat.Num()) + "/" + texteEntier(e.Rat.Denom()))
		default:
			w.ecris(e.texte(w.en))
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
func nAimePas(v Value) *badData { return &badData{obj: apercu(v), val: &v} }

// au-dela, ecrire l'entier en decimal coute trop pour un apercu : on ne garde
// que ses derniers chiffres, exacts et rapides a obtenir
const maxBitsApercu = 1 << 20

var dixPuissance40 = new(big.Int).Exp(big.NewInt(10), big.NewInt(40), nil)

func texteEntier(b *big.Int) string {
	if b.BitLen() <= maxBitsApercu {
		return b.String()
	}
	r := new(big.Int).Rem(new(big.Int).Abs(b), dixPuissance40).String()
	signe := ""
	if b.Sign() < 0 {
		signe = "-"
	}
	return signe + "..." + strings.Repeat("0", 40-len(r)) + r
}
