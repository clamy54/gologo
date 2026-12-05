package logo

import (
	"io"
	"testing"

	"beroot.com/logo/turtle"
)

func TestEnsembles(t *testing.T) {
	s := newSession(t)
	s.want(`AJOUTEENSEMBLE "E 3 AJOUTEENSEMBLE "E 1 AJOUTEENSEMBLE "E 3 MONTRE ENSEMBLE "E ECRIS TAILLEENSEMBLE "E`, "[3 1]\n2\n")
	// listes, casse, nombres : comme EGAL?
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
	s.want(`AJOUTEENSEMBLE [ A ] 1`, "ERR:AJOUTEENSEMBLE N'AIME PAS A")
	s.want(`ECRIS DANSENSEMBLE? [ A ] 1`, "ERR:DANSENSEMBLE? N'AIME PAS A")
	s.in.SetLang("EN")
	s.want(`SETADD "S 1 SETADD "S 2 SETADD "S 1 SHOW SETMEMBERS "S PRINT SETCOUNT "S PRINT INSET? "S 2 PRINT INSETP "S 3 CLEARSET "S PRINT SETCOUNT "S`, "[1 2]\n2\nTRUE\nFALSE\n0\n")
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
