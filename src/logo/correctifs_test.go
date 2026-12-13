package logo

import (
	"fmt"
	"strings"
	"testing"
)

// SI suivi d'une ligne entre parentheses : la ligne est une instruction a part
func TestSiPuisParenthese(t *testing.T) {
	s := newSession(t)
	s.ok("POUR T :X\nSI :X > 0 [ECRIS \"POS]\n( ECRIS \"SUITE :X )\nFIN")
	s.want("T 1", "POS\nSUITE 1\n")
	s.want("T -1", "SUITE -1\n")
	s.want("SISINON 1 > 2 [ECRIS 1] [ECRIS 2]", "2\n")
}

// division entiere qui tombe juste : quotient entier exact, meme grand
func TestDivisionJuste(t *testing.T) {
	s := newSession(t)
	s.want("ECRIS 100000000000000000000 / 4", "25000000000000000000\n")
	s.want("ECRIS DIV 100000000000000000000 4", "25000000000000000000\n")
	s.want("ECRIS -9 / 3", "-3\n")
	s.want("ECRIS 7 / 2", "3.5\n")
}

// booleens ecrits dans la langue courante, partout
func TestBooleensAnglais(t *testing.T) {
	s := newSession(t)
	s.ok("ANGLAIS")
	s.want("SHOW LIST 1 = 1 2 = 3", "[TRUE FALSE]\n")
	s.want("SHOW GROUPBY [ 1 2 3 4 ] [ :? > 2 ]", "[[FALSE [1 2]] [TRUE [3 4]]]\n")
	s.want("PRINT WORD 1 = 1 \"X", "TRUEX\n")
	s.want("IF ITEM 1 LIST 1 = 1 2 [ PRINT \"OK ]", "OK\n")
	s.want("PRINT REMAINDER 1 = 1 2", "ERR:REMAINDER N'AIME PAS TRUE")
	s.ok("FRANCAIS")
	s.want("MONTRE LISTE 1 = 1 2 = 3", "[VRAI FAUX]\n")
}

// l'ecriture anglaise ne sert qu'a l'affichage : egalite et ensembles ne
// dependent pas de la langue, ni d'un autre interpreteur
func TestBooleensCanoniques(t *testing.T) {
	s := newSession(t)
	s.ok("DONNE \"L LISTE VRAI FAUX")
	s.ok("DONNE \"A TABLEAU 1 FIXEITEM 1 :A VRAI DONNE \"M LISTE :A 1 AJOUTEENSEMBLE \"E :M")
	s.ok("ANGLAIS")
	s.want("PRINT EQUALP :L [VRAI FAUX]", "TRUE\n")
	s.want("PRINT INSET? \"E :M", "TRUE\n")
	autre := newSession(t)
	autre.ok("DONNE \"X 1")
	s.want("SHOW LIST TRUE FALSE", "[TRUE FALSE]\n")
	autre.want("MONTRE LISTE VRAI FAUX", "[VRAI FAUX]\n")
}

// erreurs en anglais : operateurs, controle de REPETEPOUR, et liste partagee
// ecrite en temps borne
func TestBooleensErreursAnglais(t *testing.T) {
	s := newSession(t)
	s.ok("ANGLAIS")
	s.want("PRINT TRUE + 1", "ERR:+ N'AIME PAS TRUE")
	s.want("PRINT 1 + LIST TRUE FALSE", "ERR:+ N'AIME PAS [TRUE FALSE]")
	s.want("FOR (LIST TRUE 1 2) []", "ERR:FOR N'AIME PAS [TRUE 1 2]")
	s.ok("MAKE \"L LIST TRUE FALSE REPEAT 28 [MAKE \"L LIST :L :L]")
	if got := s.run("PRINT SUM :L 1"); len(got) > 300 {
		t.Errorf("apercu non borne : %d octets", len(got))
	}
}

// REPETEPOUR accepte une liste calculee
func TestRepetepourCalcule(t *testing.T) {
	s := newSession(t)
	s.ok("DONNE \"C [ K 1 3 ] DONNE \"B [ TAPE :K ]")
	s.want("REPETEPOUR :C :B", "123")
	s.want("REPETEPOUR ( PHRASE \"K 1 3 ) [ TAPE :K ]", "123")
	s.want("REPETEPOUR 3 [ TAPE 1 ]", "ERR:REPETEPOUR N'AIME PAS 3")
	s.want("REPETEPOUR I 1 3 [ TAPE :I ]", "ERR:REPETEPOUR N'AIME PAS I")
	s.ok("POUR CTRL\nRENDS [ K 1 3 ]\nFIN")
	s.want("REPETEPOUR CTRL [ TAPE :K ]", "123")
	// un groupe reste du code, sauf s'il commence par une operation
	s.want("REPETEPOUR (K 1 2) [ TAPE :K ]", "12")
	s.ok("POUR P\nTAPE \"X\nFIN")
	s.want("REPETEPOUR [K 1 2] (P)", "XX")
}

// racines rationnelles au-dela des diviseurs essayes un par un
func TestFactoriseGrandesRacines(t *testing.T) {
	s := newSession(t)
	s.want("ECRIS FACTORISE [ X^2 - 2000036X + 1000036000099 ]", "(X - 1000003)(X - 1000033)\n")
	s.want("ECRIS FACTORISE [ X^2 + 2X - 100000000160000000063 ]", "(X + 10000000009)(X - 10000000007)\n")
	s.want("ECRIS FACTORISE [ 3X^2 - 3000011X + 2000006 ]", "(3X - 2)(X - 1000003)\n")
	s.want("ECRIS FACTORISE [ X^2 - 2 ]", "X^2 - 2\n")
	s.want("ECRIS FACTORISE [ (X - 1000003)^3 ]", "(X - 1000003)^3\n")
	s.want("ECRIS FACTORISE [ (1000003X - 1000033) * (1000037X - 1000039) ]", "(1000003X - 1000033)(1000037X - 1000039)\n")
	s.want("ECRIS FACTORISE [ (X - 1000003) * (X - 1000033) * (X^58 + 1) ]", "(X - 1000003)(X - 1000033)(X^58 + 1)\n")
	s.want("ECRIS FACTORISE [ X^3 - 3000006X^2 + 3000012000011X - 1000006000011000006 ]", "(X - 1000001)(X - 1000002)(X - 1000003)\n")
	s.want("ECRIS FACTORISE [ (1000003X - 1000033)^4 ]", "(1000003X - 1000033)^4\n")
	// degre 60 dense, sans facteur repete : pas de PGCD rationnel couteux
	dense := "X^60"
	for k := 59; k >= 0; k-- {
		dense += fmt.Sprintf(" + %dX^%d", 1000000007+int64(k)*7919, k)
	}
	if got := s.run("ECRIS FACTORISE [ " + dense + " ]"); strings.Contains(got, "ERR") {
		t.Errorf("degre 60 dense : %s", got)
	}
}

// 11 chiffres significatifs, aussi pour les tres petits nombres
func TestChiffresSignificatifs(t *testing.T) {
	s := newSession(t)
	s.want("ECRIS SIN 180", "1.2246467991e-16\n")
	s.want("ECRIS 1 / 1099511627776", "9.0949470177e-13\n")
	s.want("ECRIS 1 / 3", "0.33333333333\n")
	s.want("ECRIS 1e300 / 3", "3.3333333333e+299\n")
	s.want("ECRIS 1.36777255235e-8 * 1.0", "1.3677725523e-08\n")
}
