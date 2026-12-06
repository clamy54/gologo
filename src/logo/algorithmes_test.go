package logo

import "testing"

func TestDistanceEdition(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS DISTANCEEDITION "CHAT "CHIEN ECRIS DISTANCEEDITION "KITTEN "SITTING ECRIS DISTANCEEDITION "MAISON "MAISONS`, "3\n3\n1\n")
	// casse et accents comme =, mot vide, nombres
	s.want(`ECRIS DISTANCEEDITION "chat "CHAT ECRIS DISTANCEEDITION "été "ÉTÉ ECRIS DISTANCEEDITION " "ABC ECRIS DISTANCEEDITION "ABC " ECRIS DISTANCEEDITION " "`, "0\n0\n3\n3\n0\n")
	s.want(`ECRIS DISTANCEEDITION 1234 1324 ECRIS DISTANCEEDITION "ABC "ABC`, "2\n0\n")
	// listes : des elements, compares comme =
	s.want(`ECRIS DISTANCEEDITION [ LE PETIT CHAT ] [ LE CHAT ] ECRIS DISTANCEEDITION [ ] [ A B ] ECRIS DISTANCEEDITION [ 1 [ A ] ] [ 1.0 [ a ] ]`, "1\n2\n0\n")
	// symetrique
	s.want(`ECRIS DISTANCEEDITION "SITTING "KITTEN ECRIS DISTANCEEDITION [ A C ] [ A B C ]`, "3\n1\n")
	// erreurs
	s.want(`ECRIS DISTANCEEDITION "ABC [ A B C ]`, "ERR:DISTANCEEDITION N'AIME PAS ABC ; DISTANCEEDITION ATTEND : "+formesAttendues["DISTANCEEDITION"][0])
	s.want(`ECRIS DISTANCEEDITION [ A ] "A`, "ERR:DISTANCEEDITION N'AIME PAS A ; DISTANCEEDITION ATTEND : "+formesAttendues["DISTANCEEDITION"][0])
	s.want(`ECRIS DISTANCEEDITION {1 2} "A`, "ERR:DISTANCEEDITION N'AIME PAS {1 2} ; DISTANCEEDITION ATTEND : "+formesAttendues["DISTANCEEDITION"][0])
	s.in.SetLang("EN")
	s.want(`PRINT EDITDISTANCE "HOUSE "HOUSES`, "1\n")
}

func TestPremierVrai(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS PREMIERVRAI 1 1000 [ :? * :? >= 500 ]`, "23\n")
	s.want(`ECRIS PREMIERVRAI 1 1000000 [ :? * :? >= 500000 ] ECRIS EXPLORES`, "708\n20\n")
	// aucun, intervalle vide, un seul nombre, tout vrai
	s.want(`MONTRE PREMIERVRAI 1 10 [ :? > 100 ] MONTRE PREMIERVRAI 6 5 [ VRAI ] ECRIS EXPLORES`, "[]\n[]\n0\n")
	s.want(`ECRIS PREMIERVRAI 5 5 [ VRAI ] MONTRE PREMIERVRAI 5 5 [ FAUX ] ECRIS PREMIERVRAI 1 100 [ VRAI ]`, "5\n[]\n1\n")
	s.want(`ECRIS PREMIERVRAI 1 100 [ :? = 100 ]`, "100\n")
	// negatifs, grands entiers
	s.want(`ECRIS PREMIERVRAI -100 100 [ :? >= -7 ] ECRIS PREMIERVRAI -100 -1 [ :? > -3 ]`, "-7\n-2\n")
	s.want(`ECRIS PREMIERVRAI 0 1000000000000000000000000000000 [ :? >= 123456789012345678901234567 ]`, "123456789012345678901234567\n")
	s.want(`ECRIS EXPLORES < 110`, "VRAI\n")
	// la condition voit :? et les variables
	s.ok(`DONNE "SEUIL 42`)
	s.want(`ECRIS PREMIERVRAI 0 100 [ :? >= :SEUIL ]`, "42\n")
	// erreurs
	pf := " ; PREMIERVRAI ATTEND : " + formesAttendues["PREMIERVRAI"][0]
	s.want(`ECRIS PREMIERVRAI 1 10 [ :? ]`, "ERR:PREMIERVRAI N'AIME PAS 6"+pf)
	s.want(`ECRIS PREMIERVRAI 1.5 10 [ VRAI ]`, "ERR:PREMIERVRAI N'AIME PAS 1.5"+pf)
	s.want(`ECRIS PREMIERVRAI 1 "A [ VRAI ]`, "ERR:PREMIERVRAI N'AIME PAS A"+pf)
	s.want(`ECRIS PREMIERVRAI 1 10 "A`, "ERR:PREMIERVRAI N'AIME PAS A"+pf)
	s.in.SetLang("EN")
	s.want(`PRINT FIRSTTRUE 1 1000 [ :? * :? >= 500 ] PRINT EXPLORED`, "23\n10\n")
}

func TestTraduitAlgorithmes(t *testing.T) {
	s := newSession(t)
	c := [2]string{`ECRIS DISTANCEEDITION "A "B ECRIS PREMIERVRAI 1 10 [:? > 3] MONTRE COMPOSANTES [A B] [PROP "L :?] MONTRE TRITOPOLOGIQUE [A] [PROP "L :?] MONTRE ARBRECOUVRANT [[A B 1]] TOUTESDISTANCES "D [A] [PROP "R :?]`,
		`PRINT EDITDISTANCE "A "B PRINT FIRSTTRUE 1 10 [:? > 3] SHOW COMPONENTS [A B] [GPROP "L :?] SHOW TOPOSORT [A] [GPROP "L :?] SHOW SPANNINGTREE [[A B 1]] ALLDISTANCES "D [A] [GPROP "R :?]`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}

func TestCumuls(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE CUMULS [ 3 1 4 1 5 ] MONTRE ( CUMULS [ 3 1 4 1 5 ] 0 ) MONTRE ( CUMULS [ 1 2 ] 10 )`, "[3 4 8 9 14]\n[0 3 4 8 9 14]\n[10 11 13]\n")
	s.want(`MONTRE CUMULS [ ] MONTRE ( CUMULS [ ] 0 ) MONTRE CUMULS [ 7 ]`, "[]\n[0]\n[7]\n")
	// tableaux, decimaux, grands entiers, mots numeriques
	s.want(`MONTRE CUMULS {1 2 3} MONTRE CUMULS {1 2}@0`, "{1 3 6}\n{1 3}@0\n")
	s.want(`MONTRE CUMULS [ 0.5 0.25 ] MONTRE CUMULS [ 9007199254740993 1 ] MONTRE CUMULS [ 007 "1,5 ]`, "[0.5 0.75]\n[9007199254740993 9007199254740994]\n[7 8.5]\n")
	// somme d'un morceau
	s.want(`DONNE "C ( CUMULS [ 3 1 4 1 5 ] 0 ) ECRIS ( ITEM 5 :C ) - ITEM 2 :C`, "6\n")
	// erreurs
	pf := " ; CUMULS ATTEND : " + formesAttendues["CUMULS"][0]
	s.want(`MONTRE CUMULS [ 1 A ]`, "ERR:CUMULS N'AIME PAS A"+pf)
	s.want(`MONTRE CUMULS [ A ]`, "ERR:CUMULS N'AIME PAS A"+pf)
	s.want(`MONTRE CUMULS [ [ 1 ] ]`, "ERR:CUMULS N'AIME PAS [1]"+pf)
	s.want(`MONTRE CUMULS "ABC`, "ERR:CUMULS N'AIME PAS ABC"+pf)
	s.want(`MONTRE ( CUMULS [ 1 ] "X )`, "ERR:CUMULS N'AIME PAS X"+pf)
	s.in.SetLang("EN")
	s.want(`SHOW RUNNINGSUMS [ 1 2 3 ] SHOW ( RUNNINGSUMS [ 1 2 3 ] 0 )`, "[1 3 6]\n[0 1 3 6]\n")
}

func TestFenetres(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE FENETRES [ 1 2 3 4 ] 2 MONTRE FENETRES [ 1 2 3 ] 3 MONTRE FENETRES [ 1 2 ] 5 MONTRE FENETRES [ ] 1`, "[[1 2] [2 3] [3 4]]\n[[1 2 3]]\n[]\n[]\n")
	s.want(`MONTRE FENETRES [ A [ B ] C ] 1`, "[[A] [[B]] [C]]\n")
	s.want(`MONTRE FENETRES "BONJOUR 3 MONTRE FENETRES "été 2 MONTRE FENETRES 12345 4 MONTRE FENETRES "A 2 MONTRE FENETRES " 1`, "[BON ONJ NJO JOU OUR]\n[ét té]\n[1234 2345]\n[]\n[]\n")
	// n plus grand que tout int64 : rien
	s.want(`MONTRE FENETRES [ 1 2 ] 9223372036854775808 MONTRE FENETRES "été 999999999999999999999999999999`, "[]\n[]\n")
	s.want(`MONTRE APPLIQUE FENETRES [ 4 8 1 9 2 ] 3 [ SOMME :? ]`, "[13 18 12]\n")
	// les fenetres sont des copies
	s.want(`DONNE "L [ 1 2 3 ] DONNE "F FENETRES :L 2 MONTRE :L MONTRE :F`, "[1 2 3]\n[[1 2] [2 3]]\n")
	// erreurs
	pf := " ; FENETRES ATTEND : " + formesAttendues["FENETRES"][0]
	s.want(`MONTRE FENETRES [ 1 2 ] 0`, "ERR:FENETRES N'AIME PAS 0"+pf)
	s.want(`MONTRE FENETRES [ 1 2 ] 1.5`, "ERR:FENETRES N'AIME PAS 1.5"+pf)
	s.want(`MONTRE FENETRES [ 1 2 ] "A`, "ERR:FENETRES N'AIME PAS A"+pf)
	s.want(`MONTRE FENETRES {1 2} 1`, "ERR:FENETRES N'AIME PAS {1 2}"+pf)
	s.want(`MONTRE FENETRES INTERVALLE 1 100000 50000`, "ERR:PLUS DE PLACE")
	s.in.SetLang("EN")
	s.want(`SHOW WINDOWS [ 1 2 3 ] 2 SHOW WINDOWS "HELLO 4`, "[[1 2] [2 3]]\n[HELL ELLO]\n")
}

func TestTraduitCumulsFenetres(t *testing.T) {
	s := newSession(t)
	c := [2]string{`MONTRE CUMULS [1 2] MONTRE (CUMULS [1 2] 0) MONTRE APPLIQUE FENETRES [1 2 3] 2 [SOMME :?]`,
		`SHOW RUNNINGSUMS [1 2] SHOW (RUNNINGSUMS [1 2] 0) SHOW MAP WINDOWS [1 2 3] 2 [SUM :?]`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}
