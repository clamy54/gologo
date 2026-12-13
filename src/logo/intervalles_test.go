package logo

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"testing"
)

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

func TestPlagesExemples(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE REUNIONPLAGES [ [ 5 8 ] [ 1 3 ] [ 4 4 ] [ 10 12 ] [ 11 15 ] ]`, "[[1 8] [10 15]]\n")
	s.want(`MONTRE INTERPLAGES [ [ 1 10 ] [ 20 30 ] ] [ 5 25 ]`, "[[5 10] [20 25]]\n")
	s.want(`MONTRE OTEPLAGES [ 1 10 ] [ [ 3 4 ] [ 8 20 ] ]`, "[[1 2] [5 7]]\n")
	s.want(`ECRIS TAILLEPLAGES [ [ 1 5 ] [ 3 7 ] [ 10 10 ] ]`, "8\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 6 1 ] [ 2 5 1 ] ]`, "[[1 1 1] [2 5 2] [6 6 1]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 4 2 ] [ 5 9 2 ] ]`, "[[1 9 2]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 9 1 ] [ 3 4 -1 ] ]`, "[[1 2 1] [5 9 1]]\n")
	s.in.SetLang("EN")
	s.want(`SHOW MERGEINTERVALS [ [ 5 8 ] [ 1 3 ] [ 4 4 ] [ 10 12 ] [ 11 15 ] ]`, "[[1 8] [10 15]]\n")
	s.want(`SHOW INTERSECTINTERVALS [ [ 1 10 ] [ 20 30 ] ] [ 5 25 ]`, "[[5 10] [20 25]]\n")
	s.want(`SHOW SUBTRACTINTERVALS [ 1 10 ] [ [ 3 4 ] [ 8 20 ] ]`, "[[1 2] [5 7]]\n")
	s.want(`PRINT INTERVALSSIZE [ [ 1 5 ] [ 3 7 ] [ 10 10 ] ]`, "8\n")
	s.want(`SHOW OVERLAYINTERVALS [ [ 1 6 1 ] [ 2 5 1 ] ]`, "[[1 1 1] [2 5 2] [6 6 1]]\n")
	s.want(`SHOW OVERLAYINTERVALS [ [ 1 4 2 ] [ 5 9 2 ] ]`, "[[1 9 2]]\n")
	s.want(`SHOW OVERLAYINTERVALS [ [ 1 9 1 ] [ 3 4 -1 ] ]`, "[[1 2 1] [5 9 1]]\n")
}

func TestPlagesLimites(t *testing.T) {
	s := newSession(t)
	// vide, plage seule, plages vides
	s.want(`MONTRE REUNIONPLAGES [ ] MONTRE INTERPLAGES [ ] [ 1 5 ] MONTRE OTEPLAGES [ 1 5 ] [ ] ECRIS TAILLEPLAGES [ ] MONTRE SUPERPOSEPLAGES [ ]`,
		"[]\n[]\n[[1 5]]\n0\n[]\n")
	s.want(`MONTRE REUNIONPLAGES [ 3 7 ] MONTRE REUNIONPLAGES [ 5 1 ] MONTRE REUNIONPLAGES [ [ 5 1 ] [ 2 3 ] [ 9 8 ] ] ECRIS TAILLEPLAGES [ 7 3 ]`,
		"[[3 7]]\n[]\n[[2 3]]\n0\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ 1 5 3 ] MONTRE SUPERPOSEPLAGES [ [ 1 5 0 ] [ 5 1 2 ] ] MONTRE SUPERPOSEPLAGES [ [ 1 4 2 ] [ 1 4 -2 ] ]`,
		"[[1 5 3]]\n[]\n[]\n")
	// identiques, qui se touchent, qui ne se touchent pas
	s.want(`MONTRE REUNIONPLAGES [ [ 1 3 ] [ 1 3 ] ] MONTRE REUNIONPLAGES [ [ 4 6 ] [ 1 3 ] ] MONTRE REUNIONPLAGES [ [ 1 3 ] [ 5 6 ] ]`,
		"[[1 3]]\n[[1 6]]\n[[1 3] [5 6]]\n")
	s.want(`MONTRE INTERPLAGES [ 1 10 ] [ [ 1 3 ] [ 4 6 ] ] MONTRE OTEPLAGES [ 1 10 ] [ 1 10 ] MONTRE OTEPLAGES [ [ 1 3 ] [ 7 9 ] ] [ 4 6 ]`,
		"[[1 6]]\n[]\n[[1 3] [7 9]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 3 1 ] [ 4 6 1 ] [ 8 9 1 ] ]`, "[[1 6 1] [8 9 1]]\n")
	// bornes negatives
	s.want(`MONTRE REUNIONPLAGES [ [ -5 -3 ] [ -2 0 ] ] MONTRE OTEPLAGES [ -10 10 ] [ -3 3 ] ECRIS TAILLEPLAGES [ -5 5 ]`,
		"[[-5 0]]\n[[-10 -4] [4 10]]\n11\n")
	// autour de 2^53 et au-dela : exact
	s.want(`MONTRE REUNIONPLAGES [ [ 9007199254740990 9007199254740993 ] [ 9007199254740994 9007199254740999 ] ]`,
		"[[9007199254740990 9007199254740999]]\n")
	s.want(`MONTRE OTEPLAGES [ 9007199254740992 9007199254740994 ] [ 9007199254740993 9007199254740993 ]`,
		"[[9007199254740992 9007199254740992] [9007199254740994 9007199254740994]]\n")
	s.want(`ECRIS TAILLEPLAGES [ 1 100000000000000000000 ] ECRIS TAILLEPLAGES [ [ -100000000000000000000 -1 ] [ 0 100000000000000000000 ] ]`,
		"100000000000000000000\n200000000000000000001\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 9007199254740993 9007199254740995 9007199254740993 ] [ 9007199254740995 9007199254740996 1 ] ]`,
		"[[9007199254740993 9007199254740994 9007199254740993] [9007199254740995 9007199254740995 9007199254740994] [9007199254740996 9007199254740996 1]]\n")
	// valeurs : fractions, decimaux
	s.want(`MONTRE SUPERPOSEPLAGES ( LISTE ( LISTE 1 4 FRACTION 1 3 ) ( LISTE 3 6 FRACTION 2 3 ) )`, "[[1 2 1/3] [3 4 1] [5 6 2/3]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES ( LISTE ( LISTE 1 4 FRACTION 1 3 ) ( LISTE 1 4 FRACTION -1 3 ) [ 2 2 1 ] )`, "[[2 2 1]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 4 0.5 ] [ 3 6 0.25 ] ]`, "[[1 2 0.5] [3 4 0.75] [5 6 0.25]]\n")
	// tableaux : un tableau rend un tableau de meme origine
	s.want(`DONNE "T REUNIONPLAGES ( LISTEVERSTABLEAU [ [ 6 7 ] [ 1 4 ] ] 0 ) ECRIS TABLEAU? :T MONTRE ITEM 0 :T MONTRE ITEM 1 :T`,
		"VRAI\n[1 4]\n[6 7]\n")
	s.want(`ECRIS TABLEAU? INTERPLAGES LISTEVERSTABLEAU [ [ 1 5 ] ] [ 2 3 ] ECRIS TABLEAU? INTERPLAGES [ 2 3 ] LISTEVERSTABLEAU [ [ 1 5 ] ]`,
		"VRAI\nFAUX\n")
	s.want(`MONTRE ITEM 1 SUPERPOSEPLAGES LISTEVERSTABLEAU [ [ 1 2 5 ] ] ECRIS TAILLEPLAGES LISTEVERSTABLEAU [ [ 1 2 ] [ 2 4 ] ]`,
		"[1 2 5]\n4\n")
}

func TestPlagesErreurs(t *testing.T) {
	s := newSession(t)
	f := func(nom string) string { return " ; " + nom + " ATTEND : " + formesAttendues[nom][0] }
	s.want(`MONTRE REUNIONPLAGES [ [ 1.5 3 ] ]`, "ERR:REUNIONPLAGES N'AIME PAS [1.5 3]"+f("REUNIONPLAGES"))
	s.want(`MONTRE REUNIONPLAGES [ [ 1 3 ] 4 ]`, "ERR:REUNIONPLAGES N'AIME PAS 4"+f("REUNIONPLAGES"))
	s.want(`MONTRE REUNIONPLAGES [ [ 1 3 4 ] ]`, "ERR:REUNIONPLAGES N'AIME PAS [1 3 4]"+f("REUNIONPLAGES"))
	s.want(`MONTRE REUNIONPLAGES [ 1 ]`, "ERR:REUNIONPLAGES N'AIME PAS [1]"+f("REUNIONPLAGES"))
	s.want(`MONTRE REUNIONPLAGES "A`, "ERR:REUNIONPLAGES N'AIME PAS A"+f("REUNIONPLAGES"))
	s.want(`MONTRE INTERPLAGES [ 1 5 ] [ [ A 3 ] ]`, "ERR:INTERPLAGES N'AIME PAS [A 3]"+f("INTERPLAGES"))
	s.want(`MONTRE OTEPLAGES [ 1 "B ] [ 1 3 ]`, "ERR:OTEPLAGES N'AIME PAS [1 B]"+f("OTEPLAGES"))
	s.want(`ECRIS TAILLEPLAGES [ [ 1 2 ] [ ] ]`, "ERR:TAILLEPLAGES N'AIME PAS []"+f("TAILLEPLAGES"))
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 3 A ] ]`, "ERR:SUPERPOSEPLAGES N'AIME PAS [1 3 A]"+f("SUPERPOSEPLAGES"))
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 3 ] ]`, "ERR:SUPERPOSEPLAGES N'AIME PAS [1 3]"+f("SUPERPOSEPLAGES"))
	s.in.SetLang("EN")
	if got := s.in.ErrorText(s.in.RunString(`SHOW MERGEINTERVALS [ [ 1.5 3 ] ]`)); got != "MERGEINTERVALS DOESN'T LIKE [1.5 3] ; MERGEINTERVALS EXPECTS: "+formesAttendues["REUNIONPLAGES"][1] {
		t.Errorf("EN : %q", got)
	}
}

// les plages en texte Logo
func textePlages(ps [][2]int) string {
	if len(ps) == 1 && ps[0][0]%3 == 0 {
		return fmt.Sprintf("[ %d %d ]", ps[0][0], ps[0][1]) // plage seule
	}
	var b strings.Builder
	b.WriteString("[")
	for _, p := range ps {
		fmt.Fprintf(&b, " [ %d %d ]", p[0], p[1])
	}
	b.WriteString(" ]")
	return b.String()
}

func plagesAuHasard(rng *rand.Rand) [][2]int {
	ps := make([][2]int, rng.Intn(6))
	for k := range ps {
		a := rng.Intn(40) - 10
		ps[k] = [2]int{a, a + rng.Intn(8) - 1} // parfois vide
	}
	return ps
}

func couvertes(ps [][2]int) map[int]bool {
	m := map[int]bool{}
	for _, p := range ps {
		for x := p[0]; x <= p[1]; x++ {
			m[x] = true
		}
	}
	return m
}

// lit un resultat et verifie qu'il est propre : trie, sans chevauchement ni contact
func lisResultat(t *testing.T, s *session, src string) map[int]bool {
	t.Helper()
	s.ok(`DONNE "R ` + src)
	v := variable(t, s, "R")
	m := map[int]bool{}
	prec := -1 << 30
	for _, d := range v.List {
		if d.Kind != DList || len(d.List) != 2 {
			t.Fatalf("%s : %s", src, v)
		}
		a, b := int(d.List[0].Num), int(d.List[1].Num)
		if a > b || a <= prec+1 {
			t.Fatalf("%s : pas propre %s", src, v)
		}
		prec = b
		for x := a; x <= b; x++ {
			m[x] = true
		}
	}
	return m
}

func memes(a, b map[int]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for x := range a {
		if !b[x] {
			return false
		}
	}
	return true
}

func TestPlagesProprietes(t *testing.T) {
	s := newSession(t)
	rng := rand.New(rand.NewSource(11))
	for n := 0; n < 300; n++ {
		a, b := plagesAuHasard(rng), plagesAuHasard(rng)
		ta, tb := textePlages(a), textePlages(b)
		ca, cb := couvertes(a), couvertes(b)
		if got := lisResultat(t, s, "REUNIONPLAGES "+ta); !memes(got, ca) {
			t.Fatalf("REUNIONPLAGES %s", ta)
		}
		inter, ote := map[int]bool{}, map[int]bool{}
		for x := range ca {
			if cb[x] {
				inter[x] = true
			} else {
				ote[x] = true
			}
		}
		if got := lisResultat(t, s, "INTERPLAGES "+ta+" "+tb); !memes(got, inter) {
			t.Fatalf("INTERPLAGES %s %s", ta, tb)
		}
		if got := lisResultat(t, s, "OTEPLAGES "+ta+" "+tb); !memes(got, ote) {
			t.Fatalf("OTEPLAGES %s %s", ta, tb)
		}
		want := fmt.Sprintf("%d\n%d\n%d\n", len(ca), len(ca), len(inter)+len(ote))
		s.want("ECRIS TAILLEPLAGES "+ta+" ECRIS TAILLEPLAGES REUNIONPLAGES "+ta+
			" ECRIS ( TAILLEPLAGES INTERPLAGES "+ta+" "+tb+" ) + TAILLEPLAGES OTEPLAGES "+ta+" "+tb, want)
	}
}

func TestSuperposePlagesHasard(t *testing.T) {
	s := newSession(t)
	rng := rand.New(rand.NewSource(5))
	for n := 0; n < 300; n++ {
		type pv struct {
			a, b int
			v    *big.Rat
		}
		ps := make([]pv, rng.Intn(7))
		var src strings.Builder
		src.WriteString("( LISTE")
		for k := range ps {
			a := rng.Intn(30) - 5
			p := pv{a, a + rng.Intn(8) - 1, big.NewRat(int64(rng.Intn(7)-3), int64(rng.Intn(3)+1))}
			ps[k] = p
			fmt.Fprintf(&src, " ( LISTE %d %d ( FRACTION %s %s ) )", p.a, p.b, p.v.Num(), p.v.Denom())
		}
		src.WriteString(" )")
		s.ok(`DONNE "R SUPERPOSEPLAGES ` + src.String())
		v := variable(t, s, "R")
		res := map[int]*big.Rat{}
		prec, precFin := (*big.Rat)(nil), -1<<30
		for _, d := range v.List {
			a, b := int(d.List[0].Num), int(d.List[1].Num)
			val, err := datumToValue(d.List[2])
			if err != nil {
				t.Fatal(err)
			}
			r, ok := asRatOperand(val)
			if !ok || r.Sign() == 0 || a > b || a <= precFin || a == precFin+1 && prec.Cmp(r) == 0 {
				t.Fatalf("%s : pas propre %s", src.String(), v)
			}
			prec, precFin = r, b
			for x := a; x <= b; x++ {
				res[x] = r
			}
		}
		for x := -10; x < 40; x++ {
			naif := new(big.Rat)
			for _, p := range ps {
				if p.a <= x && x <= p.b {
					naif.Add(naif, p.v)
				}
			}
			got := res[x]
			if got == nil {
				got = new(big.Rat)
			}
			if got.Cmp(naif) != 0 {
				t.Fatalf("%s : case %d = %s, attendu %s", src.String(), x, got, naif)
			}
		}
	}
}

func TestPlagesArret(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "L APPLIQUE INTERVALLE 1 20000 [ ( LISTE :? * 3 :? * 3 + 1 1 ) ]`)
	s.ok(`DONNE "M APPLIQUE INTERVALLE 1 20000 [ LISTE :? * 3 :? * 3 + 1 ]`)
	s.in.brk.Store(true)
	if _, err := s.in.superposePlages(variable(t, s, "L")); err != ErrInterrompu {
		t.Fatalf("SUPERPOSEPLAGES : %v", err)
	}
	if _, err := s.in.lisPlages(variable(t, s, "M"), &budgetPlages{}); err != ErrInterrompu {
		t.Fatalf("REUNIONPLAGES : %v", err)
	}
	s.in.brk.Store(false)
	s.want(`ECRIS TAILLEPLAGES :M ECRIS COMPTE SUPERPOSEPLAGES :L`, "40000\n20000\n")
}

// relecture : sommes exactes, valeurs non finies, budget, interruption
func TestPlagesRelecture(t *testing.T) {
	s := newSession(t)
	// ajouter puis retirer une valeur redonne exactement la somme d'avant
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 1 100000000000000000000 ] [ 1 3 0.5 ] ]`, "[[1 1 1e+20] [2 3 0.5]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 1 100000000000000000000 ] [ 1 1 0.5 ] [ 3 3 2 ] ]`, "[[1 1 1e+20] [3 3 2]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 2 0.1 ] [ 1 3 0.2 ] [ 2 4 -0.3 ] ]`, "[[1 1 0.3] [3 3 -0.1] [4 4 -0.3]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES [ [ 1 2 0.1 ] [ 1 2 0.2 ] [ 1 2 -0.1 ] [ 1 2 -0.2 ] ]`, "[]\n")
	// une fraction en mot, minuscule mais pas nulle
	s.want(`DONNE "W MOT "1/ DECALE 1 2000 ECRIS VIDE? SUPERPOSEPLAGES ( LISTE 1 2 :W )`, "FAUX\n")
	// infini et NaN ne debordent pas de leur plage
	s.ok(`DONNE "INF 1E308 * 10 DONNE "NAN :INF - :INF`)
	s.want(`MONTRE SUPERPOSEPLAGES ( LISTE ( LISTE 1 1 :INF ) [ 3 3 2 ] )`, "[[1 1 +Inf] [3 3 2]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES ( LISTE ( LISTE 1 1 :NAN ) [ 3 3 2 ] )`, "[[1 1 NaN] [3 3 2]]\n")
	s.want(`MONTRE SUPERPOSEPLAGES ( LISTE ( LISTE 1 2 :NAN ) ( LISTE 3 4 :NAN ) ( LISTE 2 5 :INF ) ( LISTE 4 6 MOINS :INF ) )`,
		"[[1 5 NaN] [6 6 -Inf]]\n")
	// budget : avant les grosses copies, meme pour un resultat vide
	garde := maxOctetsCumuls
	maxOctetsCumuls = 10 * octetsParPlage
	s.want(`MONTRE REUNIONPLAGES APPLIQUE INTERVALLE 1 20 [ LISTE :? * 3 :? * 3 + 1 ]`, "ERR:PLUS DE PLACE")
	s.want(`MONTRE INTERPLAGES APPLIQUE INTERVALLE 1 6 [ LISTE :? :? ] APPLIQUE INTERVALLE 1 6 [ LISTE :? :? ]`, "ERR:PLUS DE PLACE")
	s.want(`MONTRE SUPERPOSEPLAGES APPLIQUE INTERVALLE 1 20 [ ( LISTE 1 2 RESTE :? 2 ) ]`, "ERR:PLUS DE PLACE")
	s.want(`MONTRE REUNIONPLAGES APPLIQUE INTERVALLE 1 3 [ LISTE :? :? ]`, "[[1 3]]\n")
	maxOctetsCumuls = garde
	// interruption dans l'intersection et la difference
	pa := make([]plage, 20000)
	for k := range pa {
		pa[k] = plage{big.NewInt(int64(3 * k)), big.NewInt(int64(3*k + 1))}
	}
	pb := []plage{{big.NewInt(0), big.NewInt(1 << 20)}}
	s.in.brk.Store(true)
	if _, err := s.in.interPlages(pa, pb); err != ErrInterrompu {
		t.Errorf("INTERPLAGES : %v", err)
	}
	if _, err := s.in.otePlages(pb, pa); err != ErrInterrompu {
		t.Errorf("OTEPLAGES : %v", err)
	}
	if _, err := s.in.lisPlages(ListValue(nil), &budgetPlages{}); err != ErrInterrompu {
		t.Errorf("liste vide : %v", err)
	}
	s.in.brk.Store(false)
}
