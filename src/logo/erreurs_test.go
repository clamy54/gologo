package logo

import (
	"strings"
	"testing"
	"time"
)

// l'erreur d'un operateur porte son nom, pas celui de la primitive autour
func TestErreurOperateur(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS "B < "A`, "ERR:< N'AIME PAS B")
	s.want(`ECRIS "B + 1`, "ERR:+ N'AIME PAS B")
	s.want(`ECRIS 1 * [ 2 ]`, "ERR:* N'AIME PAS [2]")
	s.want(`SI "OUI > 2 [ ECRIS 1 ]`, "ERR:> N'AIME PAS OUI")
	s.want(`ECRIS SOMME 1 "B`, "ERR:SOMME N'AIME PAS B")
	s.in.SetLang("EN")
	if err := s.in.RunString(`PRINT "B + 1`); err == nil || s.in.ErrorText(err) != "+ DOESN'T LIKE B" {
		t.Errorf("+ en anglais : %v", err)
	}
}

// valeurs vides visibles, listes entre crochets
func TestErreurValeursVides(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS SOMME [ 1 [ ] ]`, "ERR:SOMME N'AIME PAS []")
	s.want(`ECRIS PIOCHE "`, `ERR:PIOCHE N'AIME PAS ""`)
	s.want(`DONNE " 1`, `ERR:DONNE N'AIME PAS ""`)
	s.want(`ECRIS SOMME [ 1 [ 2 3 ] ]`, "ERR:SOMME N'AIME PAS [2 3]")
	s.want(`ECRIS SOMME [ 1 { 2 } ]`, "ERR:SOMME N'AIME PAS {2}")
}

// une liste qui se partage elle-meme : l'apercu reste court et rapide
func TestErreurApercuBorne(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "L [ A ] REPETE 60 [ DONNE "L LISTE :L :L ]`)
	debut := time.Now()
	got := s.run(`ECRIS 1 + PREM :L`)
	if time.Since(debut) > 2*time.Second {
		t.Errorf("apercu trop lent : %v", time.Since(debut))
	}
	if !strings.HasPrefix(got, "ERR:+ N'AIME PAS [[[") || !strings.HasSuffix(got, "...") || len(got) > 200 {
		t.Errorf("apercu : %q", got)
	}
	// coupe sans casser un caractere
	s.ok(`DONNE "M "` + strings.Repeat("é", 100))
	got = s.run(`ECRIS 1 + :M`)
	if !strings.HasSuffix(got, "é...") {
		t.Errorf("coupe : %q", got)
	}
}

// primitives a plusieurs formes : les formes attendues suivent l'erreur
func TestErreurFormes(t *testing.T) {
	s := newSession(t)
	pc := " ; POURCHAQUE ATTEND : " + formesAttendues["POURCHAQUE"][0]
	s.want(`POURCHAQUE [ 1 2 ]`, "ERR:PAS ASSEZ DE DONNEES POUR POURCHAQUE"+pc)
	s.want(`POURCHAQUE`, "ERR:PAS ASSEZ DE DONNEES POUR POURCHAQUE"+pc)
	s.want(`POURCHAQUE [ 1 2 ] 3`, "ERR:POURCHAQUE N'AIME PAS 3"+pc)
	s.want(`MONTRE TRIE "ABC`, "ERR:TRIE N'AIME PAS ABC ; TRIE ATTEND : "+formesAttendues["TRIE"][0])
	s.want(`MONTRE ( TRANCHE [ 1 2 ] "A )`, "ERR:TRANCHE N'AIME PAS A ; TRANCHE ATTEND : "+formesAttendues["TRANCHE"][0])
	s.want(`MONTRE ACCESSIBLES 1 3`, "ERR:ACCESSIBLES N'AIME PAS 3 ; ACCESSIBLES ATTEND : "+formesAttendues["ACCESSIBLES"][0])
	// l'erreur d'un appel imbrique reste la sienne
	s.want(`POURCHAQUE [ 1 2 ] [ ECRIS SOMME 1 ]`, "ERR:PAS ASSEZ DE DONNEES POUR SOMME")
	s.want(`POURCHAQUE [ 1 ] [ ECRIS PREM [ ] ]`, "ERR:PREM/DER N'AIME PAS LA LISTE VIDE")
	// une seule fois, meme imbrique
	got := s.run(`POURCHAQUE [ 1 ] [ POURCHAQUE [ 2 ] ]`)
	if strings.Count(got, " ATTEND : ") != 1 {
		t.Errorf("formes repetees : %q", got)
	}
	// en anglais : formes anglaises, nom tel qu'ecrit
	s.in.SetLang("EN")
	err := s.in.RunString(`FOREACH [ 1 2 ]`)
	want := "NOT ENOUGH INPUTS TO FOREACH ; FOREACH EXPECTS: " + formesAttendues["POURCHAQUE"][1]
	if err == nil || s.in.ErrorText(err) != want {
		t.Errorf("FOREACH :\n  obtenu  %q\n  attendu %q", s.in.ErrorText(err), want)
	}
	err = s.in.RunString(`SHOW ( SLICE [ 1 2 ] "A )`)
	want = "SLICE DOESN'T LIKE A ; SLICE EXPECTS: " + formesAttendues["TRANCHE"][1]
	if err == nil || s.in.ErrorText(err) != want {
		t.Errorf("SLICE :\n  obtenu  %q\n  attendu %q", s.in.ErrorText(err), want)
	}
	// chaque forme anglaise a sa primitive : noms anglais corrects
	for fr, f := range formesAttendues {
		if _, _, ok := lookupHelp(fr); !ok {
			t.Errorf("%s : pas dans l'aide", fr)
		}
		if strings.ToUpper(f[0]) != f[0] || strings.ToUpper(f[1]) != f[1] {
			t.Errorf("%s : formes en majuscules attendues", fr)
		}
	}
}
