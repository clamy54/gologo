package logo

import "testing"

func TestVecteurs(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE VSOMME [ 1 2 ] [ 3 4 ] MONTRE VDIFF [ 5 7 ] [ 1 2 ] MONTRE VFOIS 3 [ 1 -2 ] MONTRE VFOIS [ 1 -2 ] 3`,
		"[4 6]\n[4 5]\n[3 -6]\n[3 -6]\n")
	// 3 dimensions, plusieurs vecteurs
	s.want(`MONTRE VSOMME [ 1 2 3 ] [ 10 20 30 ] MONTRE ( VSOMME [ 1 2 3 ] [ 10 20 30 ] [ 100 200 300 ] )`, "[11 22 33]\n[111 222 333]\n")
	s.want(`MONTRE VDIFF [ 1 2 3 ] [ 1 1 1 ] MONTRE VFOIS 2 [ 1 2 3 ] MONTRE ( VSOMME [ 1 2 ] )`, "[0 1 2]\n[2 4 6]\n[1 2]\n")
	// listes vides
	s.want(`MONTRE VSOMME [ ] [ ] MONTRE VDIFF [ ] [ ] MONTRE VFOIS 3 [ ]`, "[]\n[]\n[]\n")
	// decimaux et grands nombres, comme + - *
	s.want(`MONTRE VSOMME [ 0.5 1 ] [ 0.25 2 ] MONTRE VFOIS 2.5 [ 2 4 ] MONTRE VDIFF [ 1 ] [ 0.5 ]`, "[0.75 3]\n[5 10]\n[0.5]\n")
	s.want(`MONTRE VSOMME [ 9007199254740993 1 ] [ 1 1 ] MONTRE VFOIS 1000000000000 [ 1000000000000 ]`,
		"[9007199254740994 2]\n[1000000000000000000000000]\n")
	s.want(`DONNE "V VSOMME [ 1 2 ] [ 3 4 ] ECRIS ( PREM :V ) + DER :V`, "10\n")
	// changement de repere
	s.ok(`DONNE "T1 [ 1 1 ] DONNE "T2 [ 4 1 ] DONNE "T3 [ 1 5 ] DONNE "P 2 DONNE "Q 3`)
	s.want(`DONNE "X VSOMME :T1 VSOMME VFOIS :P VDIFF :T2 :T1 VFOIS :Q VDIFF :T3 :T1 MONTRE :X`, "[7 13]\n")
	// erreurs
	s.want(`MONTRE VSOMME [ 1 2 ] [ 1 2 3 ]`, "ERR:VSOMME : LES DEUX LISTES N'ONT PAS LA MEME TAILLE")
	s.want(`MONTRE ( VSOMME [ 1 ] [ 2 ] [ ] )`, "ERR:VSOMME : LES DEUX LISTES N'ONT PAS LA MEME TAILLE")
	s.want(`MONTRE VDIFF [ ] [ 1 ]`, "ERR:VDIFF : LES DEUX LISTES N'ONT PAS LA MEME TAILLE")
	s.want(`MONTRE VSOMME [ 1 A ] [ 3 4 ]`, "ERR:VSOMME N'AIME PAS A")
	s.want(`MONTRE VSOMME [ 1 [ 2 ] ] [ 3 4 ]`, "ERR:VSOMME N'AIME PAS [2]")
	s.want(`MONTRE VSOMME 1 [ 3 4 ]`, "ERR:VSOMME N'AIME PAS 1")
	s.want(`MONTRE ( VSOMME [ 1 A ] )`, "ERR:VSOMME N'AIME PAS A")
	s.want(`MONTRE VDIFF [ 1 2 ] [ 1 VRAI ]`, "ERR:VDIFF N'AIME PAS VRAI")
	s.want(`MONTRE VFOIS "A [ 1 2 ]`, "ERR:VFOIS N'AIME PAS A")
	s.want(`MONTRE VFOIS "A [ ]`, "ERR:VFOIS N'AIME PAS A")
	s.want(`MONTRE VFOIS [ 1 ] [ 2 ]`, "ERR:VFOIS N'AIME PAS [1]")
	s.want(`MONTRE VFOIS 2 3`, "ERR:VFOIS N'AIME PAS 3")
	s.want(`MONTRE VFOIS 2 {1 2}`, "ERR:VFOIS N'AIME PAS {1 2}")
	s.want(`MONTRE VFOIS 2 [ 1 X ]`, "ERR:VFOIS N'AIME PAS X")
	s.want(`MONTRE ( VSOMME )`, "ERR:PAS ASSEZ DE DONNEES POUR VSOMME")
	// + - * ne changent pas
	s.want(`MONTRE [ 1 2 ] + [ 3 4 ]`, "ERR:+ N'AIME PAS [1 2]")
	s.want(`MONTRE 2 * [ 3 4 ]`, "ERR:* N'AIME PAS [3 4]")
	// en anglais
	s.in.SetLang("EN")
	s.want(`SHOW VADD [ 1 2 ] [ 3 4 ] SHOW VSUB [ 5 7 ] [ 1 2 ] SHOW VMUL 3 [ 1 -2 ] SHOW ( VADD [ 1 ] [ 2 ] [ 3 ] )`, "[4 6]\n[4 5]\n[3 -6]\n[6]\n")
	for _, c := range [][2]string{
		{`SHOW VADD [ 1 ] [ 1 2 ]`, "VADD: THE TWO LISTS ARE NOT THE SAME SIZE"},
		{`SHOW VSUB [ 1 ] [ ]`, "VSUB: THE TWO LISTS ARE NOT THE SAME SIZE"},
		{`SHOW VMUL "A [ 1 ]`, "VMUL DOESN'T LIKE A"},
	} {
		err := s.in.RunString(c[0])
		if got := s.in.ErrorText(err); got != c[1] {
			t.Errorf("%s\n  obtenu  %q\n  attendu %q", c[0], got, c[1])
		}
	}
}

const maisonPortes = `DONNEPROP "PORTES "CHAMBRE [ COULOIR ] DONNEPROP "PORTES "COULOIR [ CHAMBRE CUISINE ] DONNEPROP "PORTES "CUISINE [ COULOIR SALON CELLIER ] DONNEPROP "PORTES "CELLIER [ CUISINE ] DONNEPROP "PORTES "SALON [ CUISINE JARDIN ] DONNEPROP "PORTES "JARDIN [ SALON ]`

func TestNoteDistances(t *testing.T) {
	s := newSession(t)
	s.ok(maisonPortes)
	s.ok(`NOTEDISTANCES "LOIN "CHAMBRE [ PROP "PORTES :? ]`)
	s.want(`ECRIS PROP "LOIN "CUISINE ECRIS PROP "LOIN "JARDIN ECRIS PROP "LOIN "CHAMBRE ECRIS EXPLORES`, "2\n4\n0\n6\n")
	s.want(`MONTRE LISTEPROP "LOIN`, "[CHAMBRE 0 COULOIR 1 CUISINE 2 SALON 3 CELLIER 3 JARDIN 4]\n")
	// meme resultat qu'ACCESSIBLES
	s.want(`MONTRE ACCESSIBLES "CHAMBRE [ PROP "PORTES :? ]`, "[[CHAMBRE 0] [COULOIR 1] [CUISINE 2] [SALON 3] [CELLIER 3] [JARDIN 4]]\n")
	// limite d'etapes
	s.ok(`( NOTEDISTANCES "PRES "CHAMBRE [ PROP "PORTES :? ] 1 )`)
	s.want(`MONTRE LISTEPROP "PRES MONTRE PROP "PRES "CUISINE ECRIS EXPLORES`, "[CHAMBRE 0 COULOIR 1]\n[]\n2\n")
	s.ok(`( NOTEDISTANCES "ZERO "CHAMBRE [ PROP "PORTES :? ] 0 )`)
	s.want(`MONTRE LISTEPROP "ZERO`, "[CHAMBRE 0]\n")
	// le carnet n'est pas vide avant ; une distance deja notee est remplacee
	s.ok(`DONNEPROP "C "AUTRE 99 DONNEPROP "C "CUISINE 50`)
	s.ok(`NOTEDISTANCES "C "CELLIER [ PROP "PORTES :? ]`)
	s.want(`ECRIS PROP "C "AUTRE ECRIS PROP "C "CUISINE ECRIS PROP "C "JARDIN`, "99\n1\n3\n")
	// positions de grille et nombres
	s.ok(`NOTEDISTANCES "D [ 1 1 ] [ VOISINS :? [ 3 3 ] ]`)
	s.want(`ECRIS PROP "D [ 2 3 ] ECRIS PROP "D [ 3 3 ] ECRIS PROP "D [ 1 1 ] MONTRE PROP "D [ 4 4 ]`, "3\n4\n0\n[]\n")
	s.ok(`DONNE "P [ 2 3 ] DONNEPROP "D :P 7`)
	s.want(`ECRIS PROP "D [ 2 3 ]`, "7\n")
	s.ok(`NOTEDISTANCES "N 1 [ FILTRE ( LISTE :? + 1 :? * 2 ) [ :? < 9 ] ]`)
	s.want(`ECRIS PROP "N 4 ECRIS PROP "N 8 ECRIS PROP "N "4`, "2\n3\n2\n")
	// deux etats qui donnent la meme propriete : le plus proche reste
	s.ok(`NOTEDISTANCES "M "a [ FILTRE [ A ] [ :? = "a ] ]`)
	s.want(`MONTRE LISTEPROP "M`, "[a 0]\n")
	// un etat seul, sans successeur
	s.ok(`NOTEDISTANCES "S [ ] [ [ ] ]`)
	s.want(`MONTRE PROP "S [ ]`, "0\n")
	// erreurs
	s.want(`( NOTEDISTANCES "E "CHAMBRE [ PROP "PORTES :? ] -1 )`,
		"ERR:NOTEDISTANCES N'AIME PAS -1 ; NOTEDISTANCES ATTEND : "+formesAttendues["NOTEDISTANCES"][0])
	s.want(`( NOTEDISTANCES "E "CHAMBRE [ PROP "PORTES :? ] 1.5 )`,
		"ERR:NOTEDISTANCES N'AIME PAS 1.5 ; NOTEDISTANCES ATTEND : "+formesAttendues["NOTEDISTANCES"][0])
	s.want(`NOTEDISTANCES [ A ] "CHAMBRE [ PROP "PORTES :? ]`,
		"ERR:NOTEDISTANCES N'AIME PAS [A] ; NOTEDISTANCES ATTEND : "+formesAttendues["NOTEDISTANCES"][0])
	s.want(`NOTEDISTANCES "E "CHAMBRE`, "ERR:PAS ASSEZ DE DONNEES POUR NOTEDISTANCES ; NOTEDISTANCES ATTEND : "+formesAttendues["NOTEDISTANCES"][0])
	if got := s.run(`ECRIS NOTEDISTANCES "E "CHAMBRE [ PROP "PORTES :? ]`); len(got) < 4 || got[:4] != "ERR:" {
		t.Errorf("une commande ne rend rien : %q", got)
	}
	// en anglais
	s.in.SetLang("EN")
	s.ok(`RECORDDISTANCES "FAR "CHAMBRE [ GPROP "PORTES :? ]`)
	s.want(`SHOW GPROP "FAR "KITCHEN PRINT GPROP "FAR "CUISINE`, "[]\n2\n")
	s.ok(`( RECORDDISTANCES "NEAR "CHAMBRE [ GPROP "PORTES :? ] 1 )`)
	s.want(`SHOW PLIST "NEAR`, "[CHAMBRE 0 COULOIR 1]\n")
}

func TestTraduitVecteursDistances(t *testing.T) {
	s := newSession(t)
	c := [2]string{`MONTRE VSOMME :A VFOIS 2 VDIFF :B :C NOTEDISTANCES "LOIN "CHAMBRE [PROP "PORTES :?] (NOTEDISTANCES "D [1 1] [VOISINS :? [3 3]] 2)`,
		`SHOW VADD :A VMUL 2 VSUB :B :C RECORDDISTANCES "LOIN "CHAMBRE [GPROP "PORTES :?] (RECORDDISTANCES "D [1 1] [NEIGHBORS :? [3 3]] 2)`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}

// un entier ecrit en mot, trop grand pour un decimal : accepte comme par *
func TestVecteursGrandMot(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "N "1 REPETE 310 [ DONNE "N MOT :N "0 ]`)
	s.want(`ECRIS ( PREM VFOIS :N [ 2 ] ) = :N * 2 ECRIS ( PREM VFOIS [ 2 ] :N ) = :N * 2`, "VRAI\nVRAI\n")
	s.want(`ECRIS ( PREM ( VSOMME ( LISTE :N ) ) ) = :N ECRIS COMPTE VFOIS :N [ ]`, "VRAI\n0\n")
}

// une demande d'arret est vue, meme sans operation (VSOMME a seul)
func TestVecteursInterruption(t *testing.T) {
	s := newSession(t)
	l := make([]Datum, 100000)
	for k := range l {
		l[k] = valueToDatum(NumberValue(float64(k)))
	}
	v := ListValue(l)
	s.in.brk.Store(true)
	defer s.in.brk.Store(false)
	if _, err := s.in.vecOp("VSOMME", "+", []Value{v}); err != ErrInterrompu {
		t.Errorf("VSOMME a : %v", err)
	}
	if _, err := s.in.vecOp("VSOMME", "+", []Value{v, v}); err != ErrInterrompu {
		t.Errorf("VSOMME a b : %v", err)
	}
	vide := ListValue(nil)
	if _, err := s.in.vecOp("VSOMME", "+", []Value{vide, vide, vide}); err != ErrInterrompu {
		t.Errorf("VSOMME [] [] [] : %v", err)
	}
}
