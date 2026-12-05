package logo

import "testing"

// SOMME et PROD sur une liste ou un tableau, avec ou sans parentheses
func TestSommeListe(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS ( SOMME [ 1 2 3 ] ) ECRIS ( PRODUIT [ 2 3 4 ] )`, "6\n24\n")
	s.want(`ECRIS SOMME [ 1 2 3 ] ECRIS PRODUIT [ 2 3 4 ] ECRIS PROD { 2 5 }`, "6\n24\n10\n")
	s.want(`ECRIS ( SOMME { 1 2 3 } ) ECRIS SOMME { 1 2 3 }@0`, "6\n6\n")
	s.want(`ECRIS ( SOMME [ ] ) ECRIS ( PRODUIT [ ] ) ECRIS SOMME [ ]`, "0\n1\n0\n")
	s.want(`DONNE "L [ 4 5 ] ECRIS SOMME :L ECRIS ( SOMME :L ) + 1`, "9\n10\n")
	s.want(`ECRIS SOMME [ 1.5 2 ] ECRIS SOMME [ -1 1 ]`, "3.5\n0\n")
	s.want(`ECRIS SOMME LISTE 1 2 ECRIS SOMME FILTRE [ 1 2 3 4 ] [ :? > 2 ]`, "3\n7\n")
	// entiers exacts comme + et *
	s.want(`ECRIS SOMME [ 9007199254740993 1 ]`, "9007199254740994\n")
	s.want(`ECRIS PROD [ 100000000000 100000000000 ]`, "10000000000000000000000\n")
	// formes existantes inchangees
	s.want(`ECRIS SOMME 3 4 ECRIS ( SOMME 1 2 3 ) ECRIS ( SOMME 5 ) ECRIS PROD 6 7`, "7\n6\n5\n42\n")
	s.want(`ECRIS SOMME 3 4 + 1 ECRIS SOMME 1 SOMME 2 3`, "8\n6\n")
	s.want(`SI (SOMME [ 1 2 ]) > 2 [ ECRIS "OUI ] ECRIS SOMME [ 1 2 ] ECRIS "FIN`, "OUI\n3\nFIN\n")
	// erreurs
	s.want(`ECRIS SOMME [ 1 A ]`, "ERR:SOMME N'AIME PAS A")
	s.want(`ECRIS PROD [ 2 [ 3 ] ]`, "ERR:PROD N'AIME PAS [3]")
	s.want(`ECRIS SOMME 1 "A`, "ERR:SOMME N'AIME PAS A")
	s.want(`ECRIS SOMME`, "ERR:PAS ASSEZ DE DONNEES POUR SOMME")
	s.want(`ECRIS SOMME 1`, "ERR:PAS ASSEZ DE DONNEES POUR SOMME")
	s.in.SetLang("EN")
	s.want(`PRINT SUM [ 1 2 3 ] PRINT ( PRODUCT [ 2 3 ] )`, "6\n6\n")
}

// une liste ecrite en 1er argument est le seul : la traduction le sait
func TestSommeListeTraduction(t *testing.T) {
	s := newSession(t)
	cas := [][2]string{
		{`REPETE SOMME [1 2] [AV 10]`, `REPEAT SUM [1 2] [FORWARD 10]`},
		{`REPETE SOMME 1 2 [AV 10]`, `REPEAT SUM 1 2 [FORWARD 10]`},
		{`SI (SOMME {1 2}) > 2 [AV 10]`, `IF (SUM {1 2}) > 2 [FORWARD 10]`},
		{`ECRIS SOMME [1 2] REPETE 2 [AV 10]`, `PRINT SUM [1 2] REPEAT 2 [FORWARD 10]`},
		// origine collee au tableau : un seul terme
		{`REPETE SOMME {1 2}@0 [AV 10]`, `REPEAT SUM {1 2}@0 [FORWARD 10]`},
		{`REPETE SOMME {1 2}@-7 [AV 10]`, `REPEAT SUM {1 2}@-7 [FORWARD 10]`},
		{`REPETE ITEM 0 {3 4}@0 [AV 10]`, `REPEAT ITEM 0 {3 4}@0 [FORWARD 10]`},
	}
	for _, c := range cas {
		if got := s.in.TranslateProgram(c[0], true); got != c[1] {
			t.Errorf("%q\n  obtenu  %q\n  attendu %q", c[0], got, c[1])
		}
	}
}
