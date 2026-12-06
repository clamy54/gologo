package logo

import (
	"errors"
	"testing"
)

// une primitive qui demande l'arret puis rend n fois :? (liens tous pareils)
func sondeArret(s *session, n int) {
	s.in.register(&primitive{arity: 1, reporter: true, fn: func(in *Interp, a []Value) (Value, error) {
		in.brk.Store(true)
		out := make([]Value, n)
		for k := range out {
			out[k] = a[0]
		}
		return valuesToList(out), nil
	}}, "SONDEARRET")
}

func variable(t *testing.T, s *session, nom string) Value {
	t.Helper()
	v, ok := s.in.lookupVar(nom)
	if !ok {
		t.Fatalf("pas de variable %s", nom)
	}
	return v
}

func TestGrapheLiensDoubles(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "L [ 1 2 ] DONNE "S [ APPLIQUE INTERVALLE 1 1000 [ 2 ] ]`)
	succ, err := templateArg(variable(t, s, "S"))
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.in.lisGraphe(variable(t, s, "L"), succ, false, maxStates)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.liens[0]) != 1 || len(g.liens[1]) != 1 {
		t.Fatalf("liens %d %d", len(g.liens[0]), len(g.liens[1]))
	}
	// en double : le plus petit cout
	s.ok(`DONNEPROP "S "A [ [ B 5 ] [ B 3 ] [ B 4 ] ] TOUTESDISTANCES "D [ A ] [ PROP "S :? ]`)
	s.want(`ECRIS PROP "D [ A B ]`, "3\n")
	// le budget compte les liens distincts
	old := maxLiensGraphe
	defer func() { maxLiensGraphe = old }()
	maxLiensGraphe = 3
	s.want(`ECRIS COMPTE COMPOSANTES [ A ] [ APPLIQUE INTERVALLE 1 100 [ "A ] ]`, "1\n")
	s.want(`ECRIS COMPTE COMPOSANTES [ 1 2 3 4 5 ] [ ( LISTE :? + 1 ) ]`, "ERR:PLUS DE PLACE")
}

func TestGrapheArret(t *testing.T) {
	s := newSession(t)
	sondeArret(s, 10000)
	s.ok(`DONNE "L [ A ] DONNE "S [ SONDEARRET :? ]`)
	succ, _ := templateArg(variable(t, s, "S"))
	_, err := s.in.lisGraphe(variable(t, s, "L"), succ, false, maxStates)
	s.in.brk.Store(false)
	if !errors.Is(err, ErrInterrompu) {
		t.Fatalf("lisGraphe : %v", err)
	}
	// tri de ARBRECOUVRANT : moins de 4096 liens, mais beaucoup de comparaisons
	s.ok(`DONNE "M APPLIQUE INTERVALLE 1 2000 [ ( LISTE :? :? + 1 2001 - :? ) ]`)
	s.in.brk.Store(true)
	_, err = s.in.arbreCouvrant(variable(t, s, "M"))
	s.in.brk.Store(false)
	if !errors.Is(err, ErrInterrompu) {
		t.Fatalf("ARBRECOUVRANT : %v", err)
	}
}

func TestToutesDistancesRevue(t *testing.T) {
	s := newSession(t)
	// carnet trop gros : rien n'est pose
	old := maxOctetsCarnet
	maxOctetsCarnet = 20
	s.want(`TOUTESDISTANCES "D [ A B C ] [ [ ] ]`, "ERR:PLUS DE PLACE")
	maxOctetsCarnet = old
	s.want(`MONTRE PLIST "D`, "[]\n")
	// un tableau seul n'est pas un endroit
	pf := " ; TOUTESDISTANCES ATTEND : " + formesAttendues["TOUTESDISTANCES"][0]
	s.want(`DONNE "A {1} TOUTESDISTANCES "D ( LISTE :A ) [ [ ] ]`, "ERR:TOUTESDISTANCES N'AIME PAS {1}"+pf)
	s.want(`DONNEPROP "T "X ( LISTE ( LISTE :A 1 ) ) TOUTESDISTANCES "D [ X ] [ PROP "T :? ]`, "ERR:TOUTESDISTANCES N'AIME PAS {1}"+pf)
	// un detour trop gros qui n'ameliore rien est ignore
	s.ok(`DONNEPROP "U "A [ [ B 9223372036854775807 ] [ C 1 ] ] DONNEPROP "U "B [ [ C 1 ] ] TOUTESDISTANCES "E [ A B C ] [ PROP "U :? ]`)
	s.want(`ECRIS PROP "E [ A B ] ECRIS PROP "E [ A C ]`, "9223372036854775807\n1\n")
}

func TestArbreCouvrantRevue(t *testing.T) {
	s := newSession(t)
	// grand entier contre decimal : compare exactement
	s.want(`MONTRE ARBRECOUVRANT [ [ A B 9007199254740996.0 ] [ A B 9007199254740995 ] ]`, "[9007199254740995 [[A B 9007199254740995]]]\n")
	s.want(`MONTRE ARBRECOUVRANT [ [ A B 3 ] [ A B 2.5 ] [ B C 1 ] ]`, "[3.5 [[B C 1] [A B 2.5]]]\n")
	// infinis refuses, total trop gros
	pf := " ; ARBRECOUVRANT ATTEND : " + formesAttendues["ARBRECOUVRANT"][0]
	s.want(`MONTRE ARBRECOUVRANT ( LISTE ( LISTE "A "B 1e308 * 10 ) )`, "ERR:ARBRECOUVRANT N'AIME PAS [A B +Inf]"+pf)
	s.want(`MONTRE ARBRECOUVRANT [ [ A B 1e308 ] [ B C 1e308 ] ]`, "ERR:CALCUL TROP GROS")
}

func TestDistanceEditionRevue(t *testing.T) {
	s := newSession(t)
	// sous-listes partagees : depliees, elles seraient enormes
	s.ok(`DONNE "L [ X ] REPETE 24 [ DONNE "L ( LISTE :L :L ) ]`)
	s.want(`ECRIS DISTANCEEDITION ( LISTE :L ) ( LISTE :L )`, "ERR:CLE TROP GROSSE")
	// sous-listes comparees comme =
	s.want(`ECRIS DISTANCEEDITION [ [ A b ] 1 ] [ [ a B ] 1.0 ] ECRIS DISTANCEEDITION ( LISTE [ 1 ] {1} ) ( LISTE {1} [ 1 ] )`, "0\n2\n")
}

func TestPremierVraiNeModifiePas(t *testing.T) {
	s := newSession(t)
	s.ok(`POUR GARDE :N
DONNE "VU :N
RENDS FAUX
FIN`)
	s.want(`MONTRE PREMIERVRAI 9007199254740993 9007199254740993 [ GARDE :? ] ECRIS :VU`, "[]\n9007199254740993\n")
}

func TestReunisToutOuRien(t *testing.T) {
	s := newSession(t)
	s.in.ensElements = maxEnsemble - 1
	s.want(`REUNIS "H "A "B`, "ERR:PLUS DE PLACE")
	if _, ok := s.in.groupes["H"]; ok || s.in.ensElements != maxEnsemble-1 {
		t.Fatalf("groupe garde apres refus, elements %d", s.in.ensElements)
	}
	s.want(`MONTRE GROUPES "H`, "[]\n")
	// une seule valeur : une seule place
	s.ok(`REUNIS "H "A "A`)
	s.want(`MONTRE GROUPES "H`, "[[A]]\n")
	s.want(`REUNIS "H "A "B`, "ERR:PLUS DE PLACE")
	s.want(`MONTRE GROUPES "H`, "[[A]]\n")
}

func TestToutesDistances128(t *testing.T) {
	s := newSession(t)
	// le detour qui deborde ne depend pas de l'ordre des endroits
	s.ok(`DONNEPROP "R "A [ [ B 9223372036854775807 ] [ D 1 ] ] DONNEPROP "R "B [ [ C 1 ] ] DONNEPROP "R "D [ [ C 1 ] ]`)
	s.ok(`TOUTESDISTANCES "D1 [ A B C D ] [ PROP "R :? ] TOUTESDISTANCES "D2 [ A D B C ] [ PROP "R :? ]`)
	s.want(`ECRIS PROP "D1 [ A C ] ECRIS PROP "D2 [ A C ]`, "2\n2\n")
	// un chemin passe au-dela d'un int64 puis redescend
	s.ok(`DONNEPROP "V "A [ [ B 9223372036854775807 ] ] DONNEPROP "V "B [ [ C 9223372036854775807 ] ] DONNEPROP "V "C [ [ D -9223372036854775807 ] ]`)
	s.ok(`TOUTESDISTANCES "E [ A ] [ PROP "V :? ]`)
	s.want(`ECRIS PROP "E [ A C ] ECRIS PROP "E [ A D ] ECRIS PROP "E [ C A ]`, "18446744073709551614\n9223372036854775807\n\n")
	// 2^64 (moitie haute 1, basse 0) n'est pas plus petit que 5
	s.ok(`DONNEPROP "H "A [ [ B 9223372036854775807 ] [ D 5 ] ] DONNEPROP "H "B [ [ C 9223372036854775807 ] ] DONNEPROP "H "C [ [ D 2 ] ]`)
	s.ok(`TOUTESDISTANCES "G [ A ] [ PROP "H :? ]`)
	s.want(`ECRIS PROP "G [ A D ] ECRIS PROP "G [ B D ]`, "5\n9223372036854775809\n")
	s.ok(`DONNEPROP "N "A [ [ B -9223372036854775808 ] ] DONNEPROP "N "B [ [ C -9223372036854775808 ] ]`)
	s.ok(`TOUTESDISTANCES "F [ A ] [ PROP "N :? ]`)
	s.want(`ECRIS PROP "F [ A C ] ECRIS PROP "F [ A B ]`, "-18446744073709551616\n-9223372036854775808\n")
}

func TestToutesDistancesCleInvalide(t *testing.T) {
	s := newSession(t)
	// chaque endroit tient, mais pas [ W W ] : rien n'est pose
	s.ok(`DONNE "W "X REPETE 19 [ DONNE "W MOT :W :W ]`)
	s.want(`TOUTESDISTANCES "D ( LISTE "A :W ) [ [ ] ]`, "ERR:CLE TROP GROSSE")
	s.want(`MONTRE PLIST "D`, "[]\n")
}

func TestGrapheOctets(t *testing.T) {
	s := newSession(t)
	old := maxOctetsGraphe
	defer func() { maxOctetsGraphe = old }()
	maxOctetsGraphe = 30
	s.want(`ECRIS COMPTE COMPOSANTES [ AAAAAAAAAA BBBBBBBBBB ] [ [ ] ]`, "2\n")
	s.want(`ECRIS COMPTE COMPOSANTES [ AAAAAAAAAA BBBBBBBBBB CCCCCCCCCC ] [ [ ] ]`, "ERR:PLUS DE PLACE")
}

func TestCumulsPlace(t *testing.T) {
	s := newSession(t)
	old := maxOctetsCumuls
	defer func() { maxOctetsCumuls = old }()
	maxOctetsCumuls = 100
	s.want(`ECRIS COMPTE CUMULS [ 1 2 3 4 ]`, "4\n")
	s.want(`DONNE "N DECALE 1 1000 ECRIS COMPTE CUMULS ( LISTE :N :N )`, "ERR:PLUS DE PLACE")
}

// Ctrl+C vu des le debut, meme sur peu d'elements
func TestArretPreparations(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "L [ 1 2 3 ] DONNE "M [ [ A ] [ B ] ] DONNE "W "BONJOUR`)
	l, m, w := variable(t, s, "L"), variable(t, s, "M"), variable(t, s, "W")
	xs, _ := s.in.vecteurElems(m)
	s.in.brk.Store(true)
	defer s.in.brk.Store(false)
	if _, err := s.in.cumuls([]Value{l}); !errors.Is(err, ErrInterrompu) {
		t.Errorf("CUMULS : %v", err)
	}
	if _, err := s.in.fenetres(w, NumberValue(2)); !errors.Is(err, ErrInterrompu) {
		t.Errorf("FENETRES : %v", err)
	}
	if _, err := s.in.ecrituresListes(xs); !errors.Is(err, ErrInterrompu) {
		t.Errorf("DISTANCEEDITION : %v", err)
	}
}
