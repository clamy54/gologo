package logo

import (
	"fmt"
	"math/big"
)

// entiers exacts : PGCD/PPCM et operations bit a bit (complement a deux, comme
// big.Int : NONBIT 5 = -6). tout reste exact, grands entiers compris

// entiers d'une forme (PGCD a b c ...) ou (PGCD liste) : les arguments, ou les
// elements de la liste quand elle est seule
func intOperands(name string, a []Value) ([]*big.Int, error) {
	if len(a) == 1 && (a[0].Kind == KList || a[0].Kind == KArray) {
		items, _ := seqValues(a[0])
		if len(items) == 0 {
			return nil, fmt.Errorf("%s N'AIME PAS LA LISTE VIDE", name)
		}
		a = items
	}
	out := make([]*big.Int, len(a))
	for k, v := range a {
		n, ok := asIntOperand(v)
		if !ok {
			return nil, fmt.Errorf("%s N'AIME PAS %s", name, v.String())
		}
		out[k] = n
	}
	return out, nil
}

func (i *Interp) registerIntOps() {
	vop := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) *primitive {
		p := &primitive{arity: arity, reporter: true, variadic: true, fn: fn}
		i.register(p, names...)
		return p
	}
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}

	// PGCD a b : plus grand commun diviseur, toujours >= 0. (PGCD a b c ...) ou
	// (PGCD liste) pour plus de deux nombres
	vop(2, func(in *Interp, a []Value) (Value, error) {
		ns, err := intOperands("PGCD", a)
		if err != nil {
			return Value{}, err
		}
		g := new(big.Int).Abs(ns[0])
		for _, n := range ns[1:] {
			g.GCD(nil, nil, g, new(big.Int).Abs(n))
		}
		return intResult(g), nil
	}, "PGCD").argRange(1, 0)

	// PPCM a b : plus petit commun multiple, toujours >= 0 (0 si l'un vaut 0).
	// (PPCM a b c ...) ou (PPCM liste), ex. la periode commune de plusieurs cycles
	vop(2, func(in *Interp, a []Value) (Value, error) {
		ns, err := intOperands("PPCM", a)
		if err != nil {
			return Value{}, err
		}
		m := new(big.Int).Abs(ns[0])
		for _, n := range ns[1:] {
			if in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			x := new(big.Int).Abs(n)
			if m.Sign() == 0 || x.Sign() == 0 {
				m.SetInt64(0)
				continue
			}
			g := new(big.Int).GCD(nil, nil, m, x)
			m.Mul(m.Quo(m, g), x)
			if m.BitLen() > maxPowBits {
				return Value{}, fmt.Errorf("CALCUL TROP GROS")
			}
		}
		return intResult(m), nil
	}, "PPCM").argRange(1, 0)

	// ETBIT / OUBIT a b : et / ou bit a bit. (ETBIT a b c ...) pour plus de deux
	bitop := func(name string, f func(z, x, y *big.Int) *big.Int) {
		vop(2, func(in *Interp, a []Value) (Value, error) {
			ns, err := intOperands(name, a)
			if err != nil {
				return Value{}, err
			}
			r := new(big.Int).Set(ns[0])
			for _, n := range ns[1:] {
				f(r, r, n)
			}
			return intResult(r), nil
		}, name).argRange(1, 0)
	}
	bitop("ETBIT", (*big.Int).And)
	bitop("OUBIT", (*big.Int).Or)

	// NONBIT a : complement bit a bit (-a - 1)
	op(1, func(in *Interp, a []Value) (Value, error) {
		n, ok := asIntOperand(a[0])
		if !ok {
			return Value{}, &badData{a[0].String()}
		}
		return intResult(new(big.Int).Not(n)), nil
	}, "NONBIT")

	// DECALE a n : decale les bits de a de n rangs vers la gauche (a * 2^n), ou vers
	// la droite si n < 0 (division entiere par 2^-n, arrondie vers le bas)
	op(2, func(in *Interp, a []Value) (Value, error) {
		x, ok := asIntOperand(a[0])
		if !ok {
			return Value{}, &badData{a[0].String()}
		}
		n, ok := asIntOperand(a[1])
		if !ok || !n.IsInt64() {
			return Value{}, &badData{a[1].String()}
		}
		s := n.Int64()
		switch {
		case s >= 0:
			if s > maxPowBits || int64(x.BitLen())+s > maxPowBits {
				return Value{}, fmt.Errorf("CALCUL TROP GROS")
			}
			return intResult(new(big.Int).Lsh(x, uint(s))), nil
		case s <= -int64(x.BitLen()): // tous les bits partent : reste le signe
			if x.Sign() < 0 {
				return NumberValue(-1), nil
			}
			return NumberValue(0), nil
		}
		return intResult(new(big.Int).Rsh(x, uint(-s))), nil
	}, "DECALE")
}
