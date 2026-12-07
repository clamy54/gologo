package logo

// fractions exactes (KRat) : un big.Rat toujours simplifie, denominateur
// positif, jamais entier (un resultat entier redevient un entier ordinaire).
// elles apparaissent par FRACTION a b, par un mot "3/4, ou par / en mode
// CALCULEXACT. sans elles, rien ne change : 7 / 2 donne 3.5

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// resultat exact : entier ordinaire si le denominateur vaut 1
func ratResult(r *big.Rat) Value {
	if r.IsInt() {
		return intResult(new(big.Int).Set(r.Num()))
	}
	return Value{Kind: KRat, Rat: r}
}

// un mot "a/b" (a entier signe, b entier > 0 sans signe) ; "1/0" n'est pas un nombre
func parseRatWord(w string) (*big.Rat, bool) {
	k := strings.IndexByte(w, '/')
	if k <= 0 || k == len(w)-1 || w[k+1] == '+' || w[k+1] == '-' {
		return nil, false
	}
	n, ok1 := lisEntier(w[:k], 10)
	if !ok1 {
		return nil, false
	}
	d, ok2 := lisEntier(w[k+1:], 10)
	if !ok2 || d.Sign() == 0 {
		return nil, false
	}
	return new(big.Rat).SetFrac(n, d), true
}

// v s'ecrit-il comme une fraction (une fraction, ou un mot "a/b") ?
func estFraction(v Value) bool {
	switch v.Kind {
	case KRat:
		return true
	case KWord:
		if strings.IndexByte(v.Word, '/') < 0 {
			return false
		}
		_, ok := parseRatWord(v.Word)
		return ok
	}
	return false
}

// vue exacte d'un nombre : entier ou fraction (pas un decimal). ne pas modifier
// le resultat, il peut etre partage
func asRatOperand(v Value) (*big.Rat, bool) {
	switch v.Kind {
	case KRat:
		return v.Rat, true
	case KWord:
		if strings.IndexByte(v.Word, '/') >= 0 {
			return parseRatWord(v.Word)
		}
	}
	if b, ok := asIntOperand(v); ok {
		return new(big.Rat).SetInt(b), true
	}
	return nil, false
}

// operandes trop gros pour un calcul exact (meme borne que PUISSANCE)
func ratTaille(x, y *big.Rat) error {
	if x.Num().BitLen()+x.Denom().BitLen()+y.Num().BitLen()+y.Denom().BitLen() > maxPowBits {
		return errAlgTropGros
	}
	return nil
}

// + - * exacts quand une fraction est en jeu et que l'autre nombre est exact
func ratBin(l, r Value, f func(z, x, y *big.Rat) *big.Rat) (Value, bool, error) {
	if !estFraction(l) && !estFraction(r) {
		return Value{}, false, nil
	}
	x, ok1 := asRatOperand(l)
	y, ok2 := asRatOperand(r)
	if !ok1 || !ok2 {
		return Value{}, false, nil
	}
	if err := ratTaille(x, y); err != nil {
		return Value{}, true, err
	}
	return ratResult(f(new(big.Rat), x, y)), true, nil
}

var errDivZero = fmt.Errorf("DIVISION PAR ZERO")

// division exacte : avec une fraction, ou entre entiers en mode CALCULEXACT.
// ok faux : division ordinaire (decimale)
func ratDiv(l, r Value, exact bool) (Value, bool, error) {
	if !exact && !estFraction(l) && !estFraction(r) {
		return Value{}, false, nil
	}
	x, ok1 := asRatOperand(l)
	y, ok2 := asRatOperand(r)
	if !ok1 || !ok2 {
		return Value{}, false, nil
	}
	if y.Sign() == 0 {
		return Value{}, true, errDivZero
	}
	if err := ratTaille(x, y); err != nil {
		return Value{}, true, err
	}
	return ratResult(new(big.Rat).Quo(x, y)), true, nil
}

// un decimal fini tel qu'il s'ecrit en entier (0.1 = 1/10, pas le binaire approche)
func decimalRat(f float64) *big.Rat {
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'g', -1, 64))
	if !ok {
		r = new(big.Rat).SetFloat64(f)
	}
	return r
}

// vue exacte d'un nombre pour comparer : entier, fraction, ou decimal lu par son
// ecriture. inf : -1/+1 pour un infini (decimal), 0 sinon
func ratComparable(v Value) (r *big.Rat, inf int, ok bool) {
	if r, ok := asRatOperand(v); ok {
		return r, 0, true
	}
	f, err := toNumber(v)
	switch {
	case err != nil || math.IsNaN(f):
		return nil, 0, false
	case math.IsInf(f, 0):
		return nil, int(math.Copysign(1, f)), true
	}
	return decimalRat(f), 0, true
}

// comparaison quand une fraction est en jeu : exacte, un decimal compte pour
// son ecriture ((FRACTION 1 10) = 0.1) ; NaN ne se compare pas
func ratCmp(l, r Value) (int, bool) {
	if !estFraction(l) && !estFraction(r) {
		return 0, false
	}
	x, xi, ok1 := ratComparable(l)
	y, yi, ok2 := ratComparable(r)
	if !ok1 || !ok2 {
		return 0, false
	}
	if xi != 0 || yi != 0 {
		return cmpInt64(int64(xi), int64(yi)), true
	}
	return x.Cmp(y), true
}

func ratFloat(r *big.Rat) float64 {
	f, _ := r.Float64()
	return f
}

// f si r vaut exactement le decimal f (tel qu'il s'ecrit : 1/2, 1/10)
func fractionDecimale(r *big.Rat) (float64, bool) {
	f := ratFloat(r)
	return f, !math.IsInf(f, 0) && decimalRat(f).Cmp(r) == 0
}

// v ou il y a une fraction qui vaut un decimal, celle-ci ecrite comme lui, pour
// comparer par l'ecriture (mots, listes) ; ok faux si rien ne change
func sansFractions(v Value) (Value, bool) {
	switch v.Kind {
	case KRat:
		if f, ok := fractionDecimale(v.Rat); ok {
			return NumberValue(f), true
		}
	case KList:
		if l, ok := datumsSansFractions(v.List, 0); ok {
			return ListValue(l), true
		}
	}
	return v, false
}

func datumsSansFractions(ds []Datum, depth int) ([]Datum, bool) {
	if depth >= maxDataDepth {
		return ds, false
	}
	var out []Datum
	for k, d := range ds {
		nd, ok := d, false
		switch {
		case d.Kind == DNumber && d.Rat != nil:
			if f, dec := fractionDecimale(d.Rat); dec {
				nd, ok = Datum{Kind: DNumber, Num: f}, true
			}
		case d.Kind == DList || d.Kind == DGroup:
			if l, ch := datumsSansFractions(d.List, depth+1); ch {
				nd, ok = d, true
				nd.List = l
			}
		}
		if ok && out == nil {
			out = append(make([]Datum, 0, len(ds)), ds[:k]...)
		}
		if out != nil {
			out = append(out, nd)
		}
	}
	return out, out != nil
}

// partie entiere vers le bas, vers zero, et entier le plus proche (0.5 s'eloigne de zero)
func ratFloor(r *big.Rat) *big.Int {
	return new(big.Int).Div(r.Num(), r.Denom()) // denominateur > 0 : division euclidienne
}

func ratTrunc(r *big.Rat) *big.Int {
	return new(big.Int).Quo(r.Num(), r.Denom())
}

func ratRound(r *big.Rat) *big.Int {
	a := new(big.Rat).Abs(r)
	n := ratFloor(a.Add(a, big.NewRat(1, 2)))
	if r.Sign() < 0 {
		n.Neg(n)
	}
	return n
}

// ENT, ARRONDI, TRONQUE : exacts sur un entier ou une fraction, sinon decimaux
func arrondiExact(a []Value, f func(float64) float64, rf func(*big.Rat) *big.Int) (Value, error) {
	if b, ok := asIntOperand(a[0]); ok {
		return intResult(b), nil
	}
	if estFraction(a[0]) {
		r, _ := asRatOperand(a[0])
		return intResult(rf(r)), nil
	}
	return num1(a, f)
}

// r^e exact, e entier (negatif : on inverse) ; trop gros : CALCUL TROP GROS
func ratPow(r *big.Rat, e *big.Int) (Value, bool, error) {
	if !e.IsInt64() {
		if r.Num().BitLen() <= 1 && r.Denom().BitLen() <= 1 {
			return Value{}, false, nil // 0, 1 ou -1 : le calcul decimal est juste
		}
		return Value{}, true, errAlgTropGros
	}
	n := e.Int64()
	if n < 0 {
		if r.Sign() == 0 {
			return Value{}, true, errDivZero
		}
		if n == math.MinInt64 {
			return Value{}, true, errAlgTropGros
		}
		r, n = new(big.Rat).Inv(r), -n
	}
	nb, db := r.Num().BitLen(), r.Denom().BitLen()
	if (nb > 1 && n > int64(maxPowBits/nb)) || (db > 1 && n > int64(maxPowBits/db)) {
		return Value{}, true, errAlgTropGros
	}
	en := big.NewInt(n)
	num := new(big.Int).Exp(r.Num(), en, nil)
	den := new(big.Int).Exp(r.Denom(), en, nil)
	return ratResult(new(big.Rat).SetFrac(num, den)), true, nil
}

// la fraction la plus simple (plus petit denominateur) de [lo, hi], lo <= hi
func fractionSimple(lo, hi *big.Rat) *big.Rat {
	if lo.Sign() <= 0 && hi.Sign() >= 0 {
		return new(big.Rat)
	}
	if hi.Sign() < 0 {
		r := fractionSimple(new(big.Rat).Neg(hi), new(big.Rat).Neg(lo))
		return r.Neg(r)
	}
	// 0 < lo <= hi : fraction continue commune aux deux bornes, puis le
	// premier terme qui les separe. h/k suit les reduites
	h0, h1 := big.NewInt(0), big.NewInt(1)
	k0, k1 := big.NewInt(1), big.NewInt(0)
	a, b := new(big.Rat).Set(lo), new(big.Rat).Set(hi)
	push := func(t *big.Int) {
		h0, h1 = h1, new(big.Int).Add(new(big.Int).Mul(t, h1), h0)
		k0, k1 = k1, new(big.Int).Add(new(big.Int).Mul(t, k1), k0)
	}
	for iter := 0; iter < 10000; iter++ {
		fa := ratFloor(a)
		if new(big.Rat).SetInt(fa).Cmp(a) == 0 {
			push(fa) // a entier : c'est lui
			break
		}
		fa1 := new(big.Int).Add(fa, big.NewInt(1))
		if new(big.Rat).SetInt(fa1).Cmp(b) <= 0 {
			push(fa1) // un entier dans ]a, b]
			break
		}
		// a et b dans ]fa, fa+1[ : on garde fa et on passe aux inverses
		push(fa)
		fr := new(big.Rat).SetInt(fa)
		na := new(big.Rat).Inv(new(big.Rat).Sub(b, fr))
		nb := new(big.Rat).Inv(new(big.Rat).Sub(a, fr))
		a, b = na, nb
	}
	return new(big.Rat).SetFrac(h1, k1)
}

// QUOT, RESTE, MODULO : des entiers (ou des decimaux), jamais une fraction
func pasDeFraction(a []Value) error {
	for _, v := range a {
		if estFraction(v) {
			if r, _ := asRatOperand(v); !r.IsInt() {
				return nAimePas(v)
			}
		}
	}
	return nil
}

// VERSFRACTION : x lu tel qu'il s'ecrit (0.1 = 1/10, pas le binaire approche),
// puis la fraction la plus simple a 1e-12 pres. un x qui a tous ses sigDigits
// chiffres sort sans doute d'un calcul arrondi (1 / 3 rend 0.33333333333) : la
// tolerance passe a l'arrondi du dernier chiffre, pour redonner 1/3
func versFraction(x float64) *big.Rat {
	e := strconv.FormatFloat(x, 'e', -1, 64)
	r, ok := new(big.Rat).SetString(e)
	if !ok {
		r = new(big.Rat).SetFloat64(x)
	}
	if r.IsInt() {
		return r
	}
	tol := big.NewRat(1, 1_000_000_000_000)
	mant, exp, _ := strings.Cut(strings.TrimPrefix(e, "-"), "e")
	if chiffres := len(strings.Replace(mant, ".", "", 1)); chiffres >= sigDigits {
		if mag, err := strconv.Atoi(exp); err == nil {
			if arr, ok := new(big.Rat).SetString(fmt.Sprintf("5e%d", mag-sigDigits)); ok && arr.Cmp(tol) > 0 {
				tol = arr
			}
		}
	}
	return fractionSimple(new(big.Rat).Sub(r, tol), new(big.Rat).Add(r, tol))
}

func (i *Interp) registerFractions() {
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}
	exact := func(v Value) (*big.Rat, error) {
		r, ok := asRatOperand(v)
		if !ok {
			return nil, nAimePas(v)
		}
		return r, nil
	}
	// FRACTION a b : a/b exact et simplifie
	op(2, func(in *Interp, a []Value) (Value, error) {
		x, err := exact(a[0])
		if err != nil {
			return Value{}, err
		}
		y, err := exact(a[1])
		if err != nil {
			return Value{}, err
		}
		if y.Sign() == 0 {
			return Value{}, errDivZero
		}
		return ratResult(new(big.Rat).Quo(x, y)), nil
	}, "FRACTION")
	op(1, func(in *Interp, a []Value) (Value, error) {
		r, err := exact(a[0])
		if err != nil {
			return Value{}, err
		}
		return intResult(new(big.Int).Set(r.Num())), nil
	}, "NUMERATEUR")
	op(1, func(in *Interp, a []Value) (Value, error) {
		r, err := exact(a[0])
		if err != nil {
			return Value{}, err
		}
		return intResult(new(big.Int).Set(r.Denom())), nil
	}, "DENOMINATEUR")
	op(1, func(in *Interp, a []Value) (Value, error) {
		if !estFraction(a[0]) {
			return BoolValue(false), nil
		}
		r, _ := asRatOperand(a[0])
		return BoolValue(!r.IsInt()), nil
	}, "FRACTION?")
	op(1, func(in *Interp, a []Value) (Value, error) {
		x, err := toNumber(a[0])
		if err != nil {
			return Value{}, err
		}
		return numResult(x), nil
	}, "DECIMAL")
	op(1, func(in *Interp, a []Value) (Value, error) {
		if r, ok := asRatOperand(a[0]); ok {
			return ratResult(new(big.Rat).Set(r)), nil
		}
		x, err := toFinite(a[0])
		if err != nil {
			return Value{}, err
		}
		return ratResult(versFraction(x)), nil
	}, "VERSFRACTION")
	// CALCULEXACT "VRAI : / entre entiers rend une fraction exacte
	i.register(cmd(1, func(in *Interp, a []Value) error {
		b, ok := a[0].asBool()
		if !ok {
			return nAimePas(a[0])
		}
		in.exact = b
		return nil
	}), "CALCULEXACT")
	op(0, func(in *Interp, a []Value) (Value, error) { return BoolValue(in.exact), nil }, "CALCULEXACT?")
}
