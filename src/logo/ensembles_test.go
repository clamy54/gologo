package logo

import (
	"io"
	"testing"

	"beroot.com/logo/turtle"
)

func TestEnsembles(t *testing.T) {
	s := newSession(t)
	s.want(`AJOUTEENSEMBLE "E 3 AJOUTEENSEMBLE "E 1 AJOUTEENSEMBLE "E 3 MONTRE ENSEMBLE "E ECRIS TAILLEENSEMBLE "E`, "[3 1]\n2\n")
	// listes, casse, nombres
	s.want(`AJOUTEENSEMBLE "V [ 2 3 ] ECRIS DANSENSEMBLE? "V [ 2 3 ] ECRIS DANSENSEMBLE? "V [ 3 2 ]`, "VRAI\nFAUX\n")
	s.want(`AJOUTEENSEMBLE "V "a ECRIS DANSENSEMBLE? "V "A AJOUTEENSEMBLE "V "A ECRIS TAILLEENSEMBLE "V`, "VRAI\n2\n")
	s.want(`AJOUTEENSEMBLE "V 7 ECRIS DANSENSEMBLE? "V 7.0 AJOUTEENSEMBLE "V 7.0 ECRIS TAILLEENSEMBLE "V`, "VRAI\n3\n")
	s.want(`AJOUTEENSEMBLE "V [ A [ B ] ] ECRIS DANSENSEMBLE? "V [ a [ b ] ] ECRIS DANSENSEMBLE? "V [ A B ]`, "VRAI\nFAUX\n")
	// la premiere forme ajoutee est gardee
	s.want(`MONTRE ENSEMBLE "V`, "[[2 3] a 7 [A [B]]]\n")
	// le nom de l'ensemble ignore la casse ; ensembles distincts
	s.want(`ECRIS DANSENSEMBLE? "v 7 ECRIS DANSENSEMBLE? "E 7`, "VRAI\nFAUX\n")
	// ensemble inconnu : vide
	s.want(`MONTRE ENSEMBLE "X ECRIS TAILLEENSEMBLE "X ECRIS DANSENSEMBLE? "X 1`, "[]\n0\nFAUX\n")
	s.want(`AJOUTEENSEMBLE "V [ ] ECRIS DANSENSEMBLE? "V [ ] ECRIS DANSENSEMBLE? "V "||`, "VRAI\nFAUX\n")
	// vider
	s.want(`VIDEENSEMBLE "V ECRIS TAILLEENSEMBLE "V MONTRE ENSEMBLE "V ECRIS DANSENSEMBLE? "V 7`, "0\n[]\nFAUX\n")
	s.ok(`VIDEENSEMBLE "INCONNU`)
	// la liste rendue est une copie
	s.want(`DONNE "L ENSEMBLE "E DONNE "L MP 9 :L MONTRE ENSEMBLE "E`, "[3 1]\n")
	// VE garde les ensembles, RAZ les vide
	s.want(`VE ECRIS TAILLEENSEMBLE "E`, "2\n")
	s.ok(`RAZ`)
	s.want(`ECRIS TAILLEENSEMBLE "E`, "0\n")
	// erreurs
	s.want(`AJOUTEENSEMBLE [ A ] 1`, "ERR:AJOUTEENSEMBLE N'AIME PAS [A]")
	s.want(`ECRIS DANSENSEMBLE? [ A ] 1`, "ERR:DANSENSEMBLE? N'AIME PAS [A]")
	s.in.SetLang("EN")
	s.want(`SETADD "S 1 SETADD "S 2 SETADD "S 1 SHOW SETMEMBERS "S PRINT SETCOUNT "S PRINT INSET? "S 2 PRINT INSETP "S 3 CLEARSET "S PRINT SETCOUNT "S`, "[1 2]\n2\nTRUE\nFALSE\n0\n")
}

// une liste contenant un tableau est gardee telle qu'a l'ajout
func TestEnsembleTableauDansListe(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "T {1} DONNE "L PHRASE :T [ ] AJOUTEENSEMBLE "E :L FIXEITEM 1 :T 2`)
	s.want(`MONTRE ENSEMBLE "E ECRIS DANSENSEMBLE? "E :L`, "[[{1}]]\nFAUX\n")
	s.want(`AJOUTEENSEMBLE "E :L ECRIS TAILLEENSEMBLE "E MONTRE ENSEMBLE "E`, "2\n[[{1}] [{2}]]\n")
	s.want(`AJOUTEENSEMBLE "E :L ECRIS TAILLEENSEMBLE "E`, "2\n")
	// ce qui est rendu ne modifie pas l'ensemble
	s.ok(`DONNE "R ENSEMBLE "E FIXEITEM 1 PREM PREM :R 3`)
	s.want(`MONTRE ENSEMBLE "E MONTRE :R`, "[[{1}] [{2}]]\n[[{3}] [{2}]]\n")
	s.want(`ECRIS DANSENSEMBLE? "E PHRASE {1} [ ]`, "VRAI\n")
	// un tableau seul compte pour lui-meme, modifiable
	s.ok(`DONNE "U {5} AJOUTEENSEMBLE "F :U FIXEITEM 1 :U 6`)
	s.want(`ECRIS DANSENSEMBLE? "F :U ECRIS DANSENSEMBLE? "F {6} MONTRE ENSEMBLE "F`, "VRAI\nFAUX\n[{6}]\n")
}

// budget commun a tous les ensembles
func TestEnsembleBudget(t *testing.T) {
	s := newSession(t)
	s.ok(`AJOUTEENSEMBLE "A 1 AJOUTEENSEMBLE "A 2 AJOUTEENSEMBLE "B 3 AJOUTEENSEMBLE "B 3`)
	if s.in.ensElements != 3 || s.in.ensOctets == 0 {
		t.Fatalf("compteurs : %d elements, %d octets", s.in.ensElements, s.in.ensOctets)
	}
	s.ok(`VIDEENSEMBLE "A`)
	if s.in.ensElements != 1 {
		t.Errorf("apres VIDEENSEMBLE : %d elements", s.in.ensElements)
	}
	s.in.ensElements = maxEnsemble
	s.want(`AJOUTEENSEMBLE "C 1`, "ERR:"+errPlusDePlace.Error())
	s.want(`AJOUTEENSEMBLE "B 3 ECRIS TAILLEENSEMBLE "B`, "1\n") // deja la : pas d'erreur
	s.in.ensElements = 1
	s.in.ensOctets = maxOctetsEnsembles
	s.want(`AJOUTEENSEMBLE "C 1`, "ERR:"+errPlusDePlace.Error())
	s.ok(`RAZ`)
	if s.in.ensElements != 0 || s.in.ensOctets != 0 {
		t.Errorf("apres RAZ : %d elements, %d octets", s.in.ensElements, s.in.ensOctets)
	}
	s.ok(`AJOUTEENSEMBLE "C 1`)
}

// 100 000 ajouts puis autant de recherches : appartenance en temps constant
func TestEnsemblesGros(t *testing.T) {
	s := newSession(t)
	s.want(`REPETEPOUR [ I 1 100000 ] [ AJOUTEENSEMBLE "G ( LISTE :I :I * 2 ) ] ECRIS TAILLEENSEMBLE "G`, "100000\n")
	s.want(`DONNE "N 0 REPETEPOUR [ I 1 100000 ] [ SI DANSENSEMBLE? "G ( LISTE :I :I * 2 ) [ DONNE "N :N + 1 ] ] ECRIS :N`, "100000\n")
	s.want(`ECRIS DANSENSEMBLE? "G [ 1 3 ]`, "FAUX\n")
}

func BenchmarkEnsemble(b *testing.B) {
	for b.Loop() {
		in := New(turtle.New(turtle.NewRecorder()), io.Discard)
		src := `REPETEPOUR [ I 1 100000 ] [ AJOUTEENSEMBLE "G :I ] ` +
			`REPETEPOUR [ I 1 100000 ] [ SI NON DANSENSEMBLE? "G :I [ LANCE "MANQUE ] ]`
		if err := in.RunString(src); err != nil {
			b.Fatal(err)
		}
	}
}
