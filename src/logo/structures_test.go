package logo

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// structures accelerees (proprietes indexees, listes qui grandissent sur place,
// SANSDOUBLONS par seaux) : on les confronte a une version naive sur des
// suites d'operations tirees au hasard

// l'ancien SANSDOUBLONS (chaque element compare a tous les suivants)
func remDupNaif(list []Datum) []Datum {
	out := []Datum{}
	for i, d := range list {
		ev, _ := datumToValue(d)
		dernier := true
		for _, e2 := range list[i+1:] {
			ev2, _ := datumToValue(e2)
			if valuesEqual(ev, ev2) {
				dernier = false
				break
			}
		}
		if dernier {
			out = append(out, d)
		}
	}
	return out
}

func TestSansDoublonsSeaux(t *testing.T) {
	s := newSession(t)
	atomes := []string{`7`, `"007`, `"7`, `7.0`, `"+7`, `0.1 + 0.2`, `0.3`, `"0.3`, `VRAI`, `FAUX`,
		`"vrai`, `"TRUE`, `"faux`, `"vraı`, `[VRAI]`, `[vraı]`, `[7]`, `[A B]`, `MOT "a MOT CAR 32 "b`, `MOT "A MOT CAR 32 "B`, `"A`, `"a`, `"ß`,
		`"ẞ`, `"K`, "\"K", `"FALſE`, `[]`, `"`, `123456789012345678901234567890`,
		`"0123456789012345678901234567890`, `1e20`, `100000000000000000000`, `-0`, `0`}
	rng := rand.New(rand.NewSource(1))
	for essai := 0; essai < 300; essai++ {
		var b strings.Builder
		b.WriteString("(LISTE")
		for k := rng.Intn(12); k >= 0; k-- {
			b.WriteString(" (" + atomes[rng.Intn(len(atomes))] + ")")
		}
		b.WriteString(")")
		s.in.SetLang([]string{"FR", "EN"}[essai%2])
		s.ok(`DONNE "TMP ` + b.String())
		v := s.in.vars["TMP"]
		got, err := s.in.remDup(v)
		if err != nil {
			t.Fatal(err)
		}
		if want := ListValue(remDupNaif(v.List)); got.String() != want.String() {
			t.Errorf("%s\n  obtenu  %s\n  attendu %s", b.String(), got, want)
		}
	}
	s.in.SetLang("FR")
	s.want(`MONTRE SANSDOUBLONS "AbBaC`, "BaC\n")
}

func TestProprietesIndexees(t *testing.T) {
	s := newSession(t)
	type entree struct{ nom, val string }
	modele := []entree{}
	rng := rand.New(rand.NewSource(2))
	noms := []string{"a", "A", "b", "c", "D", "e", "f", "g", "ß", "x"}
	for k := 0; k < 3000; k++ {
		nom := noms[rng.Intn(len(noms))]
		idx := -1
		for j, e := range modele {
			if upperKey(e.nom) == upperKey(nom) {
				idx = j
			}
		}
		if rng.Intn(3) == 0 {
			s.ok(`EFPROP "OBJ "` + nom)
			if idx >= 0 {
				modele = append(modele[:idx], modele[idx+1:]...)
			}
		} else {
			val := fmt.Sprint(k)
			s.ok(`DONNEPROP "obj "` + nom + ` ` + val)
			if idx >= 0 {
				modele[idx].val = val
			} else {
				modele = append(modele, entree{nom, val})
			}
		}
		var want strings.Builder
		want.WriteString("[")
		for j, e := range modele {
			if j > 0 {
				want.WriteString(" ")
			}
			want.WriteString(e.nom + " " + e.val)
		}
		want.WriteString("]\n")
		if got := s.run(`MONTRE LISTEPROP "OBJ`); got != want.String() {
			t.Fatalf("operation %d\n  obtenu  %q\n  attendu %q", k, got, want.String())
		}
	}
	s.want(`DONNEPROP "M "k 1 ECRIS PROP "m "K ECRIS PROP "M "Z`, "1\n\n")
}

// une liste rendue ne change plus, meme quand une autre grandit sur place a
// partir du meme tampon
func TestListesQuiGrandissent(t *testing.T) {
	s := newSession(t)
	s.want(`DONNE "A [1 2] DONNE "B MD 3 :A DONNE "C MD 4 :A MONTRE :A MONTRE :B MONTRE :C`,
		"[1 2]\n[1 2 3]\n[1 2 4]\n")
	s.want(`DONNE "L [] REPETE 3 [DONNE "L MD COMPTEUR :L] DONNE "M :L DONNE "L MD 9 :L DONNE "M MD 8 :M MONTRE :L MONTRE :M`,
		"[1 2 3 9]\n[1 2 3 8]\n")
	s.want(`DONNE "L [] REPETE 3 [DONNE "L MP COMPTEUR :L] DONNE "M :L DONNE "L MP 9 :L DONNE "M MP 8 :M MONTRE :L MONTRE :M`,
		"[9 3 2 1]\n[8 3 2 1]\n")
	s.want(`DONNE "Q [] ENFILE "Q 1 ENFILE "Q 2 DONNE "R :Q ECRIS DEFILE "Q ENFILE "Q 3 ENFILE "R 4 MONTRE :Q MONTRE :R`,
		"1\n[2 3]\n[1 2 4]\n")
	s.want(`DONNE "P [] EMPILE "P 1 EMPILE "P 2 DONNE "R :P ECRIS DEPILE "P EMPILE "P 3 EMPILE "R 4 MONTRE :P MONTRE :R`,
		"2\n[3 1]\n[4 2 1]\n")
	s.want(`DONNE "L [A] DONNE "M PH :L [B C] DONNE "N PH :L "D DONNE "M PH :M "E MONTRE :L MONTRE :M MONTRE :N`,
		"[A]\n[A B C E]\n[A D]\n")
	s.want(`MONTRE (PH) MONTRE (PH "A) MONTRE PH "A [B] MONTRE PH [] []`, "[]\n[A]\n[A B]\n[]\n")

	// suites tirees au hasard : chaque variable garde exactement son contenu attendu
	rng := rand.New(rand.NewSource(3))
	modele := map[string][]string{"X": {}, "Y": {}, "Z": {}}
	vars := []string{"X", "Y", "Z"}
	s.ok(`DONNE "X [] DONNE "Y [] DONNE "Z []`)
	for k := 0; k < 4000; k++ {
		v, w := vars[rng.Intn(3)], vars[rng.Intn(3)]
		e := fmt.Sprint(k)
		cur := modele[v]
		var src string
		var next []string
		switch rng.Intn(9) {
		case 0:
			src, next = `DONNE "`+v+` MD `+e+` :`+w, append(append([]string{}, modele[w]...), e)
		case 1:
			src, next = `DONNE "`+v+` MP `+e+` :`+w, append([]string{e}, modele[w]...)
		case 2:
			src, next = `ENFILE "`+v+` `+e, append(append([]string{}, cur...), e)
		case 3:
			src, next = `EMPILE "`+v+` `+e, append([]string{e}, cur...)
		case 4:
			if len(cur) == 0 {
				continue
			}
			src, next = `IGNORE DEFILE "`+v, cur[1:]
		case 5:
			if len(cur) == 0 {
				continue
			}
			src, next = `DONNE "`+v+` SD :`+v, cur[:len(cur)-1]
		case 6:
			src, next = `DONNE "`+v+` :`+w, modele[w]
		case 7:
			src, next = `DONNE "`+v+` PH :`+w+` [`+e+` `+e+`]`, append(append([]string{}, modele[w]...), e, e)
		case 8:
			if len(cur) == 0 {
				continue
			}
			src, next = `DONNE "`+v+` SP :`+v, cur[1:]
		}
		s.ok(strings.ReplaceAll(src, "IGNORE ", "DONNE \"POUBELLE "))
		modele[v] = append([]string{}, next...)
		for _, x := range vars {
			want := "[" + strings.Join(modele[x], " ") + "]\n"
			if got := s.run(`MONTRE :` + x); got != want {
				t.Fatalf("operation %d (%s) : %s\n  obtenu  %q\n  attendu %q", k, src, x, got, want)
			}
		}
	}
}
