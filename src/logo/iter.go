package logo

import (
	"fmt"
	"strings"
)

// iterateurs de liste a gabarit (Logo "etendu"). le gabarit est du code ou
// l'element courant se lit via :? (et :?1 / :?2 pour REDUIS)

// evalue une suite de Datum comme expression et rend sa valeur (ex. [ :? * 2 ]).
// le gabarit est UNE expression qui rend une valeur : ce qui la suivrait serait
// ignore sans un mot, et une commande muette donnerait un resultat vide
func (i *Interp) evalExpr(data []Datum) (Value, error) {
	defer i.sansBoucle()() // un gabarit (APPLIQUE...) n'est pas une boucle pour SORS
	if err := i.enterEval(); err != nil {
		return Value{}, err
	}
	defer func() { i.evalDepth-- }()
	ev := &eval{i: i, data: data}
	v, err := ev.expr(0)
	if err != nil {
		return Value{}, err
	}
	if !ev.atEnd() {
		return Value{}, fmt.Errorf("QUE FAIRE DE %s", ev.data[ev.pos].String())
	}
	if !v.HasValue() {
		return Value{}, fmt.Errorf("LE GABARIT NE REND RIEN")
	}
	return v, nil
}

// contexte local des variables de gabarit (:? etc.)
func (i *Interp) pushSlots(s map[string]Value) { i.frames = append(i.frames, s) }
func (i *Interp) popSlot()                     { i.frames = i.frames[:len(i.frames)-1] }

// execute body pour chaque element de items, l'element courant lie a varName
// (slot local lu par ":varName"). interruptible via runSeq
func (i *Interp) forEachSlot(varName string, items, body []Datum) error {
	defer i.dansBoucle()()
	for _, d := range items {
		v, err := datumToValue(d)
		if err != nil {
			return err
		}
		i.pushSlots(map[string]Value{varName: v})
		err = i.runSeq(body)
		i.popSlot()
		if sors, ok := finTour(err); ok {
			if sors {
				break
			}
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// elements a parcourir : membres d'une liste, ou caracteres d'un mot/nombre
// (POURCHAQUE accepte liste, tableau ou mot)
func iterDatums(v Value) []Datum {
	switch v.Kind {
	case KList:
		return v.List
	case KArray: // les cases du tableau (sinon POURCHAQUE bouclait sur rien en silence)
		out := make([]Datum, len(v.Arr.Items))
		for k, it := range v.Arr.Items {
			out[k] = valueToDatum(it)
		}
		return out
	case KWord, KNumber, KInt, KRat, KBool:
		rs := []rune(v.String())
		out := make([]Datum, len(rs))
		for k, r := range rs {
			out[k] = Datum{Kind: DWord, Text: string(r)}
		}
		return out
	}
	return nil
}

// POURCHAQUE a deux formes, reconnues a l'ecriture du 1er argument (pas a sa
// valeur, comme markCodeLists a la traduction) :
//
//	"var en tete -> forme XLogo : POURCHAQUE "var liste_ou_mot [ commande avec :var ]
//	sinon        -> forme courte : POURCHAQUE valeur [ gabarit avec :? ]
//
// la valeur de la forme courte est une liste, un tableau, ou un mot dont on
// parcourt les caracteres (:MOT, LISFICHIER ...)
func formePourchaque(e *eval) (Value, error) {
	manque := fmt.Errorf("PAS ASSEZ DE DONNEES POUR POURCHAQUE")
	if e.atEnd() {
		return Value{}, manque
	}
	nomme := pourchaqueNomme(e.data, e.pos)
	first, err := e.expr(0)
	if err != nil {
		return Value{}, err
	}
	if !first.HasValue() {
		return Value{}, fmt.Errorf("PAS ASSEZ DE DONNEES POUR POURCHAQUE")
	}
	if e.atEnd() {
		return Value{}, manque
	}
	if !nomme {
		tmpl, err := e.expr(0)
		if err != nil {
			return Value{}, err
		}
		if tmpl.Kind != KList {
			return Value{}, nAimePas(tmpl)
		}
		return None, e.i.forEachSlot("?", iterDatums(first), tmpl.List)
	}
	// forme XLogo : "var liste_ou_mot commande
	varName, err := toWord(first)
	if err != nil {
		return Value{}, err
	}
	data, err := e.expr(0)
	if err != nil {
		return Value{}, err
	}
	if !data.HasValue() || e.atEnd() {
		return Value{}, manque
	}
	body, err := e.expr(0)
	if err != nil {
		return Value{}, err
	}
	if body.Kind != KList {
		return Value{}, nAimePas(body)
	}
	return None, e.i.forEachSlot(strings.ToUpper(varName), iterDatums(data), body.List)
}

// forme XLogo : 1er argument ecrit "var. restent la forme courte : "mot [gabarit]
// sans 2e liste derriere (caracteres du mot), et "mot suivi d'un operateur (une
// expression, "12 + 1)
func pourchaqueNomme(data []Datum, k int) bool {
	if k >= len(data) || data[k].Kind != DWord {
		return false
	}
	if k+1 >= len(data) {
		return true
	}
	switch data[k+1].Kind {
	case DOp:
		return data[k+1].Unary // un moins unaire ouvre le 2e argument : "I -:N
	case DList:
		return k+2 < len(data) && data[k+2].Kind == DList
	}
	return true
}

func (i *Interp) registerIterators() {
	// POURCHAQUE : deux formes (cf formePourchaque)
	i.register(&primitive{name: "POURCHAQUE", special: formePourchaque}, "POURCHAQUE")

	// operation prenant (liste, gabarit), les deux etant des listes
	oplist := func(name string, fn func(in *Interp, list, tmpl []Datum) (Value, error)) {
		i.register(&primitive{name: name, arity: 2, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
			if a[0].Kind != KList {
				return Value{}, nAimePas(a[0])
			}
			if a[1].Kind != KList {
				return Value{}, nAimePas(a[1])
			}
			return fn(in, a[0].List, a[1].List)
		}}, name)
	}

	// APPLIQUE liste [ expr ] : liste des resultats du gabarit (:? = element)
	oplist("APPLIQUE", func(in *Interp, list, tmpl []Datum) (Value, error) {
		out := make([]Datum, 0, len(list))
		for _, d := range list {
			if in.brk.Load() { // interruptible sur une grande liste
				return Value{}, ErrInterrompu
			}
			v, err := datumToValue(d)
			if err != nil {
				return Value{}, err
			}
			in.pushSlots(map[string]Value{"?": v})
			r, err := in.evalExpr(tmpl)
			in.popSlot()
			if err != nil {
				return Value{}, err
			}
			out = append(out, valueToDatum(r))
		}
		return ListValue(out), nil
	})

	// FILTRE liste [ predicat ] : garde les elements ou le gabarit rend VRAI
	oplist("FILTRE", func(in *Interp, list, tmpl []Datum) (Value, error) {
		out := []Datum{}
		for _, d := range list {
			if in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			v, err := datumToValue(d)
			if err != nil {
				return Value{}, err
			}
			in.pushSlots(map[string]Value{"?": v})
			r, err := in.evalExpr(tmpl)
			in.popSlot()
			if err != nil {
				return Value{}, err
			}
			if r.IsTrue() {
				out = append(out, d)
			}
		}
		return ListValue(out), nil
	})

	// REDUIS liste [ expr ] : replie la liste, :?1 = accumulateur, :?2 = element
	oplist("REDUIS", func(in *Interp, list, tmpl []Datum) (Value, error) {
		if len(list) == 0 {
			return WordValue(""), nil
		}
		acc, err := datumToValue(list[0])
		if err != nil {
			return Value{}, err
		}
		for _, d := range list[1:] {
			if in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			v, err := datumToValue(d)
			if err != nil {
				return Value{}, err
			}
			in.pushSlots(map[string]Value{"?1": acc, "?2": v})
			acc, err = in.evalExpr(tmpl)
			in.popSlot()
			if err != nil {
				return Value{}, err
			}
		}
		return acc, nil
	})
}
