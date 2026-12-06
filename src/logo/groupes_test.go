package logo

import "testing"

func TestGroupes(t *testing.T) {
	s := newSession(t)
	s.ok(`REUNIS "AMIS "ANNE "BOB REUNIS "AMIS "BOB "CLARA REUNIS "AMIS "DAVID "EMMA`)
	s.want(`MONTRE GROUPES "AMIS ECRIS NBGROUPES "AMIS`, "[[ANNE BOB CLARA] [DAVID EMMA]]\n2\n")
	s.want(`ECRIS MEMEGROUPE? "AMIS "ANNE "CLARA ECRIS MEMEGROUPE? "AMIS "ANNE "EMMA ECRIS MEMEGROUPE? "AMIS "ZOE "ZOE`, "VRAI\nFAUX\nVRAI\n")
	s.want(`MONTRE GROUPE "AMIS "BOB MONTRE GROUPE "AMIS "ZOE ECRIS TAILLEGROUPE "AMIS "CLARA ECRIS TAILLEGROUPE "AMIS "ZOE`, "[ANNE BOB CLARA]\n[ZOE]\n3\n1\n")
	// deja relies : rien ne change
	s.ok(`REUNIS "AMIS "CLARA "ANNE`)
	s.want(`ECRIS NBGROUPES "AMIS`, "2\n")
	// fusion de deux groupes : ordre d'arrivee garde
	s.ok(`REUNIS "AMIS "EMMA "CLARA`)
	s.want(`MONTRE GROUPES "AMIS ECRIS NBGROUPES "AMIS ECRIS TAILLEGROUPE "AMIS "DAVID`, "[[ANNE BOB CLARA DAVID EMMA]]\n1\n5\n")
	// une valeur seule
	s.ok(`REUNIS "AMIS "ZOE "ZOE`)
	s.want(`ECRIS NBGROUPES "AMIS MONTRE GROUPE "AMIS "ZOE`, "2\n[ZOE]\n")
	// casse, nombres, positions ; nom insensible a la casse
	s.ok(`REUNIS "G "a "B REUNIS "g 7 [ 1 2 ] REUNIS "G 7.0 "A`)
	s.want(`MONTRE GROUPES "G ECRIS MEMEGROUPE? "G "b [ 1 2 ] ECRIS MEMEGROUPE? "G [ 1 2 ] [ 2 1 ]`, "[[a B 7 [1 2]]]\nVRAI\nFAUX\n")
	// groupes inconnus
	s.want(`MONTRE GROUPES "X ECRIS NBGROUPES "X MONTRE GROUPE "X 5 ECRIS MEMEGROUPE? "X 1 2`, "[]\n0\n[5]\nFAUX\n")
	// vider ; VE garde, RAZ vide
	s.ok(`VIDEGROUPES "G VIDEGROUPES "INCONNU`)
	s.want(`ECRIS NBGROUPES "G`, "0\n")
	s.want(`VE ECRIS NBGROUPES "AMIS`, "2\n")
	s.ok(`RAZ`)
	s.want(`ECRIS NBGROUPES "AMIS`, "0\n")
	// erreurs
	s.want(`REUNIS [ A ] 1 2`, "ERR:REUNIS N'AIME PAS [A]")
	s.want(`ECRIS NBGROUPES [ A ]`, "ERR:NBGROUPES N'AIME PAS [A]")
	s.in.SetLang("EN")
	s.ok(`JOIN "F 1 2 JOIN "F 3 4 JOIN "F 2 3`)
	s.want(`PRINT GROUPCOUNT "F PRINT SAMEGROUP? "F 1 4 PRINT SAMEGROUPP "F 1 5 SHOW GROUPOF "F 3 PRINT GROUPSIZE "F 1 SHOW GROUPS "F CLEARGROUPS "F PRINT GROUPCOUNT "F`,
		"1\nTRUE\nFALSE\n[1 2 3 4]\n4\n[[1 2 3 4]]\n0\n")
}

// le budget est commun avec les ensembles, et VIDEGROUPES le rend
func TestGroupesBudget(t *testing.T) {
	s := newSession(t)
	s.ok(`REUNIS "G 1 2 REUNIS "G 3 3 AJOUTEENSEMBLE "E 1`)
	if s.in.ensElements != 4 {
		t.Fatalf("elements %d", s.in.ensElements)
	}
	s.ok(`VIDEGROUPES "G`)
	if s.in.ensElements != 1 {
		t.Fatalf("elements apres VIDEGROUPES %d", s.in.ensElements)
	}
	s.in.ensElements = maxEnsemble
	s.want(`REUNIS "G 1 2`, "ERR:PLUS DE PLACE")
	s.want(`ECRIS NBGROUPES "G`, "0\n")
}

// une liste qui contient un tableau est gardee telle qu'a l'ajout
func TestGroupesTableau(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "T {1} DONNE "L PHRASE :T [ ] REUNIS "G :L "A FIXEITEM 1 :T 2`)
	s.want(`MONTRE GROUPES "G`, "[[[{1}] A]]\n")
	s.ok(`DONNE "R GROUPES "G FIXEITEM 1 PREM PREM PREM :R 3`)
	s.want(`MONTRE GROUPES "G`, "[[[{1}] A]]\n")
}

func TestTraduitGroupes(t *testing.T) {
	s := newSession(t)
	c := [2]string{`REUNIS "G 1 2 ECRIS MEMEGROUPE? "G 1 2 MONTRE GROUPE "G 1 ECRIS TAILLEGROUPE "G 1 MONTRE GROUPES "G ECRIS NBGROUPES "G VIDEGROUPES "G`,
		`JOIN "G 1 2 PRINT SAMEGROUP? "G 1 2 SHOW GROUPOF "G 1 PRINT GROUPSIZE "G 1 SHOW GROUPS "G PRINT GROUPCOUNT "G CLEARGROUPS "G`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}
