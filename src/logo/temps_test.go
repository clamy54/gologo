package logo

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestTexteDuree(t *testing.T) {
	s := newSession(t)
	cas := [][2]string{
		{"0", "[0 MS]"},
		{"42", "[42 MS]"},
		{"1000", "[1 S 0 MS]"},
		{"83456", "[1 MIN 23 S 456 MS]"},
		{"3723004", "[1 H 2 MIN 3 S 4 MS]"},
		{"3600000", "[1 H 0 MIN 0 S 0 MS]"},
		{"90000000", "[25 H 0 MIN 0 S 0 MS]"},
		{"1500.9", "[1 S 500 MS]"},
		{`"83456`, "[1 MIN 23 S 456 MS]"},
	}
	for _, c := range cas {
		s.want(`MONTRE TEXTEDUREE `+c[0], c[1]+"\n")
	}
	s.want(`ECRIS TEXTEDUREE 83456`, "1 MIN 23 S 456 MS\n")
	// les nombres de la liste sont des nombres
	s.want(`ECRIS ( PREM TEXTEDUREE 83456 ) + 1`, "2\n")
	s.want(`ECRIS TEXTEDUREE -1`, "ERR:TEXTEDUREE N'AIME PAS -1")
	s.want(`ECRIS TEXTEDUREE "ABC`, "ERR:TEXTEDUREE N'AIME PAS ABC")
	s.want(`ECRIS TEXTEDUREE [ 1 ]`, "ERR:TEXTEDUREE N'AIME PAS [1]")
	s.want(`ECRIS TEXTEDUREE 1E16`, "ERR:TEXTEDUREE N'AIME PAS 10000000000000000")
	s.in.SetLang("EN")
	s.want(`PRINT DURATIONTEXT 83456`, "1 MIN 23 S 456 MS\n")
}

func TestDureeHMS(t *testing.T) {
	s := newSession(t)
	cas := [][2]string{
		{"0", "00:00:00.000"},
		{"42", "00:00:00.042"},
		{"83456", "00:01:23.456"},
		{"3723004", "01:02:03.004"},
		{"28800000", "08:00:00.000"},
		{"86399999", "23:59:59.999"},
		{"108000000", "30:00:00.000"},
		{"360000000", "100:00:00.000"},
		{"1500.9", "00:00:01.500"},
		{"1E15", "277777777:46:40.000"},
	}
	for _, c := range cas {
		s.want(`ECRIS DUREEHMS `+c[0], c[1]+"\n")
	}
	// un seul mot
	s.want(`ECRIS MOT? DUREEHMS 83456 ECRIS COMPTE DUREEHMS 83456`, "VRAI\n12\n")
	s.want(`ECRIS DUREEHMS -1`, "ERR:DUREEHMS N'AIME PAS -1")
	s.want(`ECRIS DUREEHMS "ABC`, "ERR:DUREEHMS N'AIME PAS ABC")
	s.want(`ECRIS DUREEHMS 1E16`, "ERR:DUREEHMS N'AIME PAS 10000000000000000")
	s.in.SetLang("EN")
	s.want(`PRINT DURATIONHMS 83456`, "00:01:23.456\n")
}

func TestMillisecondes(t *testing.T) {
	s := newSession(t)
	s.want(`DONNE "A MILLISECONDES ATTENDS 3 DONNE "B MILLISECONDES ECRIS :B >= :A + 40 ECRIS :A >= 0`, "VRAI\nVRAI\n")
	s.want(`DONNE "M MILLISECONDES ECRIS :M = ENT :M`, "VRAI\n")
	// CHRONOMETRE : duree du bloc, la valeur du bloc est oubliee
	s.want(`DONNE "D CHRONOMETRE [ ATTENDS 6 ] ECRIS ( ET :D >= 90 :D < 5000 )`, "VRAI\n")
	s.want(`ECRIS ( CHRONOMETRE [ ] ) < 100 ECRIS ( CHRONOMETRE [ 3 + 4 ] ) < 100`, "VRAI\nVRAI\n")
	s.want(`DONNE "X 0 DONNE "D CHRONOMETRE [ REPETE 10 [ DONNE "X :X + 1 ] ] ECRIS :X`, "10\n")
	// erreurs : le bloc passe son erreur, pas de duree
	s.want(`ECRIS CHRONOMETRE [ ECRIS 1 / 0 ]`, "ERR:"+s.run(`ECRIS 1 / 0`)[4:])
	s.want(`ECRIS CHRONOMETRE "ABC`, "ERR:CHRONOMETRE N'AIME PAS ABC")
	s.want(`POUR ESSAI ECRIS CHRONOMETRE [ STOP ] ECRIS "APRES FIN ESSAI ECRIS "FINI`, "FINI\n")
	s.in.SetLang("EN")
	s.want(`MAKE "D STOPWATCH [ WAIT 3 ] PRINT :D >= 40 PRINT MILLISECONDS >= :D`, "TRUE\nTRUE\n")
}

func TestHeureDate(t *testing.T) {
	s := newSession(t)
	avant := time.Now()
	h := strings.Fields(strings.TrimSpace(s.run(`ECRIS HEURE`)))
	d := strings.Fields(strings.TrimSpace(s.run(`ECRIS DATE`)))
	if len(h) != 3 || len(d) != 3 {
		t.Fatalf("HEURE %v DATE %v", h, d)
	}
	n := func(x string) int {
		v, err := strconv.Atoi(x)
		if err != nil {
			t.Fatalf("%q n'est pas un entier", x)
		}
		return v
	}
	if hh, mm, ss := n(h[0]), n(h[1]), n(h[2]); hh < 0 || hh > 23 || mm < 0 || mm > 59 || ss < 0 || ss > 60 {
		t.Errorf("HEURE %v", h)
	}
	if jj, mo, aa := n(d[0]), n(d[1]), n(d[2]); jj < 1 || jj > 31 || mo < 1 || mo > 12 || aa < avant.Year() || aa > avant.Year()+1 {
		t.Errorf("DATE %v", d)
	}
	s.want(`ECRIS COMPTE HEURE ECRIS COMPTE DATE DONNE "H PREM HEURE ECRIS :H = ENT :H`, "3\n3\nVRAI\n")
	s.in.SetLang("EN")
	s.want(`PRINT COUNT TIME PRINT COUNT DATE`, "3\n3\n")
}

func TestTraduitChronometre(t *testing.T) {
	s := newSession(t)
	c := [2]string{`ECRIS TEXTEDUREE CHRONOMETRE [REPETE 3 [AVANCE 10]] ECRIS DUREEHMS 0 MONTRE HEURE MONTRE DATE ECRIS MILLISECONDES`,
		`PRINT DURATIONTEXT STOPWATCH [REPEAT 3 [FORWARD 10]] PRINT DURATIONHMS 0 SHOW TIME SHOW DATE PRINT MILLISECONDS`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}

// une proc utilisateur qui rend une valeur, en derniere instruction
func TestChronometreOperation(t *testing.T) {
	s := newSession(t)
	s.ok(`POUR CALCUL RENDS 7 FIN POUR P AV 1 FIN`)
	s.want(`ECRIS ( CHRONOMETRE [ CALCUL ] ) < 1000 ECRIS ( CHRONOMETRE [ P CALCUL ] ) < 1000`, "VRAI\nVRAI\n")
	s.want(`MONTRE EXECRESULTAT [ CALCUL ] MONTRE EXECRESULTAT [ CALCUL + 1 ] MONTRE EXECRESULTAT [ P CALCUL ] MONTRE EXECRESULTAT [ P ]`, "[7]\n[8]\n[7]\n[]\n")
	s.want(`MONTRE EXECRESULTAT [ ( AV 1 TD 2 ) 5 ] MONTRE EXECRESULTAT [ ] MONTRE EXECRESULTAT [ 3 + 4 ]`, "[5]\n[]\n[7]\n")
	// une valeur suivie d'autres instructions reste une erreur
	s.want(`MONTRE EXECRESULTAT [ CALCUL P ]`, "ERR:QUE FAIRE DE 7")
	s.want(`ECRIS CHRONOMETRE [ CALCUL P ]`, "ERR:QUE FAIRE DE 7")
	s.want(`MONTRE EXECRESULTAT [ 3 4 ]`, "ERR:QUE FAIRE DE 3")
	// recursion profonde dans le bloc
	s.ok(`POUR R :N SI :N = 0 [ STOP ] R :N - 1 FIN`)
	s.want(`ECRIS ( CHRONOMETRE [ R 100000 ] ) >= 0`, "VRAI\n")
}
