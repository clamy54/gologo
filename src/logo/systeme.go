package logo

// RESOUSSYSTEME : equations du premier degre a plusieurs inconnues. chaque
// equation est un dictionnaire inconnue -> coefficient (creux) ; on elimine
// comme par substitution : une equation rangee exprime une inconnue (le pivot)
// avec les seules inconnues encore libres. calcul exact en big.Rat

import (
	"fmt"
	"math/big"
	"strings"
)

// travail au plus pour un appel : une operation sur des coefficients d'un mot
// machine compte 1, sur de grands nombres a peu pres son cout (quadratique)
const maxSysTravail = 5_000_000

var (
	errSysImpossible = fmt.Errorf("RESOUSSYSTEME : SYSTEME IMPOSSIBLE")
	errSysDegre      = fmt.Errorf("RESOUSSYSTEME : PREMIER DEGRE SEULEMENT (POUR X^2, VOIR RESOUS)")
	errSysEgal       = fmt.Errorf("RESOUSSYSTEME : UNE EQUATION A UN SEUL SIGNE =")
	errSysMelange    = fmt.Errorf("RESOUSSYSTEME : TOUTES LES EQUATIONS S'ECRIVENT DE LA MEME FACON")
)

type equationSys struct {
	coefs  map[int]*big.Rat // inconnue -> coefficient non nul
	droite []*big.Rat       // membre de droite (une composante par coordonnee)
}

type systeme struct {
	c       *algCtx
	noms    []string       // inconnue -> nom rendu, dans l'ordre d'apparition
	index   map[string]int // nom en majuscules -> inconnue
	largeur int            // composantes du membre de droite (-1 : pas encore vu)
	vecteur bool           // membres de droite donnes en listes
	decimal bool           // un decimal dans les donnees : resultats decimaux
	pivots  map[int]*equationSys
	occ     map[int]map[*equationSys]struct{} // inconnue libre -> equations rangees qui la contiennent
	travail int
}

// compte aussi la taille : un nombre au-dela de maxAlgBits arrete le calcul
func (s *systeme) compte(r *big.Rat) {
	s.c.checkCoeff(r)
	n := max(r.Num().BitLen(), r.Denom().BitLen())/64 + 1
	if s.travail += n * n; s.travail > maxSysTravail {
		panic(algAbort{errAlgTropGros})
	}
	if s.c.work++; s.c.work&0x3ff == 0 {
		s.c.tick(0)
	}
}

func (s *systeme) inconnue(nom string) int {
	k := strings.ToUpper(nom)
	if n, ok := s.index[k]; ok {
		return n
	}
	s.index[k] = len(s.noms)
	s.noms = append(s.noms, nom)
	return len(s.noms) - 1
}

// ajoute c a la case v de e
func (s *systeme) ajouteCoef(e *equationSys, v int, c *big.Rat) {
	s.compte(c)
	if old, ok := e.coefs[v]; ok {
		old.Add(old, c)
		s.compte(old)
		if old.Sign() == 0 {
			delete(e.coefs, v)
		}
		return
	}
	if c.Sign() != 0 {
		e.coefs[v] = new(big.Rat).Set(c)
	}
}

// dst -= k * src. suivi : dst est rangee, occ suit ses inconnues (sauf piv,
// l'inconnue qu'on elimine, dont l'appelant s'occupe)
func (s *systeme) soustrait(dst, src *equationSys, k *big.Rat, suivi bool, piv int) {
	for v, cv := range src.coefs {
		t := new(big.Rat).Mul(k, cv)
		s.compte(t)
		if old, ok := dst.coefs[v]; ok {
			old.Sub(old, t)
			s.compte(old)
			if old.Sign() == 0 {
				delete(dst.coefs, v)
				if suivi && v != piv {
					delete(s.occ[v], dst)
				}
			}
			continue
		}
		dst.coefs[v] = t.Neg(t)
		if suivi && v != piv {
			s.occ[v][dst] = struct{}{}
		}
	}
	for j, d := range src.droite {
		t := new(big.Rat).Mul(k, d)
		s.compte(t)
		dst.droite[j].Sub(dst.droite[j], t)
		s.compte(dst.droite[j])
	}
}

// range une equation : elle exprime ensuite une de ses inconnues
func (s *systeme) rangeEq(e *equationSys) error {
	var deja []int
	for v := range e.coefs {
		if _, ok := s.pivots[v]; ok {
			deja = append(deja, v)
		}
	}
	// une equation rangee ne contient que des inconnues libres : en retirer une
	// n'en fait pas apparaitre d'autre deja exprimee
	for _, v := range deja {
		if k, ok := e.coefs[v]; ok {
			s.soustrait(e, s.pivots[v], new(big.Rat).Set(k), false, -1)
		}
	}
	if len(e.coefs) == 0 {
		for _, d := range e.droite {
			if d.Sign() != 0 {
				return errSysImpossible
			}
		}
		return nil // redite d'equations deja rangees
	}
	// pivot : l'inconnue presente dans le moins d'equations rangees (peu de
	// remplissage) ; a egalite, la plus recente
	p := -1
	for v := range e.coefs {
		if p < 0 || len(s.occ[v]) < len(s.occ[p]) || len(s.occ[v]) == len(s.occ[p]) && v > p {
			p = v
		}
	}
	inv := new(big.Rat).Inv(e.coefs[p])
	for _, c := range e.coefs {
		c.Mul(c, inv)
		s.compte(c)
	}
	for _, d := range e.droite {
		d.Mul(d, inv)
		s.compte(d)
	}
	// p disparait des equations rangees
	for r := range s.occ[p] {
		s.soustrait(r, e, new(big.Rat).Set(r.coefs[p]), true, p)
	}
	delete(s.occ, p)
	s.pivots[p] = e
	for v := range e.coefs {
		if v != p {
			if s.occ[v] == nil {
				s.occ[v] = map[*equationSys]struct{}{}
			}
			s.occ[v][e] = struct{}{}
		}
	}
	return nil
}

// un nombre des donnees, exact ; un decimal est lu par son ecriture (0.1 = 1/10)
func (s *systeme) nombre(v Value) (*big.Rat, error) {
	if r, ok := asRatOperand(v); ok {
		s.compte(r)
		return new(big.Rat).Set(r), nil
	}
	f, err := toFinite(v)
	if err != nil {
		return nil, err
	}
	r := decimalRat(f)
	s.compte(r)
	s.decimal = true
	return r, nil
}

// est-ce une equation ecrite [ ... = ... ] ?
func equationTexte(d Datum) bool {
	if d.Kind != DList {
		return false
	}
	for _, x := range d.List {
		if (x.Kind == DOp || x.Kind == DWord || x.Kind == DSymbol) && strings.Contains(x.Text, "=") {
			return true
		}
	}
	return false
}

// [ X + 2Y = 10 ]
func (s *systeme) lisTexte(d Datum) (*equationSys, error) {
	src := datumsToAlg(d.List)
	cotes := strings.Split(src, "=")
	if len(cotes) != 2 {
		return nil, errSysEgal
	}
	g, err := s.c.evalAlg(cotes[0])
	if err != nil {
		return nil, err
	}
	dr, err := s.c.evalAlg(cotes[1])
	if err != nil {
		return nil, err
	}
	if strings.Contains(src, ".") {
		s.decimal = true
	}
	// les inconnues dans l'ordre ou on les lit
	toks, err := lexAlgMode(src, true)
	if err != nil {
		return nil, err
	}
	for _, t := range toks {
		if t.kind == tkVar {
			s.inconnue(strings.ToUpper(t.name))
		}
	}
	e := &equationSys{coefs: map[int]*big.Rat{}, droite: []*big.Rat{new(big.Rat)}}
	for _, t := range s.c.subPoly(g, dr) {
		switch degOf(t.exps) {
		case 0:
			e.droite[0].Sub(e.droite[0], t.coeff)
		case 1:
			for nom := range t.exps {
				s.ajouteCoef(e, s.inconnue(strings.ToUpper(nom)), t.coeff)
			}
		default:
			return nil, errSysDegre
		}
	}
	return e, nil
}

// [ [ [ nom coef ] ... ] droite ], droite un nombre ou une liste de nombres
func (s *systeme) lisListe(d Datum) (*equationSys, error) {
	if d.Kind != DList || len(d.List) != 2 || d.List[0].Kind != DList {
		return nil, &badData{obj: apercuDatum(d)}
	}
	e := &equationSys{coefs: map[int]*big.Rat{}}
	for _, t := range d.List[0].List {
		if t.Kind != DList || len(t.List) != 2 {
			return nil, &badData{obj: apercuDatum(t)}
		}
		nv, err := datumToValue(t.List[0])
		if err != nil {
			return nil, err
		}
		if nv.Kind != KWord {
			return nil, &badData{obj: apercuDatum(t)}
		}
		cv, err := datumToValue(t.List[1])
		if err != nil {
			return nil, err
		}
		c, err := s.nombre(cv)
		if err != nil {
			return nil, &badData{obj: apercuDatum(t)}
		}
		s.ajouteCoef(e, s.inconnue(nv.Word), c)
	}
	dr := d.List[1]
	vecteur := dr.Kind == DList
	items := []Datum{dr}
	if vecteur {
		items = dr.List
	}
	if s.largeur < 0 {
		s.largeur, s.vecteur = len(items), vecteur
	}
	if vecteur != s.vecteur || len(items) != s.largeur || len(items) == 0 {
		return nil, &badData{obj: apercuDatum(dr)}
	}
	for _, x := range items {
		v, err := datumToValue(x)
		if err != nil {
			return nil, err
		}
		r, err := s.nombre(v)
		if err != nil {
			return nil, &badData{obj: apercuDatum(x)}
		}
		e.droite = append(e.droite, r)
	}
	return e, nil
}

func (s *systeme) valeur(r *big.Rat) Value {
	if s.decimal {
		return numResult(ratFloat(r))
	}
	return ratResult(new(big.Rat).Set(r))
}

func (i *Interp) resousSysteme(arg Value) (Value, error) {
	if arg.Kind != KList {
		return Value{}, nAimePas(arg)
	}
	if tooDeep(arg) {
		return Value{}, errTropProfond
	}
	return i.algRun(func(c *algCtx) (Value, error) {
		c.motsLongs = true
		s := &systeme{c: c, index: map[string]int{}, largeur: -1,
			pivots: map[int]*equationSys{}, occ: map[int]map[*equationSys]struct{}{}}
		eqs := arg.List
		if tout := (Datum{Kind: DList, List: arg.List}); equationTexte(tout) {
			eqs = []Datum{tout} // une seule equation, sans crochets autour
		}
		for k, d := range eqs {
			c.tick(0)
			t := equationTexte(d)
			if k > 0 && t != equationTexte(eqs[0]) {
				return Value{}, errSysMelange
			}
			var e *equationSys
			var err error
			if t {
				e, err = s.lisTexte(d)
			} else {
				e, err = s.lisListe(d)
			}
			if err != nil {
				return Value{}, err
			}
			if err := s.rangeEq(e); err != nil {
				return Value{}, err
			}
		}
		var out []Datum
		for n, nom := range s.noms {
			if n&0xff == 0 {
				c.tick(0)
			}
			e, ok := s.pivots[n]
			if !ok || len(e.coefs) != 1 {
				continue // libre, ou liee a une inconnue libre
			}
			var val Value
			if s.vecteur {
				comps := make([]Value, len(e.droite))
				for k, d := range e.droite {
					comps[k] = s.valeur(d)
				}
				val = valuesToList(comps)
			} else {
				val = s.valeur(e.droite[0])
			}
			out = append(out, Datum{Kind: DList, List: []Datum{{Kind: DWord, Text: nom}, valueToDatum(val)}})
		}
		return ListValue(out), nil
	})
}

func (i *Interp) registerSysteme() {
	i.register(&primitive{arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		return in.resousSysteme(a[0])
	}}, "RESOUSSYSTEME")
}
