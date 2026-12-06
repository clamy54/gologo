package logo

import "testing"

func TestComposantes(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNEPROP "PONTS "A [ B ] DONNEPROP "PONTS "B [ C ] DONNEPROP "PONTS "D [ E ]`)
	s.want(`MONTRE COMPOSANTES [ A B C D E F ] [ PROP "PONTS :? ]`, "[[A B C] [D E] [F]]\n")
	// un lien compte dans les deux sens ; ordre de la liste
	s.want(`MONTRE COMPOSANTES [ F E C ] [ PROP "PONTS :? ]`, "[[F] [E] [C]]\n")
	s.want(`MONTRE COMPOSANTES [ F E D C B A ] [ PROP "PONTS :? ]`, "[[F] [E D] [C B A]]\n")
	// les endroits atteints entrent dans les groupes ; doublons
	s.want(`MONTRE COMPOSANTES [ A D ] [ PROP "PONTS :? ] MONTRE COMPOSANTES [ A A ] [ PROP "PONTS :? ]`, "[[A B C] [D E]]\n[[A B C]]\n")
	s.want(`MONTRE COMPOSANTES [ ] [ PROP "PONTS :? ]`, "[]\n")
	// iles d'une grille
	s.ok(`DONNE "G { { X X . } { . . X } { X . X } }`)
	s.want(`MONTRE COMPOSANTES POSITIONS "X :G [ FILTRE VOISINS :? :G [ ( ITEMMD :? :G ) = "X ] ]`, "[[[1 1] [1 2]] [[2 3] [3 3]] [[3 1]]]\n")
	// nombres
	s.want(`MONTRE COMPOSANTES [ 1 2 3 4 5 6 ] [ FILTRE ( LISTE :? + 2 ) [ :? <= 6 ] ]`, "[[1 3 5] [2 4 6]]\n")
	// erreurs
	pf := " ; COMPOSANTES ATTEND : " + formesAttendues["COMPOSANTES"][0]
	s.want(`MONTRE COMPOSANTES "A [ [ ] ]`, "ERR:COMPOSANTES N'AIME PAS A"+pf)
	s.want(`MONTRE COMPOSANTES [ A ] [ "B ]`, "ERR:COMPOSANTES N'AIME PAS B"+pf)
	s.in.SetLang("EN")
	s.want(`PRINT COUNT COMPONENTS [ A B C D E F ] [ GPROP "PONTS :? ]`, "3\n")
}

func TestArbreCouvrant(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE ARBRECOUVRANT [ [ A B 4 ] [ B C 1 ] [ A C 2 ] [ C D 7 ] [ B D 5 ] ]`, "[8 [[B C 1] [A C 2] [B D 5]]]\n")
	s.want(`MONTRE ARBRECOUVRANT [ ] MONTRE ARBRECOUVRANT [ [ A A 3 ] ]`, "[0 []]\n[0 []]\n")
	// decimaux, negatifs, egalites dans l'ordre de la liste
	s.want(`MONTRE ARBRECOUVRANT [ [ A B 1.5 ] [ B C -2 ] [ A C 0.5 ] ]`, "[-1.5 [[B C -2] [A C 0.5]]]\n")
	s.want(`MONTRE ARBRECOUVRANT [ [ A B 1 ] [ B C 1 ] [ A C 1 ] ]`, "[2 [[A B 1] [B C 1]]]\n")
	// deux groupes separes : chacun relie a part
	s.want(`MONTRE ARBRECOUVRANT [ [ A B 3 ] [ C D 2 ] [ A B 1 ] ]`, "[3 [[A B 1] [C D 2]]]\n")
	// endroits listes ou nombres ; grands entiers exacts
	s.want(`MONTRE ARBRECOUVRANT [ [ [ 1 1 ] [ 1 2 ] 9007199254740993 ] [ [ 1 2 ] 7 1 ] ]`, "[9007199254740994 [[[1 2] 7 1] [[1 1] [1 2] 9007199254740993]]]\n")
	// erreurs
	pf := " ; ARBRECOUVRANT ATTEND : " + formesAttendues["ARBRECOUVRANT"][0]
	s.want(`MONTRE ARBRECOUVRANT [ [ A B ] ]`, "ERR:ARBRECOUVRANT N'AIME PAS [A B]"+pf)
	s.want(`MONTRE ARBRECOUVRANT [ [ A B X ] ]`, "ERR:ARBRECOUVRANT N'AIME PAS [A B X]"+pf)
	s.want(`MONTRE ARBRECOUVRANT [ A ]`, "ERR:ARBRECOUVRANT N'AIME PAS A"+pf)
	s.want(`MONTRE ARBRECOUVRANT "A`, "ERR:ARBRECOUVRANT N'AIME PAS A"+pf)
	s.in.SetLang("EN")
	s.want(`PRINT FIRST SPANNINGTREE [ [ A B 4 ] [ B C 1 ] [ A C 2 ] ]`, "3\n")
}

func TestTriTopologique(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNEPROP "APRES "LEVER [ DOUCHE DEJEUNER ] DONNEPROP "APRES "DOUCHE [ HABILLER ] DONNEPROP "APRES "HABILLER [ PARTIR ] DONNEPROP "APRES "DEJEUNER [ PARTIR ]`)
	s.want(`MONTRE TRITOPOLOGIQUE [ PARTIR HABILLER DEJEUNER DOUCHE LEVER ] [ PROP "APRES :? ]`, "[LEVER DEJEUNER DOUCHE HABILLER PARTIR]\n")
	s.want(`MONTRE TRITOPOLOGIQUE [ LEVER ] [ PROP "APRES :? ]`, "[LEVER DOUCHE DEJEUNER HABILLER PARTIR]\n")
	s.want(`MONTRE TRITOPOLOGIQUE [ ] [ PROP "APRES :? ] MONTRE TRITOPOLOGIQUE [ C B A ] [ [ ] ]`, "[]\n[C B A]\n")
	// liens en double
	s.ok(`DONNEPROP "D "A [ B B ]`)
	s.want(`MONTRE TRITOPOLOGIQUE [ B A ] [ PROP "D :? ]`, "[A B]\n")
	// cycles
	s.ok(`DONNEPROP "APRES "PARTIR [ LEVER ]`)
	s.want(`MONTRE TRITOPOLOGIQUE [ LEVER ] [ PROP "APRES :? ]`, "ERR:TRITOPOLOGIQUE : LES LIENS FORMENT UN CYCLE")
	s.ok(`DONNEPROP "BOUCLE "A [ A ]`)
	s.want(`MONTRE TRITOPOLOGIQUE [ A ] [ PROP "BOUCLE :? ]`, "ERR:TRITOPOLOGIQUE : LES LIENS FORMENT UN CYCLE")
	s.in.SetLang("EN")
	err := s.in.RunString(`SHOW TOPOSORT [ A ] [ GPROP "BOUCLE :? ]`)
	if got := s.in.ErrorText(err); got != "TOPOSORT: THE LINKS FORM A CYCLE" {
		t.Errorf("obtenu %q", got)
	}
}

func TestToutesDistances(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNEPROP "ROUTES "A [ [ B 5 ] [ C 2 ] ] DONNEPROP "ROUTES "C [ [ B 1 ] [ D 7 ] ] DONNEPROP "ROUTES "B [ [ D 3 ] ]`)
	s.ok(`DONNEPROP "DIST "AUTRE 1 TOUTESDISTANCES "DIST [ A ] [ PROP "ROUTES :? ]`)
	s.want(`ECRIS PROP "DIST [ A D ] ECRIS PROP "DIST [ C D ] ECRIS PROP "DIST [ A B ] ECRIS PROP "DIST [ B B ] MONTRE PROP "DIST [ D A ] ECRIS PROP "DIST "AUTRE`,
		"6\n4\n3\n0\n[]\n1\n")
	// memes distances que CHEMINCOUT
	s.want(`MONTRE CHEMINCOUT "A [ PROP "ROUTES :? ] [ :? = "D ]`, "[6 [A C B D]]\n")
	// couts negatifs, plusieurs liens entre deux endroits : le moins cher
	s.ok(`DONNEPROP "N "A [ [ B 4 ] [ B 2 ] [ C 5 ] ] DONNEPROP "N "B [ [ C -3 ] ]`)
	s.ok(`TOUTESDISTANCES "DN [ A ] [ PROP "N :? ]`)
	s.want(`ECRIS PROP "DN [ A C ] ECRIS PROP "DN [ A B ] ECRIS PROP "DN [ B C ]`, "-1\n2\n-3\n")
	// positions
	s.ok(`TOUTESDISTANCES "DG [ [ 1 1 ] ] [ APPLIQUE VOISINS :? [ 2 2 ] [ LISTE :? 1 ] ]`)
	s.want(`ECRIS PROP "DG [ [ 1 1 ] [ 2 2 ] ] ECRIS PROP "DG [ [ 2 2 ] [ 1 2 ] ]`, "2\n1\n")
	// erreurs
	s.ok(`DONNEPROP "M "A [ [ B 1 ] ] DONNEPROP "M "B [ [ A -2 ] ]`)
	s.want(`TOUTESDISTANCES "E [ A ] [ PROP "M :? ]`, "ERR:TOUTESDISTANCES : CYCLE DE COUT NEGATIF")
	s.ok(`DONNEPROP "BOUCLE "A [ [ A -1 ] ]`)
	s.want(`TOUTESDISTANCES "E [ A ] [ PROP "BOUCLE :? ]`, "ERR:TOUTESDISTANCES : CYCLE DE COUT NEGATIF")
	pf := " ; TOUTESDISTANCES ATTEND : " + formesAttendues["TOUTESDISTANCES"][0]
	s.want(`TOUTESDISTANCES "E [ A ] [ [ [ B 1.5 ] ] ]`, "ERR:TOUTESDISTANCES N'AIME PAS [B 1.5]"+pf)
	s.want(`TOUTESDISTANCES "E [ A ] [ [ B ] ]`, "ERR:TOUTESDISTANCES N'AIME PAS B"+pf)
	s.want(`TOUTESDISTANCES [ X ] [ A ] [ [ ] ]`, "ERR:TOUTESDISTANCES N'AIME PAS [X]"+pf)
	s.want(`TOUTESDISTANCES "E INTERVALLE 1 2001 [ [ ] ]`, "ERR:TROP D'ETATS")
	s.ok(`DONNEPROP "GROS "A [ [ B 9223372036854775807 ] ] DONNEPROP "GROS "B [ [ C 1 ] ]`)
	s.ok(`TOUTESDISTANCES "E [ A ] [ PROP "GROS :? ]`)
	s.want(`ECRIS PROP "E [ A C ]`, "9223372036854775808\n")
	s.in.SetLang("EN")
	s.ok(`ALLDISTANCES "FAR [ A ] [ GPROP "ROUTES :? ]`)
	s.want(`PRINT GPROP "FAR [ A D ]`, "6\n")
	err := s.in.RunString(`ALLDISTANCES "E [ A ] [ GPROP "M :? ]`)
	if got := s.in.ErrorText(err); got != "ALLDISTANCES: NEGATIVE COST CYCLE" {
		t.Errorf("obtenu %q", got)
	}
}
