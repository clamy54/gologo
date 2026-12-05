package logo

import (
	"strings"
	"testing"
)

func TestBasesLargeur(t *testing.T) {
	s := newSession(t)
	// formes courtes inchangees
	s.want(`ECRIS HEXA 255 ECRIS BINAIRE 10 ECRIS VERSBASE 255 8 ECRIS OCTAL 8 ECRIS OCTAL 493`, "FF\n1010\n377\n10\n755\n")
	s.want(`ECRIS OCTAL 0 ECRIS OCTAL -8 ECRIS DEPUISBASE OCTAL 511 8`, "0\n-10\n511\n")
	// largeur : zeros a gauche
	s.want(`ECRIS ( BINAIRE 5 8 ) ECRIS ( HEXA 10 2 ) ECRIS ( OCTAL 7 3 ) ECRIS ( VERSBASE 5 2 8 )`, "00000101\n0A\n007\n00000101\n")
	s.want(`ECRIS ( BINAIRE 0 4 ) ECRIS ( HEXA 0 0 ) ECRIS ( BINAIRE 5 0 )`, "0000\n0\n101\n")
	// jamais coupe ; signe hors largeur
	s.want(`ECRIS ( HEXA 4096 2 ) ECRIS ( HEXA -10 4 ) ECRIS ( BINAIRE -5 1 )`, "1000\n-000A\n-101\n")
	// grand entier
	s.want(`ECRIS ( HEXA PUISSANCE 2 64 20 )`, "00010000000000000000\n")
	// relecture
	s.want(`ECRIS DEPUISBASE ( BINAIRE 5 8 ) 2 ECRIS DEPUISBASE "ff 16`, "5\n255\n")
	// largeur maximale
	s.want(`ECRIS COMPTE ( BINAIRE 1 10000 )`, "10000\n")
	// erreurs
	formes := func(fr string) string {
		return " ; " + strings.Fields(fr)[0] + " ATTEND : " + formesAttendues[strings.Fields(fr)[0]][0]
	}
	s.want(`ECRIS ( BINAIRE 5 -1 )`, "ERR:BINAIRE N'AIME PAS -1"+formes("BINAIRE"))
	s.want(`ECRIS ( HEXA 5 2.5 )`, "ERR:HEXA N'AIME PAS 2.5"+formes("HEXA"))
	s.want(`ECRIS ( OCTAL 5 10001 )`, "ERR:OCTAL N'AIME PAS 10001"+formes("OCTAL"))
	s.want(`ECRIS ( OCTAL 5 "A )`, "ERR:OCTAL N'AIME PAS A"+formes("OCTAL"))
	s.want(`ECRIS ( VERSBASE 5 2 [ 8 ] )`, "ERR:VERSBASE N'AIME PAS [8]"+formes("VERSBASE"))
	s.want(`ECRIS ( HEXA 5 2 3 )`, "ERR:TROP DE DONNEES POUR HEXA"+formes("HEXA"))
	s.want(`ECRIS OCTAL 1.5`, "ERR:OCTAL N'AIME PAS 1.5"+formes("OCTAL"))
	s.in.SetLang("EN")
	s.want(`PRINT OCT 8 PRINT ( OCT 7 3 ) PRINT ( HEX 10 2 ) PRINT ( BIN 5 8 ) PRINT ( TOBASE 35 36 3 )`, "10\n007\n0A\n00000101\n00Z\n")
	err := s.in.RunString(`PRINT ( BIN 5 -1 )`)
	want := "BIN DOESN'T LIKE -1 ; BIN EXPECTS: " + formesAttendues["BINAIRE"][1]
	if err == nil || s.in.ErrorText(err) != want {
		t.Errorf("BIN :\n  obtenu  %q\n  attendu %q", s.in.ErrorText(err), want)
	}
}
