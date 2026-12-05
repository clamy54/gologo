package logo

import "testing"

// comparaisons infixes : <= >= <> en plus de = < >, casse ignoree comme =
func TestOperateursComparaison(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS 3 <= 3 ECRIS 2 <= 3 ECRIS 4 <= 3`, "VRAI\nVRAI\nFAUX\n")
	s.want(`ECRIS 4 >= 5 ECRIS 5 >= 5 ECRIS 6 >= 5`, "FAUX\nVRAI\nVRAI\n")
	s.want(`ECRIS "A <> "B ECRIS "a <> "A ECRIS 3 <> 4 ECRIS 7 <> 7.0`, "VRAI\nFAUX\nVRAI\nFAUX\n")
	s.want(`ECRIS [1 2] <> [1 2] ECRIS [1 2] <> [1 3]`, "FAUX\nVRAI\n")
	s.want(`ECRIS 3 < 3 ECRIS 3 > 3 ECRIS 3 = 3`, "FAUX\nFAUX\nVRAI\n")
	s.want(`ECRIS 1 + 2 <= 3 ECRIS 2 * 3 >= 7`, "VRAI\nFAUX\n")
	s.want(`DONNE "I 1 TANTQUE [:I <= 3] [TAPE :I DONNE "I :I + 1] ECRIS []`, "123\n")
}

// AIDE <= ouvre la fiche de l'operation equivalente
func TestAideOperateurs(t *testing.T) {
	for op, cle := range aideOperateurs {
		if _, _, ok := lookupHelp(cle); !ok {
			t.Errorf("%s : pas de fiche %s", op, cle)
		}
	}
	for _, op := range []string{"<=", ">=", "<>"} {
		if aideOperateurs[op] == "" {
			t.Errorf("pas d'aide pour %s", op)
		}
	}
}
