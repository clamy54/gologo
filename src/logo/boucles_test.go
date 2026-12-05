package logo

import (
	"errors"
	"testing"
)

// SORS quitte la boucle la plus interieure, SUIVANT passe au tour suivant
func TestSorsSuivant(t *testing.T) {
	s := newSession(t)
	s.want(`REPETE 10 [ SI COMPTEUR = 4 [ SORS ] TAPE COMPTEUR ] ECRIS "FIN`, "123FIN\n")
	s.want(`REPETEPOUR [ I 1 5 ] [ SI :I = 3 [ SUIVANT ] TAPE :I ] ECRIS []`, "1245\n")
	s.want(`TANTQUE [ VRAI ] [ SORS ] ECRIS "OK`, "OK\n")
	s.want(`REPETE 4 [ SI COMPTEUR = 2 [ SUIVANT ] TAPE COMPTEUR ] ECRIS []`, "134\n")
	s.want(`REPETEPOUR [ I 10 1 -3 ] [ SI :I = 7 [ SUIVANT ] TAPE :I ] ECRIS []`, "1041\n")
	s.want(`REPETEPOUR [ I 1 100 ] [ SI :I > 3 [ SORS ] TAPE :I ] ECRIS []`, "123\n")
	// TANTQUE : la condition est reevaluee apres SUIVANT
	s.want(`DONNE "I 0 TANTQUE [ :I < 5 ] [ DONNE "I :I + 1 SI :I = 3 [ SUIVANT ] TAPE :I ] ECRIS []`, "1245\n")
	// POURCHAQUE, les deux formes, et sur un mot
	s.want(`POURCHAQUE [ 3 8 12 20 ] [ SI :? > 5 [ ECRIS :? SORS ] ]`, "8\n")
	s.want(`POURCHAQUE [ 4 -2 7 -1 ] [ SI :? < 0 [ SUIVANT ] TAPE :? ] ECRIS []`, "47\n")
	s.want(`POURCHAQUE "C "ABCDE [ SI :C = "D [ SORS ] TAPE :C ] ECRIS []`, "ABC\n")
	s.want(`POURCHAQUE "ABC [ SI :? = "B [ SUIVANT ] TAPE :? ] ECRIS []`, "AC\n")
	// boucles imbriquees : seule l'interieure est concernee
	s.want(`REPETE 3 [ REPETE 3 [ SI COMPTEUR = 2 [ SORS ] TAPE COMPTEUR ] TAPE "| ] ECRIS []`, "1|1|1|\n")
	s.want(`REPETE 2 [ POURCHAQUE [ A B C ] [ SI :? = "B [ SUIVANT ] TAPE :? ] TAPE COMPTEUR ] ECRIS []`, "AC1AC2\n")
	// SI, EXEC, PIEGE et DEMANDE ne sont pas des frontieres
	s.want(`REPETE 3 [ EXEC [ SORS ] TAPE "X ] ECRIS "F`, "F\n")
	s.want(`REPETE 3 [ PIEGE "ERREUR [ SORS ] TAPE "X ] ECRIS "F`, "F\n")
	s.want(`REPETE 3 [ SI VRAI [ SI VRAI [ SORS ] ] TAPE "X ] ECRIS "F`, "F\n")
	// STOP et RENDS quittent la procedure, boucle comprise
	s.ok(`POUR R REPETE 5 [ SI COMPTEUR = 3 [ STOP ] TAPE COMPTEUR ] TAPE "X FIN`)
	s.want(`R ECRIS []`, "12\n")
	s.ok(`POUR T REPETE 5 [ SI COMPTEUR = 3 [ RENDS COMPTEUR ] ] RENDS 0 FIN`)
	s.want(`ECRIS T`, "3\n")
	// une procedure appelee depuis une boucle a ses propres boucles
	s.ok(`POUR Q REPETE 5 [ SI COMPTEUR = 2 [ SORS ] TAPE "Q ] FIN`)
	s.want(`REPETE 2 [ Q TAPE "- ] ECRIS []`, "Q-Q-\n")
	s.in.SetLang("EN")
	s.want(`REPEAT 5 [ IF REPCOUNT = 3 [ BREAK ] IF REPCOUNT = 1 [ CONTINUE ] TYPE REPCOUNT ] PRINT []`, "2\n")
}

func TestSorsHorsBoucle(t *testing.T) {
	s := newSession(t)
	s.want(`SORS`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	s.want(`SUIVANT`, "ERR:SUIVANT NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	s.want(`SI VRAI [ SORS ]`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	// SORS ne traverse pas un appel de procedure
	s.ok(`POUR P SORS FIN`)
	s.want(`REPETE 2 [ P ]`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE DANS P")
	// ni un gabarit
	s.want(`REPETE 2 [ ECRIS APPLIQUE [ 1 2 ] [ SORS ] ]`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	s.want(`REPETE 2 [ ECRIS FILTRE [ 1 2 ] [ SUIVANT ] ]`, "ERR:SUIVANT NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	s.want(`REPETE 2 [ ECRIS REDUIS [ 1 2 ] [ SORS ] ]`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	s.want(`REPETE 2 [ ECRIS ( TRIE [ 2 1 ] [ SORS ] ) ]`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	// ni la condition d'un TANTQUE, ni un texte execute
	s.want(`REPETE 2 [ TANTQUE [ SORS ] [ ] ]`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	s.fichier("S.GLG", "SORS\n")
	if got := s.run(`REPETE 2 [ RAMENE "S ]`); got == "" {
		t.Error("SORS dans un texte ramene depuis une boucle : erreur attendue")
	}
	// PIEGE "ERREUR attrape l'erreur hors boucle
	s.want(`PIEGE "ERREUR [ SORS ] ECRIS "SUITE`, "SUITE\n")
	// apres une erreur dans une boucle, on n'est plus dans une boucle
	s.want(`REPETE 2 [ ECRIS 1 / 0 ]`, "ERR:DIVISION PAR ZERO")
	s.want(`SORS`, "ERR:SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE")
	if s.in.boucles != 0 {
		t.Errorf("compteur de boucles = %d apres les erreurs", s.in.boucles)
	}
	// message en anglais
	s.in.SetLang("EN")
	err := s.in.RunString(`BREAK`)
	if err == nil || s.in.ErrorText(err) != "BREAK CAN ONLY BE USED IN A LOOP" {
		t.Errorf("BREAK hors boucle : %v", err)
	}
	err = s.in.RunString(`CONTINUE`)
	if err == nil || s.in.ErrorText(err) != "CONTINUE CAN ONLY BE USED IN A LOOP" {
		t.Errorf("CONTINUE hors boucle : %v", err)
	}
}

// Ctrl+C dans une boucle qui fait SUIVANT a chaque tour
func TestSuivantInterruptible(t *testing.T) {
	s := newSession(t)
	s.in.brk.Store(true)
	s.in.runDepth = 1 // RunString ne remet pas l'interruption a zero
	err := s.in.RunString(`TANTQUE [ VRAI ] [ SUIVANT ]`)
	s.in.runDepth = 0
	if !errors.Is(err, ErrInterrompu) {
		t.Errorf("TANTQUE + SUIVANT : %v, interruption attendue", err)
	}
}
