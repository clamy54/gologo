package logo

import "testing"

// petits et grands decimaux dans le calcul litteral : en chiffres simples, pas
// 1e-07 (lu 1 * E - 7)
func TestCalculPetitsDecimaux(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE RESOUS [ X = 0.0000001 ] MONTRE RESOUS [ 2 * X = 0.0000003 ] MONTRE RESOUS [ X = 1E20 ]`,
		"X = 1/10000000\nX = 3/20000000\nX = 100000000000000000000\n")
	s.want(`MONTRE RESOUS [ X^2 = 0.0000000004 ] MONTRE DEVELOPPE [ 0.0000001 * X ]`,
		"X = -1/50000 ou X = 1/50000\n1/10000000X\n")
	s.want(`MONTRE RESOUS PHRASE ( FRACTION 1 3 ) [ * X = 1 ] MONTRE RESOUS [ 0.5 * X = 3 ]`, "X = 3\nX = 6\n")
	s.want(`MONTRE RESOUS ( PHRASE [ X = 6 / ] FRACTION 1 3 )`, "X = 18\n") // 6 / (1/3)
}
