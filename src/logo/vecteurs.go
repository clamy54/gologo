package logo

import "fmt"

// calcul sur les vecteurs : des listes de nombres de longueur quelconque (une
// position [ligne colonne], un point [x y z]...). chaque case se calcule comme
// avec + - * : entiers exacts, decimaux, grands nombres

// un nombre pour + : entier exact (meme ecrit en mot, sans limite) ou decimal
func nombreOp(v Value) error {
	if _, ok := asIntOperand(v); ok {
		return nil
	}
	_, err := toNumber(v)
	return err
}

// les nombres d'une liste, sans conversion : l'operateur s'en charge
func (i *Interp) vecteur(v Value) ([]Value, error) {
	if v.Kind != KList {
		return nil, nAimePas(v)
	}
	out := make([]Value, len(v.List))
	for k, d := range v.List {
		if k&0xfff == 0xfff && i.brk.Load() {
			return nil, ErrInterrompu
		}
		x, err := datumToValue(d)
		if err != nil {
			return nil, err
		}
		if x.Kind == KList || x.Kind == KArray {
			return nil, nAimePas(x)
		}
		out[k] = x
	}
	return out, nil
}

func (i *Interp) listeVecteur(xs []Value) (Value, error) {
	out := make([]Datum, len(xs))
	for k, x := range xs {
		if k&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		out[k] = valueToDatum(x)
	}
	return ListValue(out), nil
}

// a op b case par case, pour VSOMME et VDIFF ; ( VSOMME a b c ) enchaine
func (i *Interp) vecOp(nom, op string, a []Value) (Value, error) {
	acc, err := i.vecteur(a[0])
	if err != nil {
		return Value{}, err
	}
	if len(a) == 1 { // ( VSOMME a ) : les nombres de a sont verifies
		for k, x := range acc {
			if k&0xfff == 0xfff && i.brk.Load() {
				return Value{}, ErrInterrompu
			}
			if err := nombreOp(x); err != nil {
				return Value{}, err
			}
		}
	}
	for _, v := range a[1:] {
		if i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		b, err := i.vecteur(v)
		if err != nil {
			return Value{}, err
		}
		if len(b) != len(acc) {
			return Value{}, fmt.Errorf("%s : LES DEUX LISTES N'ONT PAS LA MEME TAILLE", nom)
		}
		for k := range acc {
			if k&0xfff == 0xfff && i.brk.Load() {
				return Value{}, ErrInterrompu
			}
			if acc[k], err = applyOp(op, acc[k], b[k]); err != nil {
				return Value{}, err
			}
		}
	}
	return i.listeVecteur(acc)
}

func (i *Interp) registerVecteurs() {
	vop := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) *primitive {
		p := &primitive{arity: arity, reporter: true, variadic: true, fn: fn}
		i.register(p, names...)
		return p
	}

	// VSOMME a b : somme case par case ; ( VSOMME a b c ... )
	vop(2, func(in *Interp, a []Value) (Value, error) {
		return in.vecOp("VSOMME", "+", a)
	}, "VSOMME").argRange(1, 0)

	// VDIFF a b : a - b case par case
	i.register(&primitive{arity: 2, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		return in.vecOp("VDIFF", "-", a)
	}}, "VDIFF")

	// VFOIS n v : chaque nombre de v fois n ; VFOIS v n aussi
	i.register(&primitive{arity: 2, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		n, v := a[0], a[1]
		if n.Kind == KList && v.Kind != KList {
			n, v = v, n
		}
		if n.Kind == KList || n.Kind == KArray {
			return Value{}, nAimePas(n)
		}
		if err := nombreOp(n); err != nil {
			return Value{}, err
		}
		xs, err := in.vecteur(v)
		if err != nil {
			return Value{}, err
		}
		for k := range xs {
			if k&0xfff == 0xfff && in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			if xs[k], err = applyOp("*", n, xs[k]); err != nil {
				return Value{}, err
			}
		}
		return in.listeVecteur(xs)
	}}, "VFOIS")
}
