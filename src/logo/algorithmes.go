package logo

import (
	"math/big"
	"strings"
)

// DISTANCEEDITION (Levenshtein) et PREMIERVRAI (recherche par dichotomie)

// nombre minimal d'ajouts, de suppressions et de remplacements pour passer de
// la suite a (longueur n) a la suite b (longueur m). egal(x, y) compare a[x] et
// b[y]. deux lignes de m+1 cases
func (i *Interp) levenshtein(n, m int, egal func(x, y int) bool) (int, error) {
	prev := make([]int, m+1)
	cur := make([]int, m+1)
	for y := range prev {
		prev[y] = y
	}
	for x := 1; x <= n; x++ {
		if i.brk.Load() {
			return 0, ErrInterrompu
		}
		cur[0] = x
		for y := 1; y <= m; y++ {
			if y&0xfff == 0xfff && i.brk.Load() {
				return 0, ErrInterrompu
			}
			c := prev[y-1]
			if !egal(x-1, y-1) {
				c++
			}
			if prev[y]+1 < c {
				c = prev[y] + 1
			}
			if cur[y-1]+1 < c {
				c = cur[y-1] + 1
			}
			cur[y] = c
		}
		prev, cur = cur, prev
	}
	if i.brk.Load() {
		return 0, ErrInterrompu
	}
	return prev[m], nil
}

func (i *Interp) distanceEdition(a, b Value) (Value, error) {
	if a.Kind == KList || b.Kind == KList {
		if a.Kind != KList {
			return Value{}, nAimePas(a)
		}
		if b.Kind != KList {
			return Value{}, nAimePas(b)
		}
		xs, err := i.vecteurElems(a)
		if err != nil {
			return Value{}, err
		}
		ys, err := i.vecteurElems(b)
		if err != nil {
			return Value{}, err
		}
		// une sous-liste se compare par son ecriture (comme =) : ecrite une fois,
		// et pas plus que ce qu'une cle peut tenir
		sx, err := i.ecrituresListes(xs)
		if err != nil {
			return Value{}, err
		}
		sy, err := i.ecrituresListes(ys)
		if err != nil {
			return Value{}, err
		}
		if len(ys) > len(xs) {
			xs, ys, sx, sy = ys, xs, sy, sx
		}
		egal := func(x, y int) bool {
			a, b := xs[x], ys[y]
			if a.Kind != KList && b.Kind != KList {
				return valuesEqual(a, b)
			}
			if a.Kind == KArray || b.Kind == KArray {
				return false
			}
			ea, eb := sx[x], sy[y]
			if a.Kind != KList {
				ea = a.String()
			}
			if b.Kind != KList {
				eb = b.String()
			}
			return strings.EqualFold(ea, eb)
		}
		d, err := i.levenshtein(len(xs), len(ys), egal)
		if err != nil {
			return Value{}, err
		}
		return intResultFromInt64(int64(d)), nil
	}
	if a.Kind == KArray {
		return Value{}, nAimePas(a)
	}
	if b.Kind == KArray {
		return Value{}, nAimePas(b)
	}
	wa, err := toWord(a)
	if err != nil {
		return Value{}, err
	}
	wb, err := toWord(b)
	if err != nil {
		return Value{}, err
	}
	ra, rb := []rune(wa), []rune(wb)
	for k, r := range ra {
		ra[k] = foldRune(r)
	}
	for k, r := range rb {
		rb[k] = foldRune(r)
	}
	if len(rb) > len(ra) {
		ra, rb = rb, ra
	}
	d, err := i.levenshtein(len(ra), len(rb), func(x, y int) bool { return ra[x] == rb[y] })
	if err != nil {
		return Value{}, err
	}
	return intResultFromInt64(int64(d)), nil
}

// l'ecriture de chaque sous-liste ("" pour le reste), bornee par element
// (CLE TROP GROSSE) et en tout
func (i *Interp) ecrituresListes(xs []Value) ([]string, error) {
	out := make([]string, len(xs))
	var total int64
	for k, v := range xs {
		if v.Kind != KList {
			continue
		}
		if i.brk.Load() {
			return nil, ErrInterrompu
		}
		if err := checkKey(v); err != nil {
			return nil, err
		}
		size, _ := measure(v)
		if total += size; total > maxOctetsEnsembles {
			return nil, errPlusDePlace
		}
		out[k] = v.String()
	}
	return out, nil
}

// les elements d'une liste, tels quels
func (i *Interp) vecteurElems(v Value) ([]Value, error) {
	out := make([]Value, len(v.List))
	for k, d := range v.List {
		if k&0xfff == 0xfff && i.brk.Load() {
			return nil, ErrInterrompu
		}
		x, err := datumToValue(d)
		if err != nil {
			return nil, err
		}
		out[k] = x
	}
	return out, nil
}

// PREMIERVRAI debut fin [ condition ] : le plus petit entier de debut a fin qui
// verifie la condition, en supposant FAUX puis VRAI (jamais FAUX apres un VRAI).
// la liste vide si aucun. EXPLORES compte les essais
func (i *Interp) premierVrai(a []Value) (Value, error) {
	essais := 0
	defer func() { i.explores = essais }()
	deb, ok := asIntOperand(a[0])
	if !ok {
		return Value{}, nAimePas(a[0])
	}
	fin, ok := asIntOperand(a[1])
	if !ok {
		return Value{}, nAimePas(a[1])
	}
	cond, err := templateArg(a[2])
	if err != nil {
		return Value{}, err
	}
	lo := new(big.Int).Set(deb)
	apres := new(big.Int).Add(fin, big.NewInt(1)) // aucun VRAI vu : apres
	hi := new(big.Int).Set(apres)
	for lo.Cmp(hi) < 0 {
		if i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		mid := new(big.Int).Add(lo, hi)
		mid.Rsh(mid, 1) // arrondi vers le bas, negatifs compris
		r, err := i.evalTemplate(cond, map[string]Value{"?": intResult(mid)})
		if err != nil {
			return Value{}, err
		}
		essais++
		vrai, ok := r.asBool()
		if !ok {
			return Value{}, nAimePas(r)
		}
		if vrai {
			hi = mid
		} else {
			lo = new(big.Int).Add(mid, big.NewInt(1)) // mid a ete donne au gabarit
		}
	}
	if lo.Cmp(apres) >= 0 {
		return ListValue(nil), nil
	}
	return intResult(lo), nil
}

func (i *Interp) registerAlgorithmes() {
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}
	// DISTANCEEDITION a b : nombre de lettres (ou d'elements) a ajouter, enlever
	// ou changer pour passer de a a b
	op(2, func(in *Interp, a []Value) (Value, error) {
		return in.distanceEdition(a[0], a[1])
	}, "DISTANCEEDITION")
	op(3, func(in *Interp, a []Value) (Value, error) {
		return in.premierVrai(a)
	}, "PREMIERVRAI")
	i.register((&primitive{arity: 1, reporter: true, variadic: true, fn: func(in *Interp, a []Value) (Value, error) {
		return in.cumuls(a)
	}}).argRange(1, 2), "CUMULS")
	op(2, func(in *Interp, a []Value) (Value, error) {
		return in.fenetres(a[0], a[1])
	}, "FENETRES")
}

// place que peuvent prendre les sommes de CUMULS (variable pour les tests)
var maxOctetsCumuls int64 = maxOctetsEnsembles

// CUMULS liste : [a a+b a+b+c ...], calcule comme avec + ; ( CUMULS liste depart )
// commence par depart : [d d+a d+a+b ...]. un tableau donne un tableau
func (i *Interp) cumuls(a []Value) (Value, error) {
	var xs []Value
	switch a[0].Kind {
	case KList:
		var err error
		if xs, err = i.vecteurElems(a[0]); err != nil {
			return Value{}, err
		}
	case KArray:
		xs = append([]Value(nil), a[0].Arr.Items...)
	default:
		return Value{}, nAimePas(a[0])
	}
	out := make([]Value, 0, len(xs)+1)
	var acc Value
	if len(a) == 2 {
		if err := nombreOp(a[1]); err != nil {
			return Value{}, err
		}
		acc = a[1]
		out = append(out, acc)
	}
	var octets int64 // ecriture des sommes gardees, a peu pres
	for _, x := range xs {
		if i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		if len(out) == 0 {
			if err := nombreOp(x); err != nil {
				return Value{}, err
			}
			acc = x
		} else {
			s, err := applyOp("+", acc, x)
			if err != nil {
				return Value{}, err
			}
			acc = s
		}
		octets += 8
		if acc.Kind == KInt {
			octets += int64(acc.Int.BitLen())*3/10 + 1
		}
		if acc.Kind == KRat {
			octets += int64(acc.Rat.Num().BitLen()+acc.Rat.Denom().BitLen())*3/10 + 2
		}
		if octets > maxOctetsCumuls {
			return Value{}, errPlusDePlace
		}
		out = append(out, acc)
	}
	if a[0].Kind == KArray {
		return ArrayValue(&Array{Items: out, Origin: a[0].Arr.Origin}), nil
	}
	return i.listeVecteur(out)
}

// FENETRES suite n : les morceaux de n elements qui se suivent, en avancant d'un
// element a chaque fois ; pour un mot, des morceaux de n lettres
func (i *Interp) fenetres(v, nv Value) (Value, error) {
	nb, ok := asIntOperand(nv)
	if !ok || nb.Sign() <= 0 {
		return Value{}, nAimePas(nv)
	}
	if i.brk.Load() {
		return Value{}, ErrInterrompu
	}
	var long int64
	var lettres []rune
	switch v.Kind {
	case KList:
		long = int64(len(v.List))
	case KArray:
		return Value{}, nAimePas(v)
	default:
		w, err := toWord(v)
		if err != nil {
			return Value{}, err
		}
		lettres = []rune(w)
		long = int64(len(lettres))
	}
	if nb.Cmp(big.NewInt(long)) > 0 {
		return ListValue(nil), nil
	}
	n := nb.Int64()
	nf := long - n + 1
	if nf*n > maxArrayCells { // elements ou lettres recopies en tout

		return Value{}, errPlusDePlace
	}
	out := make([]Datum, nf)
	for k := int64(0); k < nf; k++ {
		if (n >= 0x1000 || k&0xfff == 0xfff) && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		if v.Kind == KList {
			out[k] = Datum{Kind: DList, List: append([]Datum(nil), v.List[k:k+n]...)}
		} else {
			out[k] = valueToDatum(WordValue(string(lettres[k : k+n])))
		}
	}
	return ListValue(out), nil
}
