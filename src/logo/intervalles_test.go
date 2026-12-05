package logo

import "testing"

func TestIntervalle(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE INTERVALLE 1 5`, "[1 2 3 4 5]\n")
	s.want(`MONTRE ( INTERVALLE 0 10 5 ) MONTRE ( INTERVALLE 0 11 5 )`, "[0 5 10]\n[0 5 10]\n")
	s.want(`MONTRE ( INTERVALLE 5 1 -1 ) MONTRE ( INTERVALLE 5 1 -2 )`, "[5 4 3 2 1]\n[5 3 1]\n")
	s.want(`MONTRE INTERVALLE 5 1 MONTRE ( INTERVALLE 1 5 -1 )`, "[]\n[]\n")
	s.want(`MONTRE INTERVALLE 3 3 MONTRE INTERVALLE -2 1`, "[3]\n[-2 -1 0 1]\n")
	s.want(`ECRIS SOMME INTERVALLE 1 100 ECRIS COMPTE INTERVALLE 1 1000000`, "5050\n1000000\n")
	// entiers exacts au-dela de 2^53, sans debordement aux bornes de l'int64
	s.want(`MONTRE INTERVALLE 9007199254740993 9007199254740994`, "[9007199254740993 9007199254740994]\n")
	s.want(`MONTRE INTERVALLE 9223372036854775806 9223372036854775807`, "[9223372036854775806 9223372036854775807]\n")
	s.want(`MONTRE ( INTERVALLE -9223372036854775807 -9223372036854775808 -1 )`, "[-9223372036854775807 -9223372036854775808]\n")
	s.want(`MONTRE ( INTERVALLE 9223372036854775807 9223372036854775807 9223372036854775807 )`, "[9223372036854775807]\n")
	// erreurs
	s.want(`MONTRE ( INTERVALLE 1 5 0 )`, "ERR:INTERVALLE N'AIME PAS 0 ; INTERVALLE ATTEND : DEBUT FIN  OU  ( INTERVALLE DEBUT FIN PAS )")
	s.want(`MONTRE INTERVALLE 1 1000001`, "ERR:INTERVALLE TROP GRAND")
	s.want(`MONTRE INTERVALLE -9223372036854775808 9223372036854775807`, "ERR:INTERVALLE TROP GRAND")
	s.want(`MONTRE INTERVALLE 1.5 3`, "ERR:INTERVALLE N'AIME PAS 1.5 ; INTERVALLE ATTEND : DEBUT FIN  OU  ( INTERVALLE DEBUT FIN PAS )")
	s.want(`MONTRE INTERVALLE "A 3`, "ERR:INTERVALLE N'AIME PAS A ; INTERVALLE ATTEND : DEBUT FIN  OU  ( INTERVALLE DEBUT FIN PAS )")
	s.want(`MONTRE ( INTERVALLE 1 )`, "ERR:PAS ASSEZ DE DONNEES POUR INTERVALLE ; INTERVALLE ATTEND : DEBUT FIN  OU  ( INTERVALLE DEBUT FIN PAS )")
	s.want(`MONTRE ( INTERVALLE 1 2 3 4 )`, "ERR:TROP DE DONNEES POUR INTERVALLE ; INTERVALLE ATTEND : DEBUT FIN  OU  ( INTERVALLE DEBUT FIN PAS )")
	s.in.SetLang("EN")
	s.want(`SHOW RANGE 1 3`, "[1 2 3]\n")
}

func TestTrouve(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS TROUVE [ 3 8 12 ] [ :? > 5 ]`, "8\n")
	s.want(`MONTRE TROUVE [ 1 2 ] [ :? > 5 ]`, "[]\n")
	s.want(`MONTRE TROUVE [ ] [ :? > 5 ]`, "[]\n")
	s.want(`MONTRE TROUVE [ [ 1 2 ] [ 3 4 ] ] [ ( PREM :? ) = 3 ]`, "[3 4]\n")
	s.want(`ECRIS TROUVE { 4 9 16 } [ :? > 5 ]`, "9\n")
	s.want(`ECRIS TROUVE INTERVALLE 1 100 [ ( :? * :? ) > 50 ]`, "8\n")
	// on s'arrete au premier trouve : la condition n'est pas evaluee apres
	s.ok(`POUR VU? :X DONNE "N :N + 1 RENDS :X = 2 FIN`)
	s.want(`DONNE "N 0 ECRIS TROUVE [ 1 2 3 4 5 ] [ VU? :? ] ECRIS :N`, "2\n2\n")
	s.want(`DONNE "N 0 DONNE "R TROUVE [ 1 3 4 ] [ VU? :? ] MONTRE :R ECRIS :N`, "[]\n3\n")
	// erreurs
	s.want(`ECRIS TROUVE "ABC [ :? = "B ]`, "ERR:TROUVE N'AIME PAS ABC")
	s.want(`ECRIS TROUVE [ 1 ] "X`, "ERR:TROUVE N'AIME PAS X")
	s.want(`ECRIS TROUVE [ 1 2 ] [ :? + "A ]`, "ERR:+ N'AIME PAS A")
	s.in.SetLang("EN")
	s.want(`PRINT FIND RANGE 1 10 [ :? > 7 ]`, "8\n")
}

func TestTrouveTraduction(t *testing.T) {
	s := newSession(t)
	cas := [][2]string{
		{`ECRIS TROUVE :L [PREM :? = "AV]`, `PRINT FIND :L [FIRST :? = "AV]`},
		{`POURCHAQUE INTERVALLE 1 3 [AV :?]`, `FOREACH RANGE 1 3 [FORWARD :?]`},
		{`POURCHAQUE (INTERVALLE 1 9 2) [AV :?]`, `FOREACH (RANGE 1 9 2) [FORWARD :?]`},
	}
	for _, c := range cas {
		if got := s.in.TranslateProgram(c[0], true); got != c[1] {
			t.Errorf("%q\n  obtenu  %q\n  attendu %q", c[0], got, c[1])
		}
	}
}
