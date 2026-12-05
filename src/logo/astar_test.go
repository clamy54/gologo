package logo

import "testing"

func TestCheminEstime(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "PAS [ APPLIQUE VOISINS :? [ 20 20 ] [ LISTE :? 1 ] ] DONNE "BUT [ :? = [ 20 20 ] ]`)
	s.ok(`DONNE "EST [ ( 20 - PREM :? ) + ( 20 - DER :? ) ]`)
	// meme cout que CHEMINCOUT, bien moins d'etats examines
	s.want(`ECRIS PREM CHEMINCOUT [ 1 1 ] :PAS :BUT ECRIS EXPLORES`, "38\n400\n")
	s.want(`ECRIS PREM CHEMINESTIME [ 1 1 ] :PAS :BUT :EST ECRIS EXPLORES`, "38\n39\n")
	s.want(`ECRIS COMPTE DER CHEMINESTIME [ 1 1 ] :PAS :BUT :EST`, "39\n")
	s.want(`MONTRE CHEMINESTIME [ 1 1 ] :PAS [ :? = [ 1 1 ] ] :EST ECRIS EXPLORES`, "[0 [[1 1]]]\n1\n")
	// estimation nulle : CHEMINCOUT
	s.want(`ECRIS PREM CHEMINESTIME [ 1 1 ] :PAS :BUT [ 0 ] ECRIS EXPLORES`, "38\n400\n")
	// but inaccessible : liste vide, tout est examine
	s.want(`MONTRE CHEMINESTIME [ 1 1 ] :PAS [ :? = [ 0 0 ] ] :EST ECRIS EXPLORES`, "[]\n400\n")

	// une estimation qui ne surestime pas, mais inegale : C est d'abord atteint
	// par le chemin cher, puis repris quand A en donne un moins cher
	s.ok(`DONNEPROP "R "S [ [ A 1 ] [ B 1 ] ] DONNEPROP "R "A [ [ C 1 ] ] DONNEPROP "R "B [ [ C 3 ] ] DONNEPROP "R "C [ [ G 10 ] ]`)
	s.ok(`DONNEPROP "H "A 10`)
	s.ok(`POUR H :E SI VIDE? PROP "H :E [ RENDS 0 ] RENDS PROP "H :E FIN`)
	s.want(`MONTRE CHEMINESTIME "S [ PROP "R :? ] [ :? = "G ] [ H :? ]`, "[12 [S A C G]]\n")
	s.want(`MONTRE CHEMINCOUT "S [ PROP "R :? ] [ :? = "G ]`, "[12 [S A C G]]\n")
	// une estimation qui surestime peut donner un chemin plus cher
	s.ok(`POUR TROP :E SI :E = "B [ RENDS 10 ] RENDS 0 FIN`)
	s.ok(`DONNEPROP "R2 "S [ [ A 1 ] [ B 4 ] ] DONNEPROP "R2 "A [ [ G 5 ] ] DONNEPROP "R2 "B [ [ G 1 ] ]`)
	s.want(`MONTRE CHEMINCOUT "S [ PROP "R2 :? ] [ :? = "G ]`, "[5 [S B G]]\n")
	s.want(`MONTRE CHEMINESTIME "S [ PROP "R2 :? ] [ :? = "G ] [ TROP :? ]`, "[6 [S A G]]\n")

	// EXPLORES suit aussi CHEMIN et ACCESSIBLES
	s.want(`ECRIS COMPTE ACCESSIBLES [ 1 1 ] [ VOISINS :? [ 3 3 ] ] ECRIS EXPLORES`, "9\n9\n")
	s.want(`ECRIS COMPTE CHEMIN 1 [ ( LISTE :? + 1 ) ] [ :? = 5 ] ECRIS EXPLORES`, "5\n5\n")

	// erreurs
	s.want(`ECRIS CHEMINESTIME 1 [ ( LISTE ( LISTE :? + 1 1 ) ) ] [ :? = 3 ] [ 0 - 1 ]`, "ERR:CHEMINESTIME N'AIME PAS -1 ; CHEMINESTIME ATTEND : "+formesAttendues["CHEMINESTIME"][0])
	s.want(`ECRIS CHEMINESTIME 1 [ ( LISTE ( LISTE :? + 1 1 ) ) ] [ :? = 3 ] [ "LOIN ]`, "ERR:CHEMINESTIME N'AIME PAS LOIN ; CHEMINESTIME ATTEND : "+formesAttendues["CHEMINESTIME"][0])
	s.want(`ECRIS CHEMINESTIME 1 [ ( LISTE ( LISTE :? + 1 1 ) ) ] [ :? = 3 ] 2`, "ERR:CHEMINESTIME N'AIME PAS 2 ; CHEMINESTIME ATTEND : "+formesAttendues["CHEMINESTIME"][0])
	s.ok(`RAZ`)
	s.want(`ECRIS EXPLORES`, "0\n")
	s.in.SetLang("EN")
	s.want(`SHOW ASTARPATH 1 [ ( LIST ( LIST :? + 1 1 ) ) ] [ :? = 3 ] [ 3 - :? ] PRINT EXPLORED`, "[2 [1 2 3]]\n3\n")
}

func TestCheminEstimeTraduction(t *testing.T) {
	s := newSession(t)
	c := [2]string{`MONTRE CHEMINESTIME 1 [(LISTE (LISTE :? + 1 1))] [:? = 3] [3 - :?] ECRIS EXPLORES`,
		`SHOW ASTARPATH 1 [(LIST (LIST :? + 1 1))] [:? = 3] [3 - :?] PRINT EXPLORED`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}
