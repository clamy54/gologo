package logo

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

const routesTest = `DONNEPROP "ROUTES "A [ [ B 5 ] [ C 2 ] ] DONNEPROP "ROUTES "C [ [ B 1 ] [ D 7 ] ] DONNEPROP "ROUTES "B [ [ D 3 ] ]`

func TestNoteCouts(t *testing.T) {
	s := newSession(t)
	s.ok(routesTest)
	s.ok(`NOTECOUTS "COUTS "A [ PROP "ROUTES :? ]`)
	s.want(`ECRIS PROP "COUTS "D ECRIS PROP "COUTS "B ECRIS PROP "COUTS "C ECRIS PROP "COUTS "A ECRIS EXPLORES`, "6\n3\n2\n0\n4\n")
	s.want(`MONTRE LISTEPROP "COUTS`, "[A 0 C 2 B 3 D 6]\n")
	s.ok(`( NOTECOUTS "PROCHE "A [ PROP "ROUTES :? ] 3 )`)
	s.want(`MONTRE LISTEPROP "PROCHE ECRIS EXPLORES`, "[A 0 C 2 B 3]\n3\n")
	// non atteint
	s.ok(`DONNEPROP "ROUTES "E [ [ A 1 ] ]`)
	s.ok(`NOTECOUTS "DEPUISC "C [ PROP "ROUTES :? ]`)
	s.want(`MONTRE PROP "DEPUISC "A MONTRE PROP "DEPUISC "E MONTRE LISTEPROP "DEPUISC`, "[]\n[]\n[C 0 B 1 D 4]\n")
	// coutmax : 0, un cout atteint exactement, entre deux couts
	s.ok(`( NOTECOUTS "Z "A [ PROP "ROUTES :? ] 0 )`)
	s.ok(`( NOTECOUTS "EXACT "A [ PROP "ROUTES :? ] 6 )`)
	s.ok(`( NOTECOUTS "ENTRE "A [ PROP "ROUTES :? ] 4 )`)
	s.want(`MONTRE LISTEPROP "Z MONTRE LISTEPROP "EXACT MONTRE LISTEPROP "ENTRE`, "[A 0]\n[A 0 C 2 B 3 D 6]\n[A 0 C 2 B 3]\n")
	// le carnet garde ses autres proprietes, et n'est pas vide avant
	s.ok(`DONNEPROP "CARNET "X 42 DONNEPROP "CARNET "D 100`)
	s.ok(`NOTECOUTS "CARNET "A [ PROP "ROUTES :? ]`)
	s.want(`ECRIS PROP "CARNET "X ECRIS PROP "CARNET "D`, "42\n6\n")
	// anglais
	s.in.SetLang("EN")
	s.ok(`RECORDCOSTS "COSTS "A [ GPROP "ROUTES :? ]`)
	s.want(`PRINT GPROP "COSTS "D SHOW GPROP "COSTS "E`, "6\n[]\n")
	s.ok(`( RECORDCOSTS "CLOSE "A [ GPROP "ROUTES :? ] 3 )`)
	s.want(`SHOW PLIST "CLOSE`, "[A 0 C 2 B 3]\n")
}

func TestNoteCoutsCas(t *testing.T) {
	s := newSession(t)
	// couts nuls, boucles, chemins de meme cout
	s.ok(`DONNEPROP "G "A [ [ B 0 ] [ C 2 ] [ A 0 ] ] DONNEPROP "G "B [ [ A 0 ] [ C 2 ] [ D 1 ] ] DONNEPROP "G "C [ [ C 0 ] [ D 0 ] ] DONNEPROP "G "D [ [ A 5 ] ]`)
	s.ok(`NOTECOUTS "N "A [ PROP "G :? ]`)
	s.want(`MONTRE LISTEPROP "N`, "[A 0 B 0 D 1 C 2]\n")
	s.ok(`( NOTECOUTS "N0 "A [ PROP "G :? ] 0 )`)
	s.want(`MONTRE LISTEPROP "N0`, "[A 0 B 0]\n")
	// deux etats de meme cle de propriete : VRAI (booleen) et "VRAI (mot) ; le
	// moins cher reste, quel que soit l'ordre
	s.ok(`DONNEPROP "B "S ( LISTE ( LISTE "VRAI 5 ) ( LISTE VRAI 2 ) )`)
	s.ok(`NOTECOUTS "M "S [ PROP "B :? ]`)
	s.want(`MONTRE LISTEPROP "M ECRIS EXPLORES`, "[S 0 VRAI 2]\n3\n")
	s.ok(`DONNEPROP "B "S ( LISTE ( LISTE VRAI 4 ) ( LISTE "VRAI 1 ) )`)
	s.ok(`NOTECOUTS "M2 "S [ PROP "B :? ]`)
	s.want(`MONTRE LISTEPROP "M2`, "[S 0 VRAI 1]\n")
	// positions dans une grille : le cout d'une case est son numero de ligne
	s.ok(`NOTECOUTS "GR [ 1 1 ] [ APPLIQUE VOISINS :? [ 3 3 ] [ LISTE :? PREM :? ] ]`)
	s.want(`ECRIS PROP "GR [ 3 3 ] ECRIS PROP "GR [ 1 3 ] ECRIS PROP "GR [ 1 1 ] MONTRE PROP "GR [ 4 4 ]`, "7\n2\n0\n[]\n")
	// erreurs : comme CHEMINCOUT
	f := " ; NOTECOUTS ATTEND : " + formesAttendues["NOTECOUTS"][0]
	s.want(`NOTECOUTS "E "A [ [ [ B -1 ] ] ]`, "ERR:NOTECOUTS N'AIME PAS [B -1]"+f)
	s.want(`NOTECOUTS "E "A [ [ [ B 1.5 ] ] ]`, "ERR:NOTECOUTS N'AIME PAS [B 1.5]"+f)
	s.want(`NOTECOUTS "E "A [ [ [ B ] ] ]`, "ERR:NOTECOUTS N'AIME PAS [B]"+f)
	s.want(`( NOTECOUTS "E "A [ PROP "G :? ] -1 )`, "ERR:NOTECOUTS N'AIME PAS -1"+f)
	s.want(`NOTECOUTS [ E ] "A [ PROP "G :? ]`, "ERR:NOTECOUTS N'AIME PAS [E]"+f)
	if got := s.run(`ECRIS NOTECOUTS "E "A [ PROP "G :? ]`); !strings.HasPrefix(got, "ERR:") {
		t.Errorf("NOTECOUTS rend quelque chose : %q", got)
	}
	// interruption
	gab := mustTemplate(t, s, `[ PROP "G :? ]`)
	s.in.brk.Store(true)
	if _, _, _, err := s.in.dijkstra(WordValue("A"), gab, nil, nil, -1); err != ErrInterrompu {
		t.Fatalf("interruption : %v", err)
	}
	s.in.brk.Store(false)
}

func mustTemplate(t *testing.T, s *session, src string) []Datum {
	t.Helper()
	s.ok(`DONNE "GAB ` + src)
	d, err := templateArg(variable(t, s, "GAB"))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// sur des graphes au hasard : NOTECOUTS donne, pour chaque endroit, PREM
// CHEMINCOUT, et la liste vide quand CHEMINCOUT ne trouve rien
func TestNoteCoutsHasard(t *testing.T) {
	s := newSession(t)
	rng := rand.New(rand.NewSource(3))
	for g := 0; g < 60; g++ {
		n := 2 + rng.Intn(8)
		var src strings.Builder // un carnet neuf par graphe
		for a := 1; a <= n; a++ {
			fmt.Fprintf(&src, `DONNEPROP "H%d "N%d [`, g, a)
			for k := rng.Intn(4); k > 0; k-- {
				fmt.Fprintf(&src, ` [ N%d %d ]`, 1+rng.Intn(n), rng.Intn(6))
			}
			src.WriteString(" ] ")
		}
		s.ok(src.String())
		s.ok(fmt.Sprintf(`NOTECOUTS "C%d "N1 [ PROP "H%d :? ]`, g, g))
		for a := 1; a <= n; a++ {
			note := s.run(fmt.Sprintf(`MONTRE PROP "C%d "N%d`, g, a))
			chemin := s.run(fmt.Sprintf(`DONNE "R CHEMINCOUT "N1 [ PROP "H%d :? ] [ :? = "N%d ] SI VIDE? :R [ MONTRE [ ] ] [ MONTRE PREM :R ]`, g, a))
			if note != chemin {
				t.Fatalf("graphe %d, N%d : NOTECOUTS %q, CHEMINCOUT %q\n%s", g, a, note, chemin, src.String())
			}
		}
	}
}

func TestTraduitPlagesCouts(t *testing.T) {
	s := newSession(t)
	c := [2]string{`MONTRE REUNIONPLAGES [[1 3] [2 5]] (NOTECOUTS "C "A [PROP "ROUTES :?] 3) ECRIS TAILLEPLAGES OTEPLAGES [1 9] [3 4] MONTRE SUPERPOSEPLAGES INTERPLAGES [1 5] [2 8]`,
		`SHOW MERGEINTERVALS [[1 3] [2 5]] (RECORDCOSTS "C "A [GPROP "ROUTES :?] 3) PRINT INTERVALSSIZE SUBTRACTINTERVALS [1 9] [3 4] SHOW OVERLAYINTERVALS INTERSECTINTERVALS [1 5] [2 8]`}
	if got := s.in.TranslateProgram(c[0], true); got != c[1] {
		t.Errorf("obtenu  %q\nattendu %q", got, c[1])
	}
	if got := s.in.TranslateProgram(c[1], false); got != c[0] {
		t.Errorf("retour  %q\nattendu %q", got, c[0])
	}
}

// relecture : un trajet au-dela de coutmax n'est pas calcule (pas de debordement)
func TestNoteCoutsRelecture(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNEPROP "GX "A [ [ B 9223372036854775807 ] ] DONNEPROP "GX "B [ [ C 1 ] ]`)
	s.ok(`( NOTECOUTS "CX "A [ PROP "GX :? ] 9223372036854775807 )`)
	s.want(`MONTRE LISTEPROP "CX`, "[A 0 B 9223372036854775807]\n")
	s.want(`NOTECOUTS "CY "A [ PROP "GX :? ]`, "ERR:CALCUL TROP GROS")
	// beaucoup d'ameliorations du meme etat : une seule entree en file
	s.ok(`DONNEPROP "GM "A APPLIQUE ( INTERVALLE 20000 1 -1 ) [ LISTE "B :? ]`)
	s.ok(`NOTECOUTS "CM "A [ PROP "GM :? ]`)
	s.want(`ECRIS PROP "CM "B ECRIS EXPLORES`, "1\n2\n")
}
