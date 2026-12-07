package logo

import (
	"math/big"
	"math/rand"
	"strings"
	"testing"
	"time"
)

func TestLisEntier(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	const alpha = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for _, base := range []int{2, 7, 10, 16, 36} {
		for _, n := range []int{1, 5, 1999, 2000, 2001, 4001, 9000, 30001} {
			var b strings.Builder
			if n%2 == 1 {
				b.WriteByte('-')
			}
			for k := 0; k < n; k++ {
				c := alpha[rng.Intn(base)]
				if c > '9' && rng.Intn(2) == 0 {
					c -= 0x20 // majuscule
				}
				b.WriteByte(c)
			}
			want, _ := new(big.Int).SetString(b.String(), base)
			got, ok := lisEntier(b.String(), base)
			if !ok || got.Cmp(want) != 0 {
				t.Fatalf("base %d, %d chiffres", base, n)
			}
		}
	}
	for _, w := range []string{"", "-", "+", "--5", "+-5", "5-", "1_000", "1 0", "1.5", "1e9", "١٢"} {
		if _, ok := lisEntier(w, 10); ok {
			t.Errorf("%q accepte", w)
		}
	}
	if _, ok := lisEntier(strings.Repeat("9", 2001)+"-", 10); ok {
		t.Error("signe au milieu accepte")
	}
	if b, ok := lisEntier("+42", 10); !ok || b.Int64() != 42 {
		t.Error("+42")
	}
	if _, ok := lisEntier(strings.Repeat("1", maxChiffres(10)+1), 10); ok {
		t.Error("trop de chiffres accepte")
	}
	debut := time.Now()
	if _, ok := lisEntier(strings.Repeat("7", maxChiffres(10)), 10); !ok {
		t.Error("le plus long entier refuse")
	}
	if d := time.Since(debut); d > 2*time.Second {
		t.Errorf("lecture lente : %v", d)
	}
}

func TestEntiersGeants(t *testing.T) {
	s := newSession(t)
	// un entier de PUISSANCE se relit tel qu'il s'ecrit (SAUVE, MOT, fichier)
	s.want(`DONNE "N PUISSANCE 3 2000000 DONNE "W MOT :N " ECRIS ( :W - 1 ) = ( :N - 1 ) ECRIS NOMBRE? :W`, "VRAI\nVRAI\n")
	s.want(`ECRIS ( DEPUISBASE ( HEXA PUISSANCE 3 100000 ) 16 ) = PUISSANCE 3 100000`, "VRAI\n")
	s.want(`ECRIS DEPUISBASE "-ff 16 ECRIS DEPUISBASE "--1 10`, "-255\nERR:DEPUISBASE N'AIME PAS --1")
	s.want(`ECRIS NOMBRE? "1/-2 ECRIS NOMBRE? "1/+2 ECRIS NOMBRE? "+1/2 ECRIS NOMBRE? "1/2`, "FAUX\nFAUX\nVRAI\nVRAI\n")
	// calcul litteral : un nombre plus long qu'un coefficient n'est pas lu
	s.want(`DONNE "G PUISSANCE 10 30000 MONTRE RESOUS ( LISTE "X "= :G )`, "ERR:CALCUL TROP GROS")
}
