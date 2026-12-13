package logo

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// primitives de manipulation de chaines (et de listes) ajoutees en v2.0.
// recherche facon FMSLogo (MEMBRE/SOUSCHAINE?/AVANT?), plus quelques extensions
// gologo (DECOUPE, ROGNE, SUBSTITUE, TRANCHE). tout compte en runes, pas en octets.
func (i *Interp) registerStrings() {
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}
	// variadique : arite fixe hors parentheses, le reste passe par (OP ...)
	vop := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) *primitive {
		p := &primitive{arity: arity, reporter: true, variadic: true, fn: fn}
		i.register(p, names...)
		return p
	}

	// MEMBRE chose1 chose2 : le reste de chose2 a partir de la 1re occurrence de
	// chose1 (mot/liste vide si absent). cle pour retrouver une position.
	op(2, func(in *Interp, a []Value) (Value, error) { return member(a[0], a[1]) }, "MEMBRE")

	// SOUSCHAINE? chose1 chose2 : VRAI si chose1 apparait dans le mot chose2
	op(2, func(in *Interp, a []Value) (Value, error) {
		if a[0].Kind == KList || a[1].Kind == KList {
			return BoolValue(false), nil
		}
		// comme EGAL?, on ignore la casse
		return BoolValue(strings.Contains(strings.ToLower(a[1].String()), strings.ToLower(a[0].String()))), nil
	}, "SOUSCHAINE?")

	// AVANT? mot1 mot2 : VRAI si mot1 vient avant mot2 (ordre alphabetique, casse ignoree)
	op(2, func(in *Interp, a []Value) (Value, error) {
		return BoolValue(strings.ToLower(a[0].String()) < strings.ToLower(a[1].String())), nil
	}, "AVANT?")

	// DECOUPE mot separateur : liste des morceaux. le separateur peut etre un
	// caractere ou une chaine entiere.
	// les morceaux vides sont gardes (deux separateurs de suite -> un trou).
	// separateur liste de positions : coupe juste avant chacune ("R48 [2] -> R 48).
	// (DECOUPE mot) : les mots de la ligne, separes par des blancs (plusieurs
	// blancs de suite comptent pour un)
	vop(2, func(in *Interp, a []Value) (Value, error) {
		if len(a) == 2 && a[1].Kind != KList && a[1].String() == "" {
			return Value{}, fmt.Errorf("DECOUPE VEUT UN SEPARATEUR NON VIDE")
		}
		w, err := toWord(a[0])
		if err != nil {
			return Value{}, err
		}
		var parts []string
		switch {
		case len(a) == 1:
			parts = strings.Fields(w)
		case a[1].Kind == KList:
			if parts, err = cutAt(w, a[1]); err != nil {
				return Value{}, err
			}
		default:
			parts = strings.Split(w, a[1].String())
		}
		out := make([]Datum, len(parts))
		for k, p := range parts {
			out[k] = valueToDatum(WordValue(p))
		}
		return ListValue(out), nil
	}, "DECOUPE").argRange(1, 2)

	// ROGNE / ROGNEDEBUT / ROGNEFIN : enleve les blancs (espaces, tabulations)
	// en debut et fin, en debut seul, en fin seul. les mots a espaces viennent de
	// l'entree (LISLIGNE, LISMOT), un mot litteral n'en porte pas
	op(1, func(in *Interp, a []Value) (Value, error) { return trimWord(a[0], strings.Trim) }, "ROGNE")
	op(1, func(in *Interp, a []Value) (Value, error) { return trimWord(a[0], strings.TrimLeft) }, "ROGNEDEBUT")
	op(1, func(in *Interp, a []Value) (Value, error) { return trimWord(a[0], strings.TrimRight) }, "ROGNEFIN")

	// SUBSTITUE ancien nouveau chaine : remplace toutes les occurrences de ancien.
	// (SUBSTITUE ancien nouveau chaine n) en remplace au plus n. ancien vide ->
	// erreur, sinon on tournerait en rond a ne jamais avancer
	vop(3, func(in *Interp, a []Value) (Value, error) {
		old, err := toWord(a[0])
		if err != nil {
			return Value{}, err
		}
		if old == "" {
			return Value{}, fmt.Errorf("SUBSTITUE N'AIME PAS LE MOT VIDE")
		}
		nouveau, err := toWord(a[1])
		if err != nil {
			return Value{}, err
		}
		s, err := toWord(a[2])
		if err != nil {
			return Value{}, err
		}
		n := -1 // -1 = toutes
		if len(a) >= 4 {
			c, err := intArg(a[3])
			if err != nil {
				return Value{}, err
			}
			n = c
		}
		return WordValue(strings.Replace(s, old, nouveau, n)), nil
	}, "SUBSTITUE").argRange(3, 4)

	// OTETOUT chose elements : elements (liste ou mot) prive de tous les membres
	// egaux a chose. sur un mot, chose doit etre un seul caractere
	op(2, func(in *Interp, a []Value) (Value, error) { return removeAll(a[0], a[1]) }, "OTETOUT")

	// SANSDOUBLONS elements : copie sans doublons, on garde l'occurrence la plus a droite
	op(1, func(in *Interp, a []Value) (Value, error) { return in.remDup(a[0]) }, "SANSDOUBLONS")

	// TRANCHE sequence debut fin : la sous-sequence de debut a fin inclus (indices
	// a partir de 1, comme ITEM). (TRANCHE sequence debut) va jusqu'au bout,
	// (TRANCHE sequence debut fin pas) saute de pas en pas, a rebours si pas < 0.
	// le type suit l'entree, les bornes hors limites sont ramenees proprement
	vop(3, func(in *Interp, a []Value) (Value, error) { return slice(a) }, "TRANCHE").argRange(2, 4)

	// REMPLACE seq n arg : seq avec l'element n remplace par arg (repris de XLogo).
	// version non destructive, rend une nouvelle valeur ; le type suit l'entree
	op(3, func(in *Interp, a []Value) (Value, error) { return replaceItem(a[0], a[1], a[2]) }, "REMPLACE")

	// AJOUTE seq n arg : insere arg en position n dans seq (repris de XLogo).
	// AJOUTE [ A B C ] 2 8 -> [ A 8 B C ]
	op(3, func(in *Interp, a []Value) (Value, error) { return insertItem(a[0], a[1], a[2]) }, "AJOUTE")

	// OTE seq debut longueur : seq prive de longueur elements a partir de debut
	// (indices a partir de 1). retire par POSITION, pas par valeur (cf OTETOUT)
	op(3, func(in *Interp, a []Value) (Value, error) { return deleteRange(a[0], a[1], a[2]) }, "OTE")

	// POSITION chose chaine : rang (a partir de 1) de la 1re occurrence, 0 si absent.
	// dans un mot, chose peut etre une sous-chaine ; dans une liste, un element
	op(2, func(in *Interp, a []Value) (Value, error) { return position(a[0], a[1]) }, "POSITION")
}

// le reste de chose2 depuis la 1re occurrence de chose1 (cf MEMBRE)
func member(thing1, thing2 Value) (Value, error) {
	if thing2.Kind == KList {
		for idx, d := range thing2.List {
			ev, _ := datumToValue(d)
			if valuesEqual(thing1, ev) {
				return ListValue(append([]Datum{}, thing2.List[idx:]...)), nil
			}
		}
		return ListValue(nil), nil
	}
	// sur un mot : on cherche un caractere (comme MEMBRE? cote FMSLogo)
	s1 := thing1.String()
	if utf8.RuneCountInString(s1) != 1 {
		return WordValue(""), nil
	}
	c1, _ := utf8.DecodeRuneInString(s1)
	w := thing2.String()
	if !utf8.ValidString(w) { // octets invalides : reecrits en U+FFFD comme avant
		r2 := []rune(w)
		for idx, c := range r2 {
			if strings.EqualFold(string(c), string(c1)) {
				return WordValue(string(r2[idx:])), nil
			}
		}
		return WordValue(""), nil
	}
	for idx, c := range w { // idx : rang en octets, la fin du mot sans copie
		if c == c1 || strings.EqualFold(string(c), string(c1)) {
			return WordValue(w[idx:]), nil
		}
	}
	return WordValue(""), nil
}

// applique une fonction de rognage (Trim/TrimLeft/TrimRight) sur les blancs
func trimWord(v Value, f func(string, string) string) (Value, error) {
	w, err := toWord(v)
	if err != nil {
		return Value{}, err
	}
	return WordValue(f(w, " \t")), nil
}

// elements prive de tous les membres egaux a chose (OTETOUT)
func removeAll(chose, elements Value) (Value, error) {
	if elements.Kind == KList {
		out := []Datum{}
		for _, d := range elements.List {
			ev, _ := datumToValue(d)
			if !valuesEqual(chose, ev) {
				out = append(out, d)
			}
		}
		return ListValue(out), nil
	}
	// sur un mot : on retire des caracteres, donc chose doit tenir en un seul
	r := []rune(elements.String())
	target := chose.String()
	var b strings.Builder
	for _, c := range r {
		if !strings.EqualFold(string(c), target) {
			b.WriteRune(c)
		}
	}
	return WordValue(b.String()), nil
}

// coupe w juste avant chaque position de la liste pos (rangs de caracteres, en
// ordre croissant, de 2 a la longueur + 1) : "R48 et [2] donnent R et 48
func cutAt(w string, pos Value) ([]string, error) {
	rs := []rune(w)
	var parts []string
	prev := 0
	for _, d := range pos.List {
		p, ok := datumInt(d)
		if !ok || p-1 <= prev || p-1 > len(rs) {
			return nil, nAimePas(pos)
		}
		parts = append(parts, string(rs[prev:p-1]))
		prev = p - 1
	}
	return append(parts, string(rs[prev:])), nil
}

// copie sans doublons, l'occurrence la plus a droite l'emporte (SANSDOUBLONS).
// on parcourt de droite a gauche en rangeant les elements deja vus par seau
// (dupKey) : un element n'est compare qu'a ceux de son seau, au lieu de tous les
// suivants. interruptible (Ctrl+C) a chaque element
func (in *Interp) remDup(v Value) (Value, error) {
	if v.Kind == KList && len(v.List) < 2 {
		return ListValue(append([]Datum{}, v.List...)), nil
	}
	if v.Kind == KList {
		seen := map[string][]Value{}
		keep := make([]bool, len(v.List))
		for i := len(v.List) - 1; i >= 0; i-- {
			if in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			ev, _ := datumToValue(v.List[i])
			k := dupKey(ev)
			dernier := true // ce membre est-il sa derniere occurrence ?
			for _, ev2 := range seen[k] {
				if valuesEqual(ev, ev2) {
					dernier = false
					break
				}
			}
			keep[i] = dernier
			seen[k] = append(seen[k], ev)
		}
		out := []Datum{}
		for i, d := range v.List {
			if keep[i] {
				out = append(out, d)
			}
		}
		return ListValue(out), nil
	}
	r := []rune(v.String())
	seen := map[rune]bool{}
	keep := make([]bool, len(r))
	for i := len(r) - 1; i >= 0; i-- {
		if in.brk.Load() {
			return Value{}, ErrInterrompu
		}
		f := foldRune(r[i])
		keep[i] = !seen[f]
		seen[f] = true
	}
	var b strings.Builder
	for i, c := range r {
		if keep[i] {
			b.WriteRune(c)
		}
	}
	return WordValue(b.String()), nil
}

// representant d'une rune pour EqualFold : la plus petite de son orbite de
// repliement (deux runes EqualFold ont le meme)
func foldRune(r rune) rune {
	m := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		if f < m {
			m = f
		}
	}
	return m
}

// une chaine repliee rune par rune : foldString(a) == foldString(b) <=> EqualFold(a, b)
func foldString(s string) string {
	var b strings.Builder
	for _, r := range s {
		b.WriteRune(foldRune(r))
	}
	return b.String()
}

var foldVrai, foldTrue, foldFaux, foldFalse = foldString("VRAI"), foldString("TRUE"), foldString("FAUX"), foldString("FALSE")

// seau de remDup : deux valeurs egales pour valuesEqual ont toujours la meme cle
// (l'inverse est faux, on recompare dans le seau). valuesEqual n'est pas
// transitive (7 = "007 et 7 = "7, mais "007 <> "7) : une simple table de hachage
// changerait le resultat. on regroupe donc ce qui PEUT etre egal : les booleens
// sous toutes leurs ecritures, les entiers par valeur exacte, le reste par
// l'ecriture repliee (les nombres s'ecrivent au plus court : deux flottants egaux
// s'ecrivent pareil)
func dupKey(v Value) string {
	if v.Kind == KArray {
		return fmt.Sprintf("A:%p", v.Arr)
	}
	if v.Kind == KBool {
		return boolKey(v.Bool)
	}
	// meme critere qu'asBool (ToUpper), plus le repliement d'EqualFold : un mot
	// et une liste qui s'ecrivent pareil tombent dans le meme seau. une fraction
	// qui vaut un decimal, dans le seau de celui-ci (valuesEqual les egale)
	v, _ = sansFractions(v)
	s := v.String()
	f := foldString(s)
	switch up := strings.ToUpper(s); {
	case up == "VRAI" || up == "TRUE" || f == foldVrai || f == foldTrue:
		return boolKey(true)
	case up == "FAUX" || up == "FALSE" || f == foldFaux || f == foldFalse:
		return boolKey(false)
	}
	if n, ok := parseBigInt(s); ok {
		return "N:" + n.String()
	}
	return "S:" + f
}

func boolKey(b bool) string {
	if b {
		return "B:1"
	}
	return "B:0"
}

// sous-sequence [debut..fin] d'un mot, d'une liste ou d'un tableau (TRANCHE)
func slice(a []Value) (Value, error) {
	debut, err := intArg(a[1])
	if err != nil {
		return Value{}, err
	}
	fin, avecFin := 0, len(a) >= 3
	if avecFin {
		if fin, err = intArg(a[2]); err != nil {
			return Value{}, err
		}
	}
	pas := 1
	if len(a) >= 4 {
		if pas, err = intArg(a[3]); err != nil {
			return Value{}, err
		}
		if pas == 0 {
			return Value{}, &badData{obj: "0"}
		}
	}
	// n elements, indices de origine a origine+n-1 (1 sauf pour un tableau)
	var n int
	origine := 1
	var ascii bool
	var r []rune
	w := ""
	switch a[0].Kind {
	case KArray: // indices exprimes dans l'origine du tableau (comme ITEM)
		n = len(a[0].Arr.Items)
		origine = a[0].Arr.Origin
	case KList:
		n = len(a[0].List)
	default:
		w = a[0].String()
		ascii, r = carsMot(w)
		n = len(r)
		if ascii {
			n = len(w)
		}
	}
	if !avecFin {
		fin = origine + n - 1
	}
	var rangs []int // nil : de lo a hi d'un bloc
	var lo, hi int
	if pas == 1 {
		lo, hi = clampRange(rank(debut, origine), rank(fin, origine), n)
	} else { // rangs calcules sur les indices : la suite garde son pas
		rangs = rangsPas(debut, fin, pas, origine, origine+n-1)
		for k := range rangs {
			rangs[k] -= origine - 1
		}
		lo, hi = 1, len(rangs)
	}
	if lo > hi {
		switch a[0].Kind {
		case KArray:
			return ArrayValue(&Array{Items: []Value{}, Origin: 1}), nil
		case KList:
			return ListValue(nil), nil
		}
		return WordValue(""), nil
	}
	switch a[0].Kind {
	case KArray: // tableau -> nouveau tableau d'origine 1 (copie fraiche)
		src := a[0].Arr.Items
		if rangs == nil {
			return ArrayValue(&Array{Items: append([]Value{}, src[lo-1:hi]...), Origin: 1}), nil
		}
		out := make([]Value, len(rangs))
		for k, p := range rangs {
			out[k] = src[p-1]
		}
		return ArrayValue(&Array{Items: out, Origin: 1}), nil
	case KList:
		src := a[0].List
		if rangs == nil {
			return ListValue(append([]Datum{}, src[lo-1:hi]...)), nil
		}
		out := make([]Datum, len(rangs))
		for k, p := range rangs {
			out[k] = src[p-1]
		}
		return ListValue(out), nil
	}
	if rangs == nil {
		if ascii {
			return WordValue(w[lo-1 : hi]), nil
		}
		return WordValue(string(r[lo-1 : hi])), nil
	}
	var b strings.Builder
	for _, p := range rangs {
		if ascii {
			b.WriteByte(w[p-1])
		} else {
			b.WriteRune(r[p-1])
		}
	}
	return WordValue(b.String()), nil
}

// indices debut, debut+pas... jusqu'a fin compris, gardes s'ils sont entre lo
// et hi. un pas negatif va a rebours. calculs en non signe : pas de debordement
func rangsPas(debut, fin, pas, lo, hi int) []int {
	if lo > hi {
		return nil
	}
	etendue := uint64(hi - lo)
	var out []int
	if pas > 0 {
		up := uint64(pas)
		fin = min(fin, hi)
		if debut < lo { // premier indice >= lo dans la meme suite
			ecart := uint64(lo) - uint64(debut)
			off := (up - ecart%up) % up // dans [0, pas[, sans debordement
			if off > etendue {
				return nil
			}
			debut = lo + int(off)
		}
		for p := debut; p <= fin; p += pas {
			out = append(out, p)
			if uint64(fin-p) < up {
				break
			}
		}
		return out
	}
	up := uint64(-(pas + 1)) + 1
	fin = max(fin, lo)
	if debut > hi { // premier indice <= hi dans la meme suite
		ecart := uint64(debut) - uint64(hi)
		off := (up - ecart%up) % up
		if off > etendue {
			return nil
		}
		debut = hi - int(off)
	}
	for p := debut; p >= fin; p = int(uint64(p) - up) {
		out = append(out, p)
		if uint64(p-fin) < up {
			break
		}
	}
	return out
}

// rang (a partir de 1) de l'indice idx dans un tableau d'origine donnee, sature
// aux extremes : une borne demesuree reste "tres loin" du bon cote au lieu de
// deborder et de revenir par l'autre bout
func rank(idx, origin int) int {
	const far = 1 << 30
	d := int64(idx) - int64(origin)
	switch {
	case idx > 0 && origin < 0 && d < 0, d >= far: // debordement vers le haut, ou tres loin
		return far
	case idx < 0 && origin > 0 && d > 0, d <= -far:
		return -far
	}
	return int(d) + 1
}

// ramene [debut..fin] dans [1..n] sans rouspeter (bornes hors limites tolerees)
func clampRange(debut, fin, n int) (int, int) {
	if debut < 1 {
		debut = 1
	}
	if fin > n {
		fin = n
	}
	return debut, fin
}

// seq avec l'element n remplace par arg (REMPLACE)
func replaceItem(seq, nv, arg Value) (Value, error) {
	if seq.Kind == KArray { // sur un tableau, c'est FIXEITEM (mutation en place)
		return Value{}, nAimePas(seq)
	}
	n, err := intArg(nv)
	if err != nil {
		return Value{}, err
	}
	k := n
	if seq.Kind == KList {
		if k < 1 || k > len(seq.List) {
			return Value{}, fmt.Errorf("PAS ASSEZ D'ELEMENTS POUR REMPLACE")
		}
		out := append([]Datum{}, seq.List...)
		out[k-1] = valueToDatum(arg)
		return ListValue(out), nil
	}
	r := []rune(seq.String())
	if k < 1 || k > len(r) {
		return Value{}, fmt.Errorf("PAS ASSEZ D'ELEMENTS POUR REMPLACE")
	}
	w, err := toWord(arg)
	if err != nil {
		return Value{}, err
	}
	return WordValue(string(r[:k-1]) + w + string(r[k:])), nil
}

// arg insere en position n dans seq (AJOUTE) ; n va de 1 a longueur+1
func insertItem(seq, nv, arg Value) (Value, error) {
	if seq.Kind == KArray { // un tableau a une taille fixe : pas d'insertion
		return Value{}, nAimePas(seq)
	}
	n, err := intArg(nv)
	if err != nil {
		return Value{}, err
	}
	k := n
	if seq.Kind == KList {
		if k < 1 || k > len(seq.List)+1 {
			return Value{}, fmt.Errorf("POSITION INVALIDE POUR AJOUTE")
		}
		out := append([]Datum{}, seq.List[:k-1]...)
		out = append(out, valueToDatum(arg))
		out = append(out, seq.List[k-1:]...)
		return ListValue(out), nil
	}
	r := []rune(seq.String())
	if k < 1 || k > len(r)+1 {
		return Value{}, fmt.Errorf("POSITION INVALIDE POUR AJOUTE")
	}
	w, err := toWord(arg)
	if err != nil {
		return Value{}, err
	}
	return WordValue(string(r[:k-1]) + w + string(r[k-1:])), nil
}

// seq prive de longueur elements a partir de debut (OTE). plage hors limites
// ramenee proprement ; une longueur <= 0 ne retire rien
func deleteRange(seq, debutv, longv Value) (Value, error) {
	if seq.Kind == KArray { // un tableau a une taille fixe : pas de suppression
		return Value{}, nAimePas(seq)
	}
	debut, err := intArg(debutv)
	if err != nil {
		return Value{}, err
	}
	long, err := intArg(longv)
	if err != nil {
		return Value{}, err
	}
	if seq.Kind == KList {
		n := len(seq.List)
		lo, hi := clampDelete(debut, long, n)
		if long <= 0 || lo > hi {
			return ListValue(append([]Datum{}, seq.List...)), nil
		}
		out := append([]Datum{}, seq.List[:lo-1]...)
		return ListValue(append(out, seq.List[hi:]...)), nil
	}
	r := []rune(seq.String())
	n := len(r)
	lo, hi := clampDelete(debut, long, n)
	if long <= 0 || lo > hi {
		return WordValue(string(r)), nil
	}
	return WordValue(string(r[:lo-1]) + string(r[hi:])), nil
}

// bornes 1-based [lo,hi] des elements a retirer (OTE), sans jamais deborder l'int :
// une longueur plus grande que la sequence retire simplement jusqu'au bout
func clampDelete(debut, long, n int) (int, int) {
	lo := debut
	if lo < 1 {
		lo = 1
	}
	if long > n { // plus long que toute la sequence : on vise la fin, pas de lo+long
		return lo, n
	}
	hi := lo + long - 1
	if hi > n {
		hi = n
	}
	return lo, hi
}

// rang de la 1re occurrence de chose, 0 si absent (POSITION). sous-chaine dans
// un mot, element dans une liste ; casse ignoree comme partout ailleurs
func position(chose, chaine Value) (Value, error) {
	if chaine.Kind == KList {
		for idx, d := range chaine.List {
			ev, _ := datumToValue(d)
			if valuesEqual(chose, ev) {
				return NumberValue(float64(idx + 1)), nil
			}
		}
		return NumberValue(0), nil
	}
	r := []rune(chaine.String())
	sub := []rune(chose.String())
	if len(sub) == 0 { // une sous-chaine vide n'a pas de position : absente (0)
		return NumberValue(0), nil
	}
	for i := 0; i+len(sub) <= len(r); i++ {
		ok := true
		for j := range sub {
			if !strings.EqualFold(string(r[i+j]), string(sub[j])) {
				ok = false
				break
			}
		}
		if ok {
			return NumberValue(float64(i + 1)), nil
		}
	}
	return NumberValue(0), nil
}
