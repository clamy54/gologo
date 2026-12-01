package logo

import (
	"os"
	"path/filepath"
	"testing"
)

// noms de fichiers sans la casse : la console tape tout en majuscules, les
// fichiers venus d'ailleurs sont souvent en minuscules (volumes sensibles a la casse)
func TestFichiersSansCasse(t *testing.T) {
	s := newSession(t)
	dir := s.in.workDir
	write := func(name, data string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("donnees.txt", "1\n2\n3\n")
	write("prog.glg", "POUR F ECRIS 7 FIN\n")
	write(filepath.Join("data", "x.txt"), "A B\n")
	s.want(`ECRIS COMPTE LISFICHIER "DONNEES.TXT "LIGNES`, "3\n")
	s.want(`ECRIS LISFICHIER "DATA/X.TXT "TEXTE`, "A B\n")
	s.want(`OUVRELECTURE "DONNEES.TXT FIXELECTURE "DONNEES.TXT ECRIS LISLIGNE FERME "DONNEES.TXT`, "1\n")
	s.want(`RAMENE "PROG F`, "7\n")
	// sauver reecrit le fichier existant au lieu d'en ajouter un second
	s.ok(`SAUVE "PROG [F]`)
	s.ok(`OUVREECRITURE "DATA/Y.TXT FERME "DATA/Y.TXT`)
	names := func(d string) []string {
		ents, err := os.ReadDir(d)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, e := range ents {
			out = append(out, e.Name())
		}
		return out
	}
	glg := 0
	for _, n := range names(dir) {
		if n == "prog.glg" || n == "PROG.GLG" {
			glg++
		}
	}
	if glg != 1 {
		t.Errorf("SAUVE : %v", names(dir))
	}
	if got := names(filepath.Join(dir, "data")); len(got) != 2 {
		t.Errorf("DATA/Y.TXT hors du dossier data : %v", got)
	}

	// deux fichiers qui ne different que par la casse : on ne devine pas
	write("a.txt", "1\n")
	write("A.TXT", "2\n")
	if len(names(dir)) == 5 { // volume sensible a la casse
		s.want(`ECRIS LISFICHIER "A.txt "TEXTE`, "ERR:FICHIER INTROUVABLE")
		s.want(`ECRIS LISFICHIER "a.txt "TEXTE`, "1\n")
	}
}
