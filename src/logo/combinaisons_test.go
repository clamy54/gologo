package logo

import "testing"

func TestPaires(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE PAIRES [ 1 2 3 ]`, "[[1 2] [1 3] [2 3]]\n")
	s.want(`MONTRE PAIRES [ ] MONTRE PAIRES [ A ]`, "[]\n[]\n")
	s.want(`MONTRE PAIRES [ 1 1 ] MONTRE PAIRES [ A A A ]`, "[[1 1]]\n[[A A] [A A] [A A]]\n")
	s.want(`MONTRE PAIRES [ [ 1 2 ] B ]`, "[[[1 2] B]]\n")
	s.want(`MONTRE PAIRES { X Y Z }`, "[[X Y] [X Z] [Y Z]]\n")
	// n(n-1)/2
	s.want(`ECRIS COMPTE PAIRES INTERVALLE 1 10 ECRIS COMPTE PAIRES INTERVALLE 1 1414`, "45\n998991\n")
	s.want(`ECRIS COMPTE FILTRE PAIRES [ 1 5 3 7 ] [ ( SOMME :? ) = 8 ]`, "2\n")
	// les elements gardent leur type
	s.want(`ECRIS SOMME PREM PAIRES [ 2 3 ]`, "5\n")
	// erreurs
	s.want(`MONTRE PAIRES INTERVALLE 1 1415`, "ERR:TROP DE PAIRES")
	s.want(`MONTRE PAIRES "ABC`, "ERR:PAIRES N'AIME PAS ABC")
	s.want(`MONTRE PAIRES 5`, "ERR:PAIRES N'AIME PAS 5")
	s.in.SetLang("EN")
	s.want(`SHOW PAIRS [ 1 2 ]`, "[[1 2]]\n")
	err := s.in.RunString(`SHOW PAIRS RANGE 1 2000`)
	if err == nil || s.in.ErrorText(err) != "TOO MANY PAIRS" {
		t.Errorf("PAIRS trop grand : %v", err)
	}
}
