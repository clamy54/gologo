package logo

import (
	"strings"
	"testing"
)

// les acces aux caracteres sans []rune rendent la meme chose que []rune, mots
// courts ou longs (cache), ascii, accentues ou UTF-8 invalide
func TestCaracteresCommeRunes(t *testing.T) {
	long := strings.Repeat("ab", 50)
	mots := []string{
		"", "A", "ÉTÉ", "123", "-1.5", "\xff", "a\xffb", "é\xc3", "\xe2\x82", "\xef\xbf\xbd", "x\U0001F600y",
		long, long + "é", "é" + long, long + "\xff" + long, strings.Repeat("\xe2\x82", 40),
	}
	for _, w := range mots {
		for pass := 0; pass < 2; pass++ { // 2e passe : mot long deja en cache
			r := []rune(w)
			if n := nbCar(w); n != len(r) {
				t.Errorf("nbCar(%q) = %d, attendu %d", w, n, len(r))
			}
			for k := -1; k <= len(w)+1; k++ {
				got, ok := carA(w, k)
				want, wok := "", k >= 1 && k <= len(r)
				if wok {
					want = string(r[k-1])
				}
				if got != want || ok != wok {
					t.Errorf("carA(%q, %d) = %q %v, attendu %q %v", w, k, got, ok, want, wok)
				}
			}
			for _, first := range []bool{true, false} {
				got, ok := bordCar(w, first)
				want := ""
				if len(r) > 0 {
					want = string(r[len(r)-1])
					if first {
						want = string(r[0])
					}
				}
				if got != want || ok != (len(r) > 0) {
					t.Errorf("bordCar(%q, %v) = %q %v, attendu %q", w, first, got, ok, want)
				}
			}
		}
	}
}

func TestCaracteresPrimitives(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS ITEM 2 "ÉTÉ`, "T\n")
	s.want(`ECRIS ITEM 3 "ÉTÉ`, "É\n")
	s.want(`ECRIS ITEM 2 123`, "2\n")
	s.want(`ECRIS ITEM 1 "VRAI`, "V\n")
	s.want(`ECRIS ITEM 4 "ÉTÉ`, "ERR:PAS ASSEZ D'ELEMENTS POUR ITEM")
	s.want(`ECRIS ITEM 0 "ABC`, "ERR:PAS ASSEZ D'ELEMENTS POUR ITEM")
	s.want(`ECRIS ITEM 1 "`, "ERR:PAS ASSEZ D'ELEMENTS POUR ITEM")
	s.want(`ECRIS COMPTE "ÉTÉ ECRIS COMPTE 12345`, "3\n5\n")
	s.want(`ECRIS PREM "ÉTÉ ECRIS DER "ÉTÉS ECRIS SP "ÉTÉ ECRIS SD "ÉTÉ`, "É\nS\nTÉ\nÉT\n")
	s.want(`ECRIS SP "É ECRIS COMPTE SD "É`, "\n0\n")
	s.want(`ECRIS PREM "`, "ERR:PREM/DER N'AIME PAS LE MOT VIDE")
	s.want(`ECRIS SP "`, "ERR:SP/SD N'AIME PAS LE MOT VIDE")
	s.want(`ECRIS MEMBRE "é "ÉTÉS ECRIS MEMBRE "T "ÉTÉ ECRIS COMPTE MEMBRE "X "ÉTÉ`, "ÉTÉS\nTÉ\n0\n")
	s.want(`ECRIS MEMBRE? PIOCHE "ÉTÉ [É T]`, "VRAI\n")
	// long mot lu caractere par caractere : ascii puis accentue
	s.want(`DONNE "M " REPETE 200 [DONNE "M MOT :M "AB] DONNE "N 0
		REPETEPOUR [I 1 COMPTE :M] [SI (ITEM :I :M) = "B [DONNE "N :N + 1]] ECRIS :N ECRIS ITEM 400 :M`, "200\nB\n")
	s.want(`DONNE "M MOT :M "É ECRIS COMPTE :M ECRIS ITEM 401 :M ECRIS ITEM 399 :M ECRIS DER :M`, "401\nÉ\nA\nÉ\n")
	s.want(`ECRIS ITEM 402 :M`, "ERR:PAS ASSEZ D'ELEMENTS POUR ITEM")
}
