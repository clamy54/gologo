package logo

import (
	"math/big"
	"strings"
	"testing"
	"time"
)

// tres grand entier : l'apercu garde les 40 derniers chiffres sans ecrire tout
// le nombre en decimal
func TestApercuGrandEntier(t *testing.T) {
	s := newSession(t)
	s.ok(`DONNE "N PUISSANCE 2 1000000 DONNE "N :N * :N`)
	fin := new(big.Int).Exp(big.NewInt(2), big.NewInt(2000000), dixPuissance40).String()
	fin = strings.Repeat("0", 40-len(fin)) + fin
	debut := time.Now()
	s.want(`ECRIS TEXTEDUREE :N`, "ERR:TEXTEDUREE N'AIME PAS ..."+fin)
	s.want(`ECRIS TEXTEDUREE 0 - :N`, "ERR:TEXTEDUREE N'AIME PAS -..."+fin)
	s.want(`ECRIS TEXTEDUREE ( LISTE 1 :N )`, "ERR:TEXTEDUREE N'AIME PAS [1 ..."+fin+"]")
	s.want(`ECRIS TEXTEDUREE ( TABLEAU 1 )`, "ERR:TEXTEDUREE N'AIME PAS {}")
	s.ok(`DONNE "T TABLEAU 2 FIXEITEM 2 :T :N`)
	s.want(`ECRIS TEXTEDUREE :T`, "ERR:TEXTEDUREE N'AIME PAS { ..."+fin+"}")
	if d := time.Since(debut); d > 2*time.Second {
		t.Errorf("apercus trop lents : %v", d)
	}
	// sous le seuil : ecriture complete, coupee a 120 octets
	s.want(`ECRIS TEXTEDUREE PUISSANCE 10 200`, "ERR:TEXTEDUREE N'AIME PAS 1"+strings.Repeat("0", 119)+"...")
	// fin courte : completee par des zeros
	if got := texteEntier(new(big.Int).Lsh(big.NewInt(1), maxBitsApercu+1)); !strings.HasPrefix(got, "...") || len(got) != 43 {
		t.Errorf("texteEntier : %q", got)
	}
}
