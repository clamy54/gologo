package logo

import (
	"runtime"
	"testing"
)

func TestPaires(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE PAIRES [ 1 2 3 ]`, "[[1 2] [1 3] [2 3]]\n")
	s.want(`MONTRE PAIRES [ ] MONTRE PAIRES [ A ]`, "[]\n[]\n")
	s.want(`MONTRE PAIRES [ 1 1 ] MONTRE PAIRES [ A A A ]`, "[[1 1]]\n[[A A] [A A] [A A]]\n")
	s.want(`MONTRE PAIRES [ [ 1 2 ] B ]`, "[[[1 2] B]]\n")
	s.want(`MONTRE PAIRES { X Y Z }`, "[[X Y] [X Z] [Y Z]]\n")
	// n(n-1)/2
	s.want(`ECRIS COMPTE PAIRES INTERVALLE 1 10 ECRIS COMPTE PAIRES INTERVALLE 1 1414`, "45\n998991\n")
	s.want(`ECRIS COMPTE FILTRE PAIRES [ 1 5 3 7 ] [ ( SOMME :? ) = 8 ]`, "2\n")
	// les elements gardent leur type
	s.want(`ECRIS SOMME PREM PAIRES [ 2 3 ]`, "5\n")
	// erreurs
	s.want(`MONTRE PAIRES INTERVALLE 1 1415`, "ERR:TROP DE PAIRES")
	s.want(`MONTRE PAIRES "ABC`, "ERR:PAIRES N'AIME PAS ABC")
	s.want(`MONTRE PAIRES 5`, "ERR:PAIRES N'AIME PAS 5")
	s.in.SetLang("EN")
	s.want(`SHOW PAIRS [ 1 2 ]`, "[[1 2]]\n")
	err := s.in.RunString(`SHOW PAIRS RANGE 1 2000`)
	if err == nil || s.in.ErrorText(err) != "TOO MANY PAIRS" {
		t.Errorf("PAIRS trop grand : %v", err)
	}
}

func TestProduitCartesien(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE PRODUITCARTESIEN [ A B ] 2`, "[[A A] [A B] [B A] [B B]]\n")
	s.want(`MONTRE ( PRODUITCARTESIEN [ 1 2 ] [ X Y ] )`, "[[1 X] [1 Y] [2 X] [2 Y]]\n")
	s.want(`MONTRE PRODUITCARTESIEN [ 1 2 ] [ X Y ]`, "[[1 X] [1 Y] [2 X] [2 Y]]\n")
	s.want(`MONTRE ( PRODUITCARTESIEN [ 1 2 ] [ X ] [ P Q ] )`, "[[1 X P] [1 X Q] [2 X P] [2 X Q]]\n")
	s.want(`MONTRE ( PRODUITCARTESIEN [ A B ] )`, "[[A] [B]]\n")
	// n = 0 : un seul n-uplet, vide ; liste vide : aucun
	s.want(`MONTRE PRODUITCARTESIEN [ A B ] 0 MONTRE PRODUITCARTESIEN [ ] 0`, "[[]]\n[[]]\n")
	s.want(`MONTRE PRODUITCARTESIEN [ ] 3 MONTRE ( PRODUITCARTESIEN [ 1 ] [ ] )`, "[]\n[]\n")
	s.want(`MONTRE PRODUITCARTESIEN [ 7 ] 3 MONTRE PRODUITCARTESIEN [ [ 1 2 ] ] 2`, "[[7 7 7]]\n[[[1 2] [1 2]]]\n")
	s.want(`MONTRE PRODUITCARTESIEN { 0 1 } 2`, "[[0 0] [0 1] [1 0] [1 1]]\n")
	s.want(`ECRIS COMPTE PRODUITCARTESIEN [ 0 1 2 3 ] 9 ECRIS COMPTE PRODUITCARTESIEN [ 0 1 ] 17`, "262144\n131072\n")
	s.want(`ECRIS COMPTE PRODUITCARTESIEN [ A ] 4000000`, "1\n")
	s.want(`ECRIS COMPTE FILTRE PRODUITCARTESIEN INTERVALLE 1 6 2 [ ( SOMME :? ) = 7 ]`, "6\n")
	// erreurs
	s.want(`MONTRE PRODUITCARTESIEN [ 0 1 ] 21`, "ERR:PRODUIT CARTESIEN TROP GRAND")
	s.want(`MONTRE PRODUITCARTESIEN [ 0 1 ] 9223372036854775807`, "ERR:PRODUIT CARTESIEN TROP GRAND")
	s.want(`MONTRE PRODUITCARTESIEN [ A ] 4000001`, "ERR:PRODUIT CARTESIEN TROP GRAND")
	s.want(`MONTRE PRODUITCARTESIEN INTERVALLE 1 1000 INTERVALLE 1 1001`, "ERR:PRODUIT CARTESIEN TROP GRAND")
	s.want(`MONTRE PRODUITCARTESIEN [ A ] -1`, "ERR:PRODUITCARTESIEN N'AIME PAS -1 ; PRODUITCARTESIEN ATTEND : LISTE N  OU  ( PRODUITCARTESIEN LISTE1 LISTE2 ... )")
	s.want(`MONTRE PRODUITCARTESIEN [ A ] 1.5`, "ERR:PRODUITCARTESIEN N'AIME PAS 1.5 ; PRODUITCARTESIEN ATTEND : LISTE N  OU  ( PRODUITCARTESIEN LISTE1 LISTE2 ... )")
	s.want(`MONTRE PRODUITCARTESIEN "AB 2`, "ERR:PRODUITCARTESIEN N'AIME PAS AB ; PRODUITCARTESIEN ATTEND : LISTE N  OU  ( PRODUITCARTESIEN LISTE1 LISTE2 ... )")
	s.want(`MONTRE ( PRODUITCARTESIEN [ 1 ] [ 2 ] 3 )`, "ERR:PRODUITCARTESIEN N'AIME PAS 3 ; PRODUITCARTESIEN ATTEND : LISTE N  OU  ( PRODUITCARTESIEN LISTE1 LISTE2 ... )")
	s.in.SetLang("EN")
	s.want(`SHOW CARTESIAN [ 1 2 ] 1`, "[[1] [2]]\n")
	err := s.in.RunString(`SHOW CARTESIAN [ 0 1 ] 30`)
	if err == nil || s.in.ErrorText(err) != "CARTESIAN PRODUCT TOO BIG" {
		t.Errorf("CARTESIAN trop grand : %v", err)
	}
}

func TestCombinaisonsTraduction(t *testing.T) {
	s := newSession(t)
	cas := [][2]string{
		{`REPETE COMPTE PRODUITCARTESIEN [1 2] 2 [AV 10]`, `REPEAT COUNT CARTESIAN [1 2] 2 [FORWARD 10]`},
		{`POURCHAQUE (PRODUITCARTESIEN [1 2] [3 4]) [AV PREM :?]`, `FOREACH (CARTESIAN [1 2] [3 4]) [FORWARD FIRST :?]`},
		{`POURCHAQUE PAIRES :L [AV PREM :?]`, `FOREACH PAIRS :L [FORWARD FIRST :?]`},
	}
	for _, c := range cas {
		if got := s.in.TranslateProgram(c[0], true); got != c[1] {
			t.Errorf("%q\n  obtenu  %q\n  attendu %q", c[0], got, c[1])
		}
	}
}

// tailles controlees avant toute conversion ; un facteur vide l'emporte
func TestProduitCartesienControles(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE ( PRODUITCARTESIEN INTERVALLE 1 1001 INTERVALLE 1 1000 [ ] )`, "[]\n")
	s.want(`MONTRE ( PRODUITCARTESIEN [ ] INTERVALLE 1 1001 INTERVALLE 1 1000 )`, "[]\n")
	s.want(`MONTRE ( PRODUITCARTESIEN INTERVALLE 1 1001 [ ] INTERVALLE 1 1000 )`, "[]\n")
	s.want(`MONTRE ( PRODUITCARTESIEN [ ] "A )`, "ERR:PRODUITCARTESIEN N'AIME PAS A ; PRODUITCARTESIEN ATTEND : LISTE N  OU  ( PRODUITCARTESIEN LISTE1 LISTE2 ... )")
	// le meme tableau donne mille fois : refuse avant de le convertir mille fois
	src := `DONNE "T TABLEAU 1000 MONTRE ( PRODUITCARTESIEN`
	for range 1000 {
		src += ` :T`
	}
	src += ` )`
	var avant, apres runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&avant)
	s.want(src, "ERR:PRODUIT CARTESIEN TROP GRAND")
	runtime.ReadMemStats(&apres)
	if d := apres.TotalAlloc - avant.TotalAlloc; d > 20<<20 {
		t.Errorf("%d octets alloues avant le refus", d)
	}
}
