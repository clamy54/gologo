package logo

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"
)

func TestResousSystemeTexte(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE RESOUSSYSTEME [ [ X + Y = 10 ] [ X - Y = 2 ] ]`, "[[X 6] [Y 4]]\n")
	s.want(`MONTRE RESOUSSYSTEME [ [ 2A + 3B = 12 ] [ A = B + 1 ] ]`, "[[A 3] [B 2]]\n")
	// 3x3, dans l'ordre d'apparition
	s.want(`MONTRE RESOUSSYSTEME [ [ Z + Y + X = 6 ] [ X - Y = 0 ] [ X + Z = 4 ] ]`, "[[Z 2] [Y 2] [X 2]]\n")
	// fraction exacte, decimaux
	s.want(`MONTRE RESOUSSYSTEME [ [ 3X = 1 ] ] MONTRE RESOUSSYSTEME [ [ X + Y = 1 ] [ X - Y = 0 ] ]`, "[[X 1/3]]\n[[X 1/2] [Y 1/2]]\n")
	s.want(`MONTRE RESOUSSYSTEME [ [ 3CAHIER + 2STYLO = 11 ] [ CAHIER + STYLO = 4.5 ] ] MONTRE RESOUSSYSTEME [ [ 0.5X = 1 ] ] MONTRE RESOUSSYSTEME [ [ X + Y = 1 ] [ X - Y = 0.5 ] ]`,
		"[[CAHIER 2] [STYLO 2.5]]\n[[X 2]]\n[[X 0.75] [Y 0.25]]\n")
	// ecritures des termes : 2X, -Y, 0.5Z, 3*X, 1/2X, X ; des inconnues des deux cotes
	s.want(`MONTRE RESOUSSYSTEME [ [ 1/2X + 3*Y = 7 ] [ -Y + 2 = X - 2 ] ]`, "[[X 2] [Y 2]]\n")
	s.want(`MONTRE RESOUSSYSTEME [ [ 2(X + 1) = X + 5 ] ]`, "[[X 3]]\n")
	// noms de plusieurs lettres, casse confondue
	s.want(`MONTRE RESOUSSYSTEME [ [ prix + 2AGE = 10 ] [ PRIX = Age ] ]`, "[[PRIX 10/3] [AGE 10/3]]\n")
	s.want(`MONTRE RESOUSSYSTEME [ [ X1 + X2 = 5 ] [ X1 - X2 = 1 ] ]`, "[[X1 3] [X2 2]]\n")
	// une seule equation, sans crochets autour
	s.want(`MONTRE RESOUSSYSTEME [ 2X = 7 ] MONTRE RESOUSSYSTEME [ X + Y = 3 ]`, "[[X 7/2]]\n[]\n")
	// systeme incomplet, redites, vide
	s.want(`MONTRE RESOUSSYSTEME [ [ X + Y = 10 ] [ Z = 3 ] ]`, "[[Z 3]]\n")
	s.want(`MONTRE RESOUSSYSTEME [ [ X + Y = 10 ] [ X - Y = 2 ] [ 2X + 2Y = 20 ] [ X + Y = 10 ] [ X = 6 ] ]`, "[[X 6] [Y 4]]\n")
	s.want(`MONTRE RESOUSSYSTEME [ ] MONTRE RESOUSSYSTEME [ [ X - X = 0 ] ]`, "[]\n[]\n")
	// une inconnue liee aux autres qui se simplifie
	s.want(`MONTRE RESOUSSYSTEME [ [ A = B + C ] [ D = B + C + 1 ] [ E = D - A ] ]`, "[[E 1]]\n")
	// lecture avec TROUVE
	s.want(`ECRIS DER TROUVE RESOUSSYSTEME [ [ X + Y = 10 ] [ X - Y = 2 ] ] [ ( PREM :? ) = "Y ]`, "4\n")
}

func TestResousSystemeListe(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 2 ] [ Y 1 ] ] 7 ] [ [ [ X 1 ] [ Y -1 ] ] 2 ] ]`, "[[X 3] [Y 1]]\n")
	// un nom repete : coefficients additionnes ; casse confondue, premiere ecriture gardee
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ x 1 ] [ X 1 ] [ Y 1 ] ] 4 ] [ [ [ y 1 ] ] 2 ] ]`, "[[x 1] [Y 2]]\n")
	// coefficients fractions et decimaux
	s.ok(`DONNE "EQ ( LISTE ( LISTE ( LISTE ( LISTE "X FRACTION 1 3 ) ) 1 ) )`)
	s.want(`MONTRE RESOUSSYSTEME :EQ MONTRE RESOUSSYSTEME [ [ [ [ X 0.25 ] ] 1 ] ]`, "[[X 3]]\n[[X 4]]\n")
	// membres de droite vecteurs, avec l'exemple de reference
	s.ok(`DONNE "EQ [
  [ [ [ A 1 ] ] [ 10606 13707 ] ]
  [ [ [ B 1 ] [ A -1 ] ] [ 17 -161 ] ]
  [ [ [ C 1 ] [ D -1 ] ] [ -91 60 ] ]
  [ [ [ E 1 ] ] [ 10379 13888 ] ]
  [ [ [ G 1 ] [ H -1 ] ] [ 0 0 ] ]
  [ [ [ SHOVEL 2 ] [ F -1 ] [ C -1 ] ] [ 0 0 ] ]
  [ [ [ F 1 ] ] [ 9960 13817 ] ]
  [ [ [ D 2 ] [ E -1 ] [ B -1 ] ] [ 0 0 ] ]
]`)
	s.want(`MONTRE TROUVE RESOUSSYSTEME :EQ [ ( PREM :? ) = "SHOVEL ]`, "[SHOVEL [10185 13797]]\n")
	s.want(`MONTRE RESOUSSYSTEME :EQ`, "[[A [10606 13707]] [B [10623 13546]] [C [10410 13777]] [D [10501 13717]] [E [10379 13888]] [SHOVEL [10185 13797]] [F [9960 13817]]]\n")
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 2 ] ] [ 1 2 3 ] ] ]`, "[[X [1/2 1 3/2]]]\n")
	// avec VSOMME
	s.want(`MONTRE VSOMME DER TROUVE RESOUSSYSTEME :EQ [ ( PREM :? ) = "A ] [ 1 1 ]`, "[10607 13708]\n")
}

func TestResousSystemeErreurs(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE RESOUSSYSTEME [ [ X + Y = 1 ] [ X + Y = 2 ] ]`, "ERR:RESOUSSYSTEME : SYSTEME IMPOSSIBLE")
	s.want(`MONTRE RESOUSSYSTEME [ [ X = 1 ] [ Y = 2 ] [ X + Y = 4 ] ]`, "ERR:RESOUSSYSTEME : SYSTEME IMPOSSIBLE")
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 1 ] ] [ 1 2 ] ] [ [ [ X 2 ] ] [ 2 5 ] ] ]`, "ERR:RESOUSSYSTEME : SYSTEME IMPOSSIBLE")
	// PIEGE l'attrape
	s.want(`PIEGE "ERREUR [ MONTRE RESOUSSYSTEME [ [ X = 1 ] [ X = 2 ] ] ] ECRIS "SUITE`, "SUITE\n")
	// second degre
	s.want(`MONTRE RESOUSSYSTEME [ [ X^2 = 4 ] ]`, "ERR:RESOUSSYSTEME : PREMIER DEGRE SEULEMENT (POUR X^2, VOIR RESOUS)")
	s.want(`MONTRE RESOUSSYSTEME [ [ X * Y = 4 ] [ X = 1 ] ]`, "ERR:RESOUSSYSTEME : PREMIER DEGRE SEULEMENT (POUR X^2, VOIR RESOUS)")
	s.want(`MONTRE RESOUSSYSTEME [ [ 1 / X = 4 ] ]`, "ERR:CETTE EXPRESSION N'EST PAS UN POLYNOME (DIVISION PAR UNE EXPRESSION)")
	s.want(`MONTRE RESOUSSYSTEME [ [ X = 1 = 2 ] ]`, "ERR:RESOUSSYSTEME : UNE EQUATION A UN SEUL SIGNE =")
	// formes melangees, listes mal faites
	s.want(`MONTRE RESOUSSYSTEME [ [ X = 1 ] [ [ [ X 1 ] ] 1 ] ]`, "ERR:RESOUSSYSTEME : TOUTES LES EQUATIONS S'ECRIVENT DE LA MEME FACON")
	pf := " ; RESOUSSYSTEME ATTEND : " + formesAttendues["RESOUSSYSTEME"][0]
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 1 ] ] [ 1 2 ] ] [ [ [ Y 1 ] ] 3 ] ]`, "ERR:RESOUSSYSTEME N'AIME PAS 3"+pf)
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 1 ] ] [ 1 2 ] ] [ [ [ Y 1 ] ] [ 3 ] ] ]`, "ERR:RESOUSSYSTEME N'AIME PAS [3]"+pf)
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X A ] ] 1 ] ]`, "ERR:RESOUSSYSTEME N'AIME PAS [X A]"+pf)
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ [ X ] 1 ] ] 1 ] ]`, "ERR:RESOUSSYSTEME N'AIME PAS [[X] 1]"+pf)
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 1 ] ] A ] ]`, "ERR:RESOUSSYSTEME N'AIME PAS A"+pf)
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 1 ] ] ] ]`, "ERR:RESOUSSYSTEME N'AIME PAS [[[X 1]]]"+pf)
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 1 ] ] [ ] ] ]`, "ERR:RESOUSSYSTEME N'AIME PAS []"+pf)
	s.want(`MONTRE RESOUSSYSTEME "X`, "ERR:RESOUSSYSTEME N'AIME PAS X"+pf)
	s.in.SetLang("EN")
	for src, want := range map[string]string{
		`SHOW SOLVESYSTEM [ [ X = 1 ] [ X = 2 ] ]`: "SOLVESYSTEM: IMPOSSIBLE SYSTEM",
		`SHOW SOLVESYSTEM [ [ X^2 = 1 ] ]`:         "SOLVESYSTEM: FIRST DEGREE ONLY (FOR X^2, SEE SOLVE)",
		`SHOW SOLVESYSTEM [ [ X = 1 = 1 ] ]`:       "SOLVESYSTEM: AN EQUATION HAS A SINGLE = SIGN",
	} {
		if got := s.in.ErrorText(s.in.RunString(src)); got != want {
			t.Errorf("%s : %q", src, got)
		}
	}
	s.want(`SHOW SOLVESYSTEM [ [ X + Y = 10 ] [ X - Y = 2 ] ]`, "[[X 6] [Y 4]]\n")
}

// RESOUS ne change pas : une seule lettre par inconnue (xy = x * y)
func TestResousInchange(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS RESOUS [ 2X + 3 = 7 ] ECRIS RESOUS [ X^2 - 5X + 6 = 0 ]`, "X = 2\nX = 2 ou X = 3\n")
	s.want(`ECRIS RESOUS [ XY = 2 ]`, "ERR:JE NE RESOUS QU'UNE EQUATION A UNE SEULE INCONNUE")
}

// systeme du genre des chaines de positions : A = B + d, 2M = A + B, des
// inconnues qui restent libres, dans le desordre
func systemeChaines(n, milieux, libres int) (string, map[string]string) {
	r := rand.New(rand.NewSource(7))
	var eqs []string
	attendu := map[string]string{}
	vals := make([][2]int, n)
	vals[0] = [2]int{1000, -2000}
	eqs = append(eqs, "[ [ [ V0 1 ] ] [ 1000 -2000 ] ]")
	for k := 1; k < n; k++ {
		d := [2]int{r.Intn(200) - 100, r.Intn(200) - 100}
		vals[k] = [2]int{vals[k-1][0] + d[0], vals[k-1][1] + d[1]}
		eqs = append(eqs, fmt.Sprintf("[ [ [ V%d 1 ] [ V%d -1 ] ] [ %d %d ] ]", k, k-1, d[0], d[1]))
	}
	for k := 0; k < n; k++ {
		attendu[fmt.Sprintf("V%d", k)] = fmt.Sprintf("[%d %d]", vals[k][0], vals[k][1])
	}
	for j := 0; j < milieux; j++ {
		a, b := r.Intn(n), r.Intn(n)
		if (vals[a][0]+vals[b][0])%2 != 0 || (vals[a][1]+vals[b][1])%2 != 0 {
			b = a
		}
		eqs = append(eqs, fmt.Sprintf("[ [ [ M%d 2 ] [ V%d -1 ] [ V%d -1 ] ] [ 0 0 ] ]", j, a, b))
		attendu[fmt.Sprintf("M%d", j)] = fmt.Sprintf("[%d %d]", (vals[a][0]+vals[b][0])/2, (vals[a][1]+vals[b][1])/2)
	}
	for j := 0; j < libres; j++ {
		eqs = append(eqs, fmt.Sprintf("[ [ [ G%d 1 ] [ H%d -1 ] [ K%d 1 ] ] [ 0 0 ] ]", j, j, j))
	}
	r.Shuffle(len(eqs), func(x, y int) { eqs[x], eqs[y] = eqs[y], eqs[x] })
	return "[ " + strings.Join(eqs, " ") + " ]", attendu
}

func TestResousSystemePerformance(t *testing.T) {
	s := newSession(t)
	src, attendu := systemeChaines(700, 100, 37) // 837 equations, 911 inconnues
	s.ok(`DONNE "EQ ` + src)
	eq := variable(t, s, "EQ")
	debut := time.Now()
	res, err := s.in.resousSysteme(eq)
	duree := time.Since(debut)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d equations : %v", len(eq.List), duree)
	if duree > time.Second {
		t.Errorf("trop lent : %v", duree)
	}
	if len(res.List) != len(attendu) {
		t.Fatalf("%d inconnues trouvees, %d attendues", len(res.List), len(attendu))
	}
	for _, d := range res.List {
		nom, val := d.List[0].Text, d.List[1].String()
		if attendu[nom] != val {
			t.Fatalf("%s = %s, attendu %s", nom, val, attendu[nom])
		}
	}
}

func BenchmarkResousSysteme(b *testing.B) {
	s := newSession(&testing.T{})
	src, _ := systemeChaines(700, 100, 37)
	s.in.RunString(`DONNE "EQ ` + src)
	eq, _ := s.in.lookupVar("EQ")
	for b.Loop() {
		if _, err := s.in.resousSysteme(eq); err != nil {
			b.Fatal(err)
		}
	}
}

// Ctrl+C et budget
func TestResousSystemeArret(t *testing.T) {
	s := newSession(t)
	src, _ := systemeChaines(300, 0, 0)
	s.ok(`DONNE "EQ ` + src)
	eq := variable(t, s, "EQ")
	s.in.brk.Store(true)
	_, err := s.in.resousSysteme(eq)
	s.in.brk.Store(false)
	if !errors.Is(err, ErrInterrompu) {
		t.Fatalf("interruption : %v", err)
	}
	// systeme dense : le travail est borne
	r := rand.New(rand.NewSource(3))
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 400; i++ {
		b.WriteString(" [ [")
		somme := 0 // tout vaut 1 : le systeme a une solution
		for j := 0; j < 400; j++ {
			c := r.Intn(1000) + 1
			somme += c
			fmt.Fprintf(&b, " [ X%d %d ]", j, c)
		}
		fmt.Fprintf(&b, " ] %d ]", somme)
	}
	b.WriteString(" ]")
	s.ok(`DONNE "D ` + b.String())
	_, err = s.in.resousSysteme(variable(t, s, "D"))
	if err == nil || err.Error() != "CALCUL TROP GROS" {
		t.Fatalf("dense : %v", err)
	}
}

func TestResousSystemeRevue(t *testing.T) {
	s := newSession(t)
	// petits et longs decimaux : lus tels qu'ils s'ecrivent
	s.want(`MONTRE RESOUSSYSTEME [ [ X = 0.0000001 ] [ E = 2 ] ] MONTRE RESOUSSYSTEME [ [ X = 0.0000000000000001 ] ]`,
		"[[X 1e-07] [E 2]]\n[[X 1e-16]]\n")
	s.want(`MONTRE ( LAST FIRST RESOUSSYSTEME [ [ 2 * X = 0.000000246913578 ] ] ) = 0.000000123456789`, "VRAI\n")
	s.want(`MONTRE RESOUSSYSTEME [ [ [ [ X 1 ] ] 0.0000001 ] ]`, "[[X 1e-07]]\n")
	s.want(`MONTRE RESOUSSYSTEME ( LISTE PHRASE ( FRACTION 1 3 ) [ * X = 1 ] PHRASE ( FRACTION 1 3 ) [ Y = 0.5 ] )`, "[[X 3] [Y 1.5]]\n")
	// tout nombre lu ou calcule est borne
	s.want(`MONTRE RESOUSSYSTEME ( LISTE ( LISTE [ [ X 1 ] ] PUISSANCE 2 70000 ) )`, "ERR:CALCUL TROP GROS")
	s.want(`MONTRE RESOUSSYSTEME ( LISTE ( LISTE ( LISTE ( LISTE "X PUISSANCE 2 70000 ) ) 1 ) )`, "ERR:CALCUL TROP GROS")
}
