package logo

import (
	"strings"
	"testing"
)

// TRANCHE avec un pas
func TestTranchePas(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS ( TRANCHE "ABCDEFG 2 7 3 )`, "BE\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 4 5 6 ] 1 6 2 )`, "[1 3 5]\n")
	s.want(`ECRIS ( TRANCHE "ABCDEFG 1 7 1 ) ECRIS ( TRANCHE "ABCDEFG 1 7 10 )`, "ABCDEFG\nA\n")
	// pas negatif : a rebours, de debut jusqu'a fin
	s.want(`ECRIS ( TRANCHE "ABCDEFG 7 1 -1 ) ECRIS ( TRANCHE "ABCDEFG 7 2 -2 )`, "GFEDCBA\nGEC\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 4 5 ] 5 1 -2 )`, "[5 3 1]\n")
	// sens oppose au pas : vide
	s.want(`MONTRE ( TRANCHE [ 1 2 3 ] 1 3 -1 ) MONTRE ( TRANCHE [ 1 2 3 ] 3 1 2 ) ECRIS COMPTE ( TRANCHE "ABC 1 3 -1 )`, "[]\n[]\n0\n")
	// bornes hors limites : la suite des rangs est gardee
	s.want(`MONTRE ( TRANCHE [ 1 2 3 4 5 6 ] -1 100 2 )`, "[1 3 5]\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 4 5 6 ] 0 100 2 )`, "[2 4 6]\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 4 5 6 ] 10 -5 -3 )`, "[4 1]\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 ] 9223372036854775807 -9223372036854775808 -1 )`, "[3 2 1]\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 ] -9223372036854775808 9223372036854775807 9223372036854775807 )`, "[]\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 ] -9223372036854775806 9223372036854775807 9223372036854775807 )`, "[1]\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 ] 1 9223372036854775807 9223372036854775807 )`, "[1]\n")
	s.want(`MONTRE ( TRANCHE [ 1 2 3 ] 3 -9223372036854775808 -9223372036854775808 )`, "[3]\n")
	// tableaux : indices dans l'origine du tableau, resultat d'origine 1
	s.want(`MONTRE ( TRANCHE { A B C D E } 1 5 2 ) MONTRE ( TRANCHE { A B C D E }@0 4 0 -2 )`, "{A C E}\n{E C A}\n")
	// caracteres non ASCII, long mot
	s.want(`ECRIS ( TRANCHE "éàüöç 1 5 2 ) ECRIS ( TRANCHE "éàüöç 5 1 -1 )`, "éüç\nçöüàé\n")
	long := strings.Repeat("ABCDÉ", 30)
	s.want(`ECRIS ( TRANCHE "`+long+` 5 150 5 )`, strings.Repeat("É", 30)+"\n")
	s.want(`ECRIS ( TRANCHE "`+long+` 4 6 )`, "DÉA\n")
	// formes a 2 et 3 donnees inchangees
	s.want(`ECRIS TRANCHE "BONJOUR 2 4 ECRIS ( TRANCHE "BONJOUR 4 ) MONTRE TRANCHE [ A B C D ] 2 3`, "ONJ\nJOUR\n[B C]\n")
	s.want(`ECRIS TRANCHE "BONJOUR -5 2 ECRIS COMPTE TRANCHE "BONJOUR 5 2 MONTRE TRANCHE { 1 2 3 }@0 1 9`, "BO\n0\n{2 3}\n")
	// erreurs
	s.want(`ECRIS ( TRANCHE "ABC 1 3 0 )`, "ERR:TRANCHE N'AIME PAS 0 ; TRANCHE ATTEND : SEQUENCE DEBUT FIN  OU  ( TRANCHE SEQUENCE DEBUT )  OU  ( TRANCHE SEQUENCE DEBUT FIN PAS )")
	s.want(`ECRIS ( TRANCHE "ABC 1 3 1.5 )`, "ERR:TRANCHE N'AIME PAS 1.5 ; TRANCHE ATTEND : SEQUENCE DEBUT FIN  OU  ( TRANCHE SEQUENCE DEBUT )  OU  ( TRANCHE SEQUENCE DEBUT FIN PAS )")
	s.want(`ECRIS ( TRANCHE "ABC 1 3 1 1 )`, "ERR:TROP DE DONNEES POUR TRANCHE ; TRANCHE ATTEND : SEQUENCE DEBUT FIN  OU  ( TRANCHE SEQUENCE DEBUT )  OU  ( TRANCHE SEQUENCE DEBUT FIN PAS )")
	s.in.SetLang("EN")
	s.want(`PRINT ( SLICE "ABCDEFG 2 7 3 )`, "BE\n")
}

// pas sur un tableau : la suite des indices garde son pas, meme avec des
// bornes tres loin du tableau
func TestTranchePasTableau(t *testing.T) {
	s := newSession(t)
	cas := [][3]string{
		{`-1073741825 3 2`, "[A C]", "{A C}"},
		{`1073741825 1 -2`, "[C A]", "{C A}"},
		{`-9223372036854775808 3 3`, "[A]", "{A}"},
		{`9223372036854775807 -9223372036854775808 -1`, "[C B A]", "{C B A}"},
		{`-9223372036854775806 9223372036854775807 9223372036854775807`, "[A]", "{A}"},
	}
	for _, c := range cas {
		s.want(`MONTRE ( TRANCHE [ A B C ] `+c[0]+` )`, c[1]+"\n")
		s.want(`MONTRE ( TRANCHE { A B C } `+c[0]+` )`, c[2]+"\n")
	}
	// origines non standard
	s.want(`MONTRE ( TRANCHE { A B C D }@-5 -9 0 2 )`, "{A C}\n")
	s.want(`MONTRE ( TRANCHE { A B C D }@1000000000 9223372036854775807 0 -2 )`, "{D B}\n")
	s.want(`MONTRE ( TRANCHE { A B C D }@-1000000000 -9223372036854775807 0 1000000000 )`, "{}\n")
	s.want(`MONTRE ( TRANCHE { A B C D }@-1000000000 -9223372036854775807 0 9223372036854775807 )`, "{}\n")
}
