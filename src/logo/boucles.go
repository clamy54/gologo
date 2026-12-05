package logo

import "fmt"

// SORS / SUIVANT : signal attrape par la boucle la plus interieure (REPETE,
// REPETEPOUR, TANTQUE, POURCHAQUE). i.boucles compte les boucles ouvertes depuis
// la derniere frontiere : un appel de procedure, un gabarit (APPLIQUE, FILTRE,
// TRIE...), un texte execute (RAMENE, ED) ou une condition de TANTQUE la remet
// a zero le temps de son execution. a zero, SORS est une erreur : le signal ne
// traverse donc jamais ces frontieres

// entre dans une boucle ; la fonction rendue en sort (defer i.dansBoucle()())
func (i *Interp) dansBoucle() func() {
	i.boucles++
	return func() { i.boucles-- }
}

// frontiere : les boucles d'autour ne comptent plus jusqu'a la sortie
func (i *Interp) sansBoucle() func() {
	b := i.boucles
	i.boucles = 0
	return func() { i.boucles = b }
}

// condition de TANTQUE : evaluee hors de la boucle
func (i *Interp) condition(cond []Datum) (Value, error) {
	defer i.sansBoucle()()
	return i.evalCode(cond, false)
}

// fin d'un tour : ok si err est SORS ou SUIVANT, sors=true pour SORS
func finTour(err error) (sors, ok bool) {
	if c, isCtrl := err.(*ctrl); isCtrl {
		switch c.kind {
		case ctlSors:
			return true, true
		case ctlSuivant:
			return false, true
		}
	}
	return false, false
}

func horsBoucle(k ctrlKind) error {
	name := "SORS"
	if k == ctlSuivant {
		name = "SUIVANT"
	}
	return fmt.Errorf("%s NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE", name)
}

func (i *Interp) registerBoucles() {
	signal := func(k ctrlKind) func(in *Interp, a []Value) (Value, error) {
		return func(in *Interp, a []Value) (Value, error) {
			if in.boucles == 0 {
				return None, horsBoucle(k)
			}
			return None, &ctrl{kind: k}
		}
	}
	i.register(&primitive{name: "SORS", arity: 0, fn: signal(ctlSors)}, "SORS")
	i.register(&primitive{name: "SUIVANT", arity: 0, fn: signal(ctlSuivant)}, "SUIVANT")
}
