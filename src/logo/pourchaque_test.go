package logo

import "testing"

// POURCHAQUE : la forme se lit a l'ecriture du 1er argument. "var en tete =
// forme XLogo ; sinon (variable, expression, nombre, liste...) forme courte avec
// :?, qui parcourt aussi les caracteres d'un mot
func TestPourchaqueFormes(t *testing.T) {
	s := newSession(t)
	// forme courte sur un mot
	s.want(`DONNE "M "ABC POURCHAQUE :M [ ECRIS :? ]`, "A\nB\nC\n")
	s.want(`POURCHAQUE "ABC [ ECRIS :? ]`, "A\nB\nC\n")
	s.want(`POURCHAQUE "ABC [ ECRIS :? ] ECRIS "FIN`, "A\nB\nC\nFIN\n")
	s.want(`(POURCHAQUE "ÉT [ ECRIS :? ])`, "É\nT\n")
	s.want(`POURCHAQUE 123 [ ECRIS :? ]`, "1\n2\n3\n")
	s.want(`POURCHAQUE "12 + 1 [ ECRIS :? ]`, "1\n3\n")
	s.want(`POURCHAQUE "A = "B [ ECRIS :? ]`, "F\nA\nU\nX\n")
	s.want(`POURCHAQUE ( MOT "A "B ) [ ECRIS :? ]`, "A\nB\n")
	s.want(`POURCHAQUE PREM [ XY Z ] [ ECRIS :? ]`, "X\nY\n")
	s.want(`POURCHAQUE " [ ECRIS :? ] ECRIS "VIDE`, "VIDE\n")
	s.ok(`POUR LETTRES :M POURCHAQUE :M [ ECRIS :? ] FIN`)
	s.want(`LETTRES "OUI`, "O\nU\nI\n")
	// forme XLogo inchangee
	s.want(`DONNE "M "XY POURCHAQUE "C :M [ ECRIS :C ]`, "X\nY\n")
	s.want(`POURCHAQUE "I [ 1 2 ] [ ECRIS :I ]`, "1\n2\n")
	s.want(`POURCHAQUE "C "ABC [ ECRIS :C ]`, "A\nB\nC\n")
	s.want(`POURCHAQUE "I {5 6} [ ECRIS :I ]`, "5\n6\n")
	s.want(`DONNE "L [ 7 8 ] POURCHAQUE "N :L [ ECRIS :N ]`, "7\n8\n")
	s.want(`POURCHAQUE "N LISTE 1 2 [ ECRIS :N ]`, "1\n2\n")
	s.want(`DONNE "N 12 POURCHAQUE "I -:N [ ECRIS :I ]`, "-\n1\n2\n")
	s.want(`POURCHAQUE "I -(12) [ ECRIS :I ]`, "-\n1\n2\n")
	s.want(`POURCHAQUE "I -12 [ ECRIS :I ]`, "-\n1\n2\n")
	s.want(`POURCHAQUE "12 - 1 [ ECRIS :? ]`, "1\n1\n")
	// forme courte sur une liste ou un tableau inchangee
	s.want(`POURCHAQUE [ 1 2 3 ] [ ECRIS :? ]`, "1\n2\n3\n")
	s.want(`POURCHAQUE {{1 2} {3 4}} [POURCHAQUE :? [TAPE :?]] ECRIS []`, "1234\n")
	s.want(`DONNE "L [ A B ] POURCHAQUE :L [ ECRIS :? ]`, "A\nB\n")
	// erreurs
	s.want(`POURCHAQUE :M`, "ERR:PAS ASSEZ DE DONNEES POUR POURCHAQUE ; POURCHAQUE ATTEND : "+formesAttendues["POURCHAQUE"][0])
	s.want(`DONNE "L [ 1 ] POURCHAQUE "I :L "X`, "ERR:POURCHAQUE N'AIME PAS X ; POURCHAQUE ATTEND : LISTE [ INSTRUCTIONS AVEC :? ]  OU  \"VAR LISTE [ INSTRUCTIONS AVEC :VAR ]")
	// "mot [liste] sans 2e liste : forme courte, la liste est le gabarit
	s.want(`POURCHAQUE "I [ 1 2 ] "X`, "ERR:QUE FAIRE DE 1")
	// en anglais
	s.in.SetLang("EN")
	s.want(`MAKE "W "HI FOREACH :W [ PRINT :? ] FOREACH "C :W [ PRINT :C ]`, "H\nI\nH\nI\n")
	s.want(`FOREACH "OK [ PRINT :? ]`, "O\nK\n")
}

// le cas d'origine : un texte lu dans un fichier, parcouru caractere par caractere
func TestPourchaqueFichier(t *testing.T) {
	s := newSession(t)
	s.fichier("INPUT.TXT", "HHBH")
	s.want(`DONNE "PROGRAMME LISFICHIER "INPUT.TXT "TEXTE DONNE "N 0
		POURCHAQUE :PROGRAMME [ SI :? = "H [ DONNE "N :N + 1 ] [ DONNE "N :N - 1 ] ] ECRIS :N`, "2\n")
	s.want(`POURCHAQUE LISFICHIER "INPUT.TXT "TEXTE [ TAPE :? ] ECRIS []`, "HHBH\n")
}

func TestPourchaqueTraduction(t *testing.T) {
	s := newSession(t)
	cas := [][2]string{
		{`POURCHAQUE :M [ECRIS :?]`, `FOREACH :M [PRINT :?]`},
		{`POURCHAQUE "AV [ECRIS :?] AVANCE 10`, `FOREACH "AV [PRINT :?] FORWARD 10`},
		{`POURCHAQUE "I [AV RE] [ECRIS :I]`, `FOREACH "I [AV RE] [PRINT :I]`},
		{`POURCHAQUE "C :M [ECRIS :C]`, `FOREACH "C :M [PRINT :C]`},
		{`POURCHAQUE (MOT "A "B) [ECRIS :?]`, `FOREACH (WORD "A "B) [PRINT :?]`},
		{`POURCHAQUE "12 + 1 [ECRIS :?]`, `FOREACH "12 + 1 [PRINT :?]`},
		{`POURCHAQUE "I -:N [ECRIS :I]`, `FOREACH "I -:N [PRINT :I]`},
		{`POURCHAQUE "N LISTE 1 2 [ECRIS :N]`, `FOREACH "N LIST 1 2 [PRINT :N]`},
	}
	for _, c := range cas {
		if got := s.in.TranslateProgram(c[0], true); got != c[1] {
			t.Errorf("%q\n  obtenu  %q\n  attendu %q", c[0], got, c[1])
		}
		if back := s.in.TranslateProgram(c[1], false); back != c[0] {
			t.Errorf("%q\n  retour  %q\n  attendu %q", c[1], back, c[0])
		}
	}
}

// DEFINIS met ses lignes bout a bout : la traduction suit l'instruction d'une
// ligne a la suivante, et le programme traduit fait la meme chose
func TestPourchaqueDefinis(t *testing.T) {
	cas := [][3]string{
		{`DEFINIS "P [[] [POURCHAQUE "I [AV RE]] [[ECRIS :I]]] P`,
			`DEFINE "P [[] [FOREACH "I [AV RE]] [[PRINT :I]]] P`, "AV\nRE\n"},
		{`DEFINIS "P [[] [POURCHAQUE "I] [] [[AV RE] [ECRIS :I]]] P`,
			`DEFINE "P [[] [FOREACH "I] [] [[AV RE] [PRINT :I]]] P`, "AV\nRE\n"},
		{`DEFINIS "P [[] [POURCHAQUE "AV [ECRIS :?]] [ECRIS "FIN]] P`,
			`DEFINE "P [[] [FOREACH "AV [PRINT :?]] [PRINT "FIN]] P`, "A\nV\nFIN\n"},
		{`DEFINIS "P [[] [POURCHAQUE "AV [ECRIS :?]]] P`,
			`DEFINE "P [[] [FOREACH "AV [PRINT :?]]] P`, "A\nV\n"},
	}
	for _, c := range cas {
		s := newSession(t)
		if got := s.in.TranslateProgram(c[0], true); got != c[1] {
			t.Errorf("%q\n  obtenu  %q\n  attendu %q", c[0], got, c[1])
		}
		s.want(c[0], c[2])
		s.in.SetLang("EN")
		s.want(c[1], c[2])
	}
}
