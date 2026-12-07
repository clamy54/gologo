package logo

import (
	"math/big"
	"testing"
)

func TestFractionsBase(t *testing.T) {
	s := newSession(t)
	// simplification, signe, retour a l'entier
	s.want(`MONTRE FRACTION 1 3 MONTRE FRACTION 2 4 MONTRE FRACTION 4 2 MONTRE FRACTION -2 4 MONTRE FRACTION 2 -4 MONTRE FRACTION -2 -4 MONTRE FRACTION 0 5`,
		"1/3\n1/2\n2\n-1/2\n-1/2\n1/2\n0\n")
	s.want(`ECRIS FRACTION? FRACTION 4 2 ECRIS FRACTION? FRACTION 1 2 ECRIS FRACTION? 0.5 ECRIS FRACTION? 3 ECRIS FRACTION? "A ECRIS FRACTION? "3/4 ECRIS FRACTION? "4/2`,
		"FAUX\nVRAI\nFAUX\nFAUX\nFAUX\nVRAI\nFAUX\n")
	// calculs exacts
	s.want(`MONTRE ( FRACTION 1 3 ) + ( FRACTION 1 6 ) MONTRE ( FRACTION 1 3 ) * 3 MONTRE ( FRACTION 1 2 ) - 1 MONTRE ( FRACTION 2 3 ) / ( FRACTION 4 9 ) MONTRE 1 / FRACTION 1 3`,
		"1/2\n1\n-1/2\n3/2\n3\n")
	s.want(`ECRIS 3 * FRACTION 1 8 ECRIS DIFF FRACTION 1 2 FRACTION 1 3 ECRIS DIV 1 FRACTION 2 3`, "3/8\n1/6\n3/2\n")
	// un decimal rend le resultat decimal
	s.want(`ECRIS ( FRACTION 1 2 ) + 0.25 ECRIS 0.5 * FRACTION 1 3 ECRIS ( FRACTION 1 4 ) / 0.5`, "0.75\n0.16666666667\n0.5\n")
	// puissances
	s.want(`ECRIS PUISSANCE ( FRACTION 2 3 ) 2 ECRIS PUISSANCE ( FRACTION 2 3 ) -2 ECRIS PUISSANCE ( FRACTION -1 2 ) 3 ECRIS PUISSANCE ( FRACTION 2 3 ) 0 ECRIS PUISSANCE ( FRACTION 1 4 ) 0.5`,
		"4/9\n9/4\n-1/8\n1\n0.5\n")
	// sans CALCULEXACT, un entier a une puissance negative reste decimal
	s.want(`ECRIS PUISSANCE 2 -1`, "0.5\n")
	// arrondis, valeur absolue, oppose
	s.want(`ECRIS ARRONDI FRACTION 7 2 ECRIS ARRONDI FRACTION -7 2 ECRIS ARRONDI FRACTION 1 3 ECRIS ENT FRACTION -7 2 ECRIS TRONQUE FRACTION -7 2 ECRIS ENT FRACTION 7 2`,
		"4\n-4\n0\n-4\n-3\n3\n")
	s.want(`ECRIS VALABS FRACTION -7 2 ECRIS - FRACTION 1 2 ECRIS MOINS FRACTION -1 2 DONNE "F FRACTION 1 3 ECRIS -:F`, "7/2\n-1/2\n1/2\n-1/3\n")
	// fonctions : decimal
	s.want(`ECRIS RC FRACTION 1 4 ECRIS COS FRACTION 1 2`, "0.5\n0.99996192306\n")
	// numerateur, denominateur
	s.want(`ECRIS NUMERATEUR FRACTION 6 8 ECRIS DENOMINATEUR FRACTION 6 8 ECRIS NUMERATEUR FRACTION -6 8 ECRIS DENOMINATEUR FRACTION -6 8 ECRIS NUMERATEUR 5 ECRIS DENOMINATEUR 5 ECRIS NUMERATEUR "3/9`,
		"3\n4\n-3\n4\n5\n1\n1\n")
	// decimal, versfraction
	s.want(`ECRIS DECIMAL FRACTION 1 4 ECRIS DECIMAL FRACTION 1 3 ECRIS DECIMAL 7`, "0.25\n0.33333333333\n7\n")
	s.want(`ECRIS VERSFRACTION 0.75 ECRIS VERSFRACTION 0.1 ECRIS VERSFRACTION 1 / 3 ECRIS VERSFRACTION 10 / 3 ECRIS VERSFRACTION -1.25 ECRIS VERSFRACTION 4 ECRIS VERSFRACTION FRACTION 2 6 ECRIS VERSFRACTION 1234567.891`,
		"3/4\n1/10\n1/3\n10/3\n-5/4\n4\n1/3\n1234567891/1000\n")
	s.want(`ECRIS VERSFRACTION 0.333333333333 ECRIS VERSFRACTION 0.3333`, "1/3\n3333/10000\n")
}

func TestFractionsComparaisons(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS ( FRACTION 1 2 ) = 0.5 ECRIS ( FRACTION 1 3 ) = 0.33333333333 ECRIS ( FRACTION 2 4 ) = FRACTION 1 2 ECRIS ( FRACTION 4 2 ) = 2 ECRIS ( FRACTION 1 2 ) = "1/2 ECRIS ( FRACTION 1 2 ) = "2/4 ECRIS ( FRACTION 1 2 ) = "A`,
		"VRAI\nFAUX\nVRAI\nVRAI\nVRAI\nFAUX\nFAUX\n") // un mot : par son ecriture
	s.want(`ECRIS ( FRACTION 1 3 ) < FRACTION 1 2 ECRIS ( FRACTION 1 3 ) > 0.3 ECRIS ( FRACTION 7 2 ) >= 4 ECRIS ( FRACTION 1 2 ) <= 0.5 ECRIS ( FRACTION 1 2 ) <> 0.5 ECRIS EGAL? FRACTION 1 2 0.5`,
		"VRAI\nVRAI\nFAUX\nVRAI\nFAUX\nVRAI\n")
	// tres grands nombres : la comparaison reste exacte
	s.want(`ECRIS ( FRACTION 1 9007199254740993 ) < FRACTION 1 9007199254740992`, "VRAI\n")
	// TRIE, MAX, MIN : par valeur, decimaux compris
	s.want(`MONTRE TRIE ( LISTE FRACTION 1 2 0.4 FRACTION 1 3 1 "B FRACTION -5 2 ) ECRIS MAX ( LISTE FRACTION 1 2 0.4 FRACTION 2 3 ) ECRIS MIN ( LISTE FRACTION 1 2 0.4 FRACTION 2 3 )`,
		"[-5/2 1/3 0.4 1/2 1 B]\n2/3\n0.4\n")
	// SOMME, PRODUIT, VSOMME, VFOIS, CUMULS : exacts
	s.want(`ECRIS SOMME ( LISTE FRACTION 1 2 FRACTION 1 3 FRACTION 1 6 ) ECRIS PRODUIT ( LISTE FRACTION 2 3 FRACTION 3 4 ) ECRIS ( SOMME FRACTION 1 2 0.25 )`, "1\n1/2\n0.75\n")
	s.want(`MONTRE VSOMME ( LISTE FRACTION 1 2 1 ) [ 1 1 ] MONTRE VDIFF [ 1 1 ] ( LISTE FRACTION 1 3 0 ) MONTRE VFOIS FRACTION 1 2 [ 2 3 ] MONTRE CUMULS ( LISTE FRACTION 1 2 FRACTION 1 3 FRACTION 1 6 )`,
		"[3/2 2]\n[2/3 1]\n[1 3/2]\n[1/2 5/6 1]\n")
}

func TestFractionsCles(t *testing.T) {
	s := newSession(t)
	// carnet : la fraction simplifiee est la cle
	s.ok(`DONNEPROP "C FRACTION 2 4 "OUI`)
	s.want(`ECRIS PROP "C FRACTION 1 2 ECRIS PROP "C "1/2`, "OUI\nOUI\n")
	s.ok(`DONNEPROP "C ( LISTE FRACTION 1 3 2 ) "LISTE`)
	s.want(`ECRIS PROP "C ( LISTE FRACTION 2 6 2 )`, "LISTE\n")
	// ensembles : 1/2, 2/4 et 0.5 sont la meme valeur ; "2/4 est un mot a part
	s.ok(`AJOUTEENSEMBLE "E FRACTION 2 4 AJOUTEENSEMBLE "E 0.5 AJOUTEENSEMBLE "E "1/2 AJOUTEENSEMBLE "E FRACTION 1 3`)
	s.want(`ECRIS TAILLEENSEMBLE "E ECRIS DANSENSEMBLE? "E FRACTION 1 2 ECRIS DANSENSEMBLE? "E "2/4 ECRIS DANSENSEMBLE? "E FRACTION 2 6`, "2\nVRAI\nFAUX\nVRAI\n")
	s.want(`ECRIS COMPTE SANSDOUBLONS ( LISTE FRACTION 1 2 FRACTION 2 4 FRACTION 1 3 )`, "2\n")
}

func TestFractionsGrandsNombres(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE FRACTION 100000000000000000000 300000000000000000001`, "100000000000000000000/300000000000000000001\n")
	s.want(`DONNE "F FRACTION 1 3 REPETE 7 [ DONNE "F :F * :F ] ECRIS DENOMINATEUR :F`, "11790184577738583171520872861412518665678211592275841109096961\n")
	s.want(`ECRIS ( FRACTION 10000000000000000000001 3 ) * 3`, "10000000000000000000001\n")
	s.want(`ECRIS PUISSANCE ( FRACTION 3 2 ) 100`, "515377520732011331036461129765621272702107522001/1267650600228229401496703205376\n")
}

func TestFractionsMotsEtAffichage(t *testing.T) {
	s := newSession(t)
	// un mot "3/4 se calcule comme une fraction
	s.want(`ECRIS "3/4 + 1 ECRIS NOMBRE? "3/4 ECRIS NOMBRE? "3/0 ECRIS NOMBRE? "3/A ECRIS "-3/4 * 4 ECRIS "6/8 * 1`, "7/4\nVRAI\nFAUX\nFAUX\n-3\n3/4\n")
	// affichage, et relecture d'une fraction ecrite
	s.want(`TAPE FRACTION 1 3 ECRIS " MONTRE ( LISTE FRACTION -1 3 "A ) ECRIS MOT "X FRACTION 1 3 ECRIS COMPTE FRACTION 1 3 ECRIS PREM FRACTION 2 3`,
		"1/3\n[-1/3 A]\nX1/3\n3\n2\n")
	s.want(`DONNE "M MOT FRACTION 1 3 " ECRIS :M + FRACTION 1 6`, "1/2\n")
	// une liste qui contient une fraction se compare comme =
	s.want(`ECRIS ( LISTE FRACTION 1 2 ) = ( LISTE FRACTION 2 4 )`, "VRAI\n")
}

func TestFractionsFichier(t *testing.T) {
	s := newSession(t)
	s.fichier("n.txt", "1/2 3/4\n")
	// LISFICHIER "NOMBRES ne change pas : il coupe sur ce qui n'est pas un chiffre
	s.want(`MONTRE LISFICHIER "n.txt "NOMBRES`, "[[1 2 3 4]]\n")
	s.ok(`OUVREECRITURE "F.TXT FIXEECRITURE "F.TXT ECRIS FRACTION 1 3 ECRIS ( LISTE FRACTION 2 3 4 ) FERME "F.TXT FIXEECRITURE []`)
	s.want(`OUVRELECTURE "F.TXT FIXELECTURE "F.TXT DONNE "L LISLIGNE DONNE "M LISLIGNE FIXELECTURE [] FERME "F.TXT ECRIS :L + 1 ECRIS :M`, "4/3\n2/3 4\n")
}

func TestCalculExact(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS 7 / 2 ECRIS CALCULEXACT?`, "3.5\nFAUX\n")
	s.ok(`CALCULEXACT "VRAI`)
	s.want(`ECRIS 7 / 2 ECRIS 6 / 3 ECRIS ( 1 / 3 ) + ( 1 / 3 ) + ( 1 / 3 ) ECRIS ( 1 / 3 ) * 3 = 1 ECRIS CALCULEXACT? ECRIS DIV 7 2`,
		"7/2\n2\n1\nVRAI\nVRAI\n7/2\n")
	// les decimaux restent decimaux
	s.want(`ECRIS 0.5 / 2 ECRIS 1 / 4 + 0.5 ECRIS PUISSANCE 2 -2 ECRIS 9007199254740993 / 3`, "0.25\n0.75\n1/4\n3002399751580331\n")
	s.want(`ECRIS 1 / 0`, "ERR:DIVISION PAR ZERO")
	s.ok(`CALCULEXACT "FAUX`)
	s.want(`ECRIS 7 / 2`, "3.5\n")
	// RAZ remet le mode a FAUX ; VE non
	s.ok(`CALCULEXACT "VRAI VE`)
	s.want(`ECRIS 7 / 2`, "7/2\n")
	s.ok(`RAZ`)
	s.want(`ECRIS 7 / 2 ECRIS CALCULEXACT?`, "3.5\nFAUX\n")
	s.want(`CALCULEXACT "PEUTETRE`, "ERR:CALCULEXACT N'AIME PAS PEUTETRE")
	s.in.SetLang("EN")
	s.ok(`EXACTMATH "TRUE`)
	s.want(`PRINT 7 / 2 PRINT EXACTMATH? PRINT EXACTMATHP`, "7/2\nTRUE\nTRUE\n")
}

func TestFractionsErreurs(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS FRACTION 1 0`, "ERR:DIVISION PAR ZERO")
	s.want(`ECRIS ( FRACTION 1 2 ) / 0`, "ERR:DIVISION PAR ZERO")
	s.want(`ECRIS PUISSANCE 0 -1`, "+Inf\n") // comme avant, hors CALCULEXACT
	s.want(`CALCULEXACT "VRAI ECRIS PUISSANCE 0 -1`, "ERR:DIVISION PAR ZERO")
	s.ok(`CALCULEXACT "FAUX`)
	pf := " ; FRACTION ATTEND : " + formesAttendues["FRACTION"][0]
	s.want(`ECRIS FRACTION 1.5 2`, "ERR:FRACTION N'AIME PAS 1.5"+pf)
	s.want(`ECRIS FRACTION "A 2`, "ERR:FRACTION N'AIME PAS A"+pf)
	s.want(`ECRIS QUOT FRACTION 1 2 2`, "ERR:QUOT N'AIME PAS 1/2")
	s.want(`ECRIS RESTE 7 FRACTION 1 2`, "ERR:RESTE N'AIME PAS 1/2")
	s.want(`ECRIS MODULO FRACTION 7 2 2`, "ERR:MODULO N'AIME PAS 7/2")
	s.want(`ECRIS QUOT FRACTION 4 2 2 ECRIS QUOT 7.5 2`, "1\n3\n")
	s.want(`ECRIS NUMERATEUR 0.5`, "ERR:NUMERATEUR N'AIME PAS 0.5")
	s.want(`ECRIS HASARD FRACTION 7 2`, "ERR:HASARD N'AIME PAS 7/2")
	s.in.SetLang("EN")
	for src, want := range map[string]string{
		`PRINT QUOT FRACTION 1 2 2`: "INTQUOTIENT DOESN'T LIKE 1/2",
		`PRINT FRACTION 1 0`:        "DIVISION BY ZERO",
	} {
		if got := s.in.ErrorText(s.in.RunString(src)); got != want {
			t.Errorf("%s : %q", src, got)
		}
	}
}

// sans fraction ni CALCULEXACT, rien ne change
func TestFractionsRienNeChange(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS 7 / 2 ECRIS 1 / 3 ECRIS 6 / 3 ECRIS 0.1 + 0.2 ECRIS PUISSANCE 2 10 ECRIS 9007199254740993 + 1 ECRIS "007 = 7 ECRIS QUOT 7 2 ECRIS ARRONDI 2.5`,
		"3.5\n0.33333333333\n2\n0.3\n1024\n9007199254740994\nFAUX\n3\n3\n")
	s.want(`MONTRE [ 1/3 2 ] ECRIS COMPTE [ 1/3 ]`, "[1 / 3 2]\n3\n")
}

// une fraction se sauve et se relit
func TestFractionsSource(t *testing.T) {
	s := newSession(t)
	src, err := valueSource(ratResult(big.NewRat(-1, 3)))
	if err != nil || src != "( FRACTION -1 3 )" {
		t.Fatalf("source %q %v", src, err)
	}
	s.ok(`DONNE "L ( LISTE FRACTION 1 3 "A ) DONNE "F FRACTION 2 3`)
	for _, nom := range []string{"L", "F"} {
		v, _ := s.in.lookupVar(nom)
		line, err := donneSource(nom, v)
		if err != nil {
			t.Fatal(err)
		}
		s.ok(line)
	}
	s.want(`MONTRE :L ECRIS :F + FRACTION 1 3 ECRIS FRACTION? PREM :L`, "[1/3 A]\n1\nVRAI\n")
}

func TestTraduitFractions(t *testing.T) {
	s := newSession(t)
	c := [2]string{`ECRIS FRACTION 1 3 ECRIS NUMERATEUR 1 ECRIS DENOMINATEUR 1 ECRIS FRACTION? 1 ECRIS DECIMAL 1 ECRIS VERSFRACTION 0.5 CALCULEXACT "VRAI ECRIS CALCULEXACT? MONTRE RESOUSSYSTEME [[X + Y = 2] [X - Y = 0]]`,
		`PRINT FRACTION 1 3 PRINT NUMERATOR 1 PRINT DENOMINATOR 1 PRINT FRACTION? 1 PRINT DECIMAL 1 PRINT TOFRACTION 0.5 EXACTMATH "VRAI PRINT EXACTMATH? SHOW SOLVESYSTEM [[X + Y = 2] [X - Y = 0]]`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}

func TestFractionsBornes(t *testing.T) {
	s := newSession(t)
	s.want(`DONNE "F FRACTION 1 3 REPETE 30 [ DONNE "F :F * :F ]`, "ERR:CALCUL TROP GROS")
	s.want(`ECRIS PUISSANCE ( FRACTION 1 2 ) 3000000`, "ERR:CALCUL TROP GROS")
	s.want(`ECRIS PUISSANCE ( FRACTION 2 3 ) -3000000`, "ERR:CALCUL TROP GROS")
	s.want(`ECRIS PUISSANCE ( FRACTION 1 2 ) 100000000000000000000`, "ERR:CALCUL TROP GROS")
	s.want(`ECRIS PUISSANCE ( FRACTION 1 2 ) 20`, "1/1048576\n")
	s.want(`ECRIS NOMBRE? MOT ( PUISSANCE 10 200000 ) "/3`, "VRAI\n")
	s.want(`DONNE "W MOT PUISSANCE 10 1000000 PUISSANCE 10 300000 ECRIS NOMBRE? MOT :W "/3 ECRIS NOMBRE? MOT "1/ :W ECRIS NOMBRE? :W`, "FAUX\nFAUX\nFAUX\n")
	s.want(`DONNE "W MOT PUISSANCE 10 1000000 PUISSANCE 10 200000 ECRIS NOMBRE? MOT :W "/3 ECRIS NOMBRE? :W`, "VRAI\nVRAI\n")
	s.want(`ECRIS NOMBRE? MOT ( PUISSANCE 10 2000 ) "/3`, "VRAI\n")
	s.want(`ECRIS PUISSANCE 2 100000000000`, "+Inf\n") // entiers : comme avant
}

func TestFractionsEgaliteCoherente(t *testing.T) {
	s := newSession(t)
	// un decimal compte pour son ecriture, partout pareil
	s.want(`DONNE "F FRACTION 1 10 ECRIS :F = 0.1 ECRIS :F < 0.1 ECRIS :F > 0.1 MONTRE TRIE ( LISTE 0.1 :F )`,
		"VRAI\nFAUX\nFAUX\n[0.1 1/10]\n")
	s.want(`ECRIS ( FRACTION 1 3 ) = 0.3333333333333333 ECRIS ( FRACTION 1 3 ) > 0.3333333333333333`, "FAUX\nVRAI\n")
	// une fraction finie n'est pas l'infini, meme si elle deborde en decimal
	s.want(`DONNE "G FRACTION PUISSANCE 10 400 3 ECRIS :G = EXP 1000 ECRIS :G < EXP 1000 ECRIS ( MOINS :G ) > MOINS EXP 1000`,
		"FAUX\nVRAI\nVRAI\n")
	s.want(`DONNE "A FRACTION PUISSANCE 10 400 3 DONNE "B :A + 1 MONTRE ( PREM TRIE ( LISTE :B :A ) ) = :A`, "VRAI\n")
	// mots : par l'ecriture, la fraction ecrite comme le decimal qu'elle vaut
	s.want(`ECRIS ( FRACTION 1 2 ) = "0.5 ECRIS ( FRACTION 1 2 ) = "1/2 ECRIS ( FRACTION 1 2 ) = "2/4 ECRIS "2/4 = FRACTION 1 2`,
		"VRAI\nVRAI\nFAUX\nFAUX\n")
	// listes, ensembles, doublons
	s.want(`DONNE "L ( LISTE FRACTION 1 2 ) ECRIS :L = [ 0.5 ] ECRIS :L = [ 1/2 ] AJOUTEENSEMBLE "E :L ECRIS DANSENSEMBLE? "E [ 0.5 ]`,
		"VRAI\nFAUX\nVRAI\n")
	s.want(`ECRIS ( LISTE FRACTION 1 3 ) = ( LISTE 1 / 3 )`, "FAUX\n")
	s.want(`AJOUTEENSEMBLE "E2 FRACTION 1 10 ECRIS DANSENSEMBLE? "E2 0.1 ECRIS DANSENSEMBLE? "E2 "1/10`, "VRAI\nVRAI\n")
	s.want(`MONTRE SANSDOUBLONS ( LISTE FRACTION 1 2 0.5 ) MONTRE SANSDOUBLONS ( LISTE ( LISTE FRACTION 1 2 ) [ 0.5 ] )`,
		"[0.5]\n[[0.5]]\n")
	s.want(`MONTRE SANSDOUBLONS ( LISTE FRACTION 1 3 "1/3 FRACTION 2 3 )`, "[1/3 2/3]\n")
}

func TestFractionsMotsEntiers(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS QUOT "18014398509481986/2 1 ECRIS PUISSANCE ( FRACTION 2 3 ) "4/2 ECRIS RESTE "9/3 2`,
		"9007199254740993\n4/9\n1\n")
	s.want(`ECRIS QUOT "3/2 1`, "ERR:QUOT N'AIME PAS 3/2")
}
