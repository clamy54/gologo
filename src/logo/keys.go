package logo

import (
	"fmt"
	"math"
	"math/big"
	"strings"
)

// gabarits de cle (tri, maximum...) : le gabarit est evalue UNE fois par element,
// avec l'element courant dans :?, puis les comparaisons se font sur les cles

// evalue le gabarit tmpl, les variables de gabarit (:? ...) liees par slots
func (i *Interp) evalTemplate(tmpl []Datum, slots map[string]Value) (Value, error) {
	i.pushSlots(slots)
	v, err := i.evalExpr(tmpl)
	i.popSlot()
	return v, err
}

// un gabarit doit etre une liste ([ ] compris : il echouera a l'evaluation)
func templateArg(v Value) ([]Datum, error) {
	if v.Kind != KList {
		return nil, nAimePas(v)
	}
	if v.List == nil {
		return []Datum{}, nil
	}
	return v.List, nil
}

// taille maximale d'une cle (tri, table, etat de chemin) : de quoi tenir une
// grille entiere, mais une liste qui reprend plusieurs fois les memes
// sous-listes ne se deplie pas sans fin
const maxKeyBytes = 1 << 20

var errCleTropGrosse = fmt.Errorf("CLE TROP GROSSE")

// une cle de tri doit rester comparable en temps raisonnable (cf maxKeyBytes)
func checkKey(v Value) error {
	size, deep := measure(v)
	if deep {
		return errTropProfond
	}
	if size > maxKeyBytes {
		return errCleTropGrosse
	}
	return nil
}

// la cle de chaque element (gabarit applique a :?)
func (i *Interp) templateKeys(items []Value, tmpl []Datum) ([]Value, error) {
	keys := make([]Value, len(items))
	for k, v := range items {
		if i.brk.Load() {
			return nil, ErrInterrompu
		}
		key, err := i.evalTemplate(tmpl, map[string]Value{"?": v})
		if err != nil {
			return nil, err
		}
		if err := checkKey(key); err != nil {
			return nil, err
		}
		keys[k] = key
	}
	return keys, nil
}

// ordre des cles : celui de TRIE pour les mots et nombres (nombres par valeur,
// puis mots), les listes apres, comparees element par element. une cle
// [ :score :nom ] trie donc par score, puis par nom a score egal
func keyLess(a, b Value) bool { return keyCmp(a, b, 0) < 0 }

func keyCmp(a, b Value, depth int) int {
	la, lb := a.Kind == KList, b.Kind == KList
	switch {
	case la != lb:
		if la {
			return 1
		}
		return -1
	case !la:
		if valueLess(a, b) {
			return -1
		}
		if valueLess(b, a) {
			return 1
		}
		return 0
	case depth >= maxDataDepth:
		return 0 // au-dela, egales : pas de debordement de pile
	}
	for k := 0; k < len(a.List) && k < len(b.List); k++ {
		x, _ := datumToValue(a.List[k])
		y, _ := datumToValue(b.List[k])
		if c := keyCmp(x, y, depth+1); c != 0 {
			return c
		}
	}
	return len(a.List) - len(b.List)
}

// elements d'une liste ou d'un tableau, en valeurs (nil, false sinon)
func seqValues(v Value) ([]Value, bool) {
	switch v.Kind {
	case KList:
		out := make([]Value, len(v.List))
		for k, d := range v.List {
			x, err := datumToValue(d)
			if err != nil {
				return nil, false
			}
			out[k] = x
		}
		return out, true
	case KArray:
		return v.Arr.Items, true
	}
	return nil, false
}

// rangs des elements de seq (liste ou tableau) tries selon la cle du gabarit
// tmplVal, tri stable. le gabarit tourne une fois par element, pas a chaque
// comparaison
func (i *Interp) sortByKey(seq, tmplVal Value) ([]int, error) {
	items, ok := seqValues(seq)
	if !ok {
		return nil, nAimePas(seq)
	}
	tmpl, err := templateArg(tmplVal)
	if err != nil {
		return nil, err
	}
	keys, err := i.templateKeys(items, tmpl)
	if err != nil {
		return nil, err
	}
	order := make([]int, len(items))
	for k := range order {
		order[k] = k
	}
	err = i.sortStable(order, func(x, y int) bool { return keyLess(keys[order[x]], keys[order[y]]) })
	return order, err
}

// cle structurelle d'une valeur, pour les tables (proprietes a cle liste,
// REGROUPE, FREQUENCES, MEMORISE, etats de CHEMIN...). deux valeurs de meme cle
// sont toujours egales pour EGAL? (l'inverse n'est pas garanti : EGAL? n'est pas
// transitive, VRAI = "VRAI et VRAI = "TRUE mais "VRAI <> "TRUE) :
//   - un nombre compte par sa valeur (7 et 7.0 pareils) ; un mot ne le rejoint que
//     s'il en est l'ecriture exacte ("7 oui, "007 non)
//   - un mot, sans la casse (meme repliement qu'EGAL?)
//   - un booleen a part, quelle que soit la langue
//   - un tableau donne seul compte pour lui-meme, comme pour EGAL? : le garder
//     vivant tant que sa cle sert (sinon son adresse pourrait passer a un autre)
//   - une liste, element par element (un tableau qu'elle contient, par son
//     ecriture : c'est elle qu'EGAL? compare alors) ; les mots portent leur
//     longueur : [A B] et le mot "A B" ne se confondent pas
//   - NaN, qui n'est egal a rien, pas meme a lui-meme, n'est pas une cle
func keyOf(v Value) (string, error) {
	var b strings.Builder
	if v.Kind == KArray {
		fmt.Fprintf(&b, "{%p}", v.Arr)
		return b.String(), nil
	}
	if err := writeKey(&b, v, 0); err != nil {
		return "", err
	}
	return b.String(), nil
}

func writeKey(b *strings.Builder, v Value, depth int) error {
	if depth >= maxDataDepth {
		return errTropProfond
	}
	switch v.Kind {
	case KList:
		b.WriteByte('[')
		for _, d := range v.List {
			if d.Kind == DArray {
				// l'ecriture du tableau telle que la liste l'affiche (un litteral
				// {[a]} et un tableau contenant la liste [a] ne s'ecrivent pas
				// pareil), bornee avant d'etre fabriquee
				if err := checkKey(ListValue([]Datum{d})); err != nil {
					return err
				}
				// a la profondeur ou la liste l'affiche : meme troncature au-dela
				// de maxDataDepth que l'ecriture comparee par EGAL?
				f := foldString(d.str(depth + 1))
				fmt.Fprintf(b, "a%d:%s", len(f), f)
				continue
			}
			x, err := datumToValue(d)
			if err != nil {
				return err
			}
			if err := writeKey(b, x, depth+1); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case KArray: // hors liste, deja traite par keyOf ; par prudence, son ecriture
		f := foldString(v.String())
		fmt.Fprintf(b, "a%d:%s", len(f), f)
	case KBool:
		if v.Bool {
			b.WriteString("?1")
		} else {
			b.WriteString("?0")
		}
	case KNumber, KInt:
		if v.Kind == KNumber && math.IsNaN(v.Num) {
			return nAimePas(v)
		}
		b.WriteString("#" + v.String() + ";")
	case KRat:
		b.WriteString("#" + cleFraction(v.Rat) + ";")
	default:
		w := v.String()
		if len(w) > maxKeyBytes {
			return errCleTropGrosse
		}
		if r, ok := fractionCanonique(w); ok {
			b.WriteString("#" + cleFraction(r) + ";")
		} else if canonicalNumber(w) {
			b.WriteString("#" + w + ";")
		} else {
			f := foldString(w)
			fmt.Fprintf(b, "w%d:%s", len(f), f)
		}
	}
	// chaque element ecrit au moins un octet : le plafond borne aussi le travail
	if b.Len() > maxKeyBytes {
		return errCleTropGrosse
	}
	return nil
}

// cle d'une fraction : celle du decimal qui la vaut tel qu'il s'ecrit (1/2 et
// 0.5, 1/10 et 0.1), sinon son ecriture a/b
func cleFraction(r *big.Rat) string {
	if f, ok := fractionDecimale(r); ok {
		if n := formatNumber(f); canonicalNumber(n) {
			if g, err := toNumber(WordValue(n)); err == nil && g == f {
				return n
			}
		}
	}
	return r.RatString()
}

// mot qui s'ecrit comme une fraction telle que Logo l'affiche ("1/2 ; pas
// "2/4 ni "4/2, comme "007 n'est pas 7)
func fractionCanonique(w string) (*big.Rat, bool) {
	if strings.IndexByte(w, '/') < 0 {
		return nil, false
	}
	r, ok := parseRatWord(w)
	if !ok || r.IsInt() || r.RatString() != w {
		return nil, false
	}
	return r, true
}

// w est-il l'ecriture d'un nombre telle que Logo l'affiche ("7, "-2.5 ; pas
// "007, "+7 ni "7.0) ?
func canonicalNumber(w string) bool {
	if n, ok := parseBigInt(w); ok {
		return n.String() == w
	}
	if !numberLike(w) {
		return false
	}
	f, err := toNumber(WordValue(w))
	return err == nil && formatNumber(f) == w
}

// un mot qui s'ecrit comme un nombre (sinon toNumber n'est pas tente : INF ou NAN
// restent des mots)
func numberLike(w string) bool {
	_, num := numberLiteral(w)
	return num
}
