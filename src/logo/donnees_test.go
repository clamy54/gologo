package logo

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// lecture de donnees, cles, tables et chemins (LISFICHIER, TRIE avec cle,
// REGROUPE, MEMORISE, CHEMIN...)

func (s *session) fichier(nom, texte string) {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.in.workDirPath(), nom), []byte(texte), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

func TestLisFichier(t *testing.T) {
	s := newSession(t)
	s.fichier("in.txt", "x=3, y=-4\r\n12-34 a-1 --5\r\n\r\n\r\nab\r\ncde\r\n")
	s.want(`MONTRE LISFICHIER "in.txt "BLOCS`, "[[x=3, y=-4 12-34 a-1 --5] [ab cde]]\n")
	s.want(`MONTRE LISFICHIER "in.txt "NOMBRES`, "[[3 -4] [12 34 1 -5] [] [] [] []]\n")
	s.want(`MONTRE LISFICHIER "in.txt "INTEGERS`, "[3 -4 12 34 1 -5]\n")
	s.want(`ECRIS COMPTE LISFICHIER "in.txt "LIGNES`, "6\n")
	s.want(`DONNE "G LISFICHIER "in.txt "GRILLE ECRIS ITEMMD [6 3] :G ECRIS COUNT :G ECRIS COMPTE ITEM 1 :G`, "e\n6\n13\n")
	s.want(`ECRIS LISFICHIER "in.txt "AUTRE`, "ERR:LISFICHIER N'AIME PAS AUTRE")
	s.want(`ECRIS LISFICHIER "../in.txt "TEXTE`, "ERR:NOM DE FICHIER INVALIDE")
	s.fichier("vide.txt", "")
	s.want(`MONTRE LISFICHIER "vide.txt "GRILLE MONTRE LISFICHIER "vide.txt "BLOCS`, "{}\n[]\n")
	s.want(`MONTRE ENTIERS "|pos=<-1,22,123456789012345678901234567890>|`, "[-1 22 123456789012345678901234567890]\n")
	s.want(`MONTRE ENTIERS "x-3 MONTRE ENTIERS [a 5 b -6]`, "[3]\n[5 -6]\n")
	s.want(`ECRIS ENTIERS `+"\""+strings.Repeat("1", maxIntDigits+1), "ERR:NOMBRE TROP LONG")
}

func TestClesDeTri(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE (TRIE [[B 2] [A 2] [C 1]] [LISTE DER :? PREM :?])`, "[[C 1] [A 2] [B 2]]\n")
	s.want(`DONNE "T {5 3 9} (ORDONNE :T [0 - :?]) MONTRE :T`, "{9 5 3}\n")
	// TRIE d'un tableau : copie triee, origine gardee, original intact
	s.want(`DONNE "T {3 1 2} MONTRE TRIE :T MONTRE :T`, "{1 2 3}\n{3 1 2}\n")
	s.want(`DONNE "T {B A}@0 DONNE "C TRIE :T ECRIS ITEM 0 :C`, "A\n")
	s.want(`MONTRE (TRIE {POMME KIWI ANANAS} [COMPTE :?])`, "{KIWI POMME ANANAS}\n")
	s.want(`MONTRE TRIE {}`, "{}\n")
	s.ok(`POUR CLETRI :V FIXEITEM 2 :TT 9 RENDS :V FIN`)
	s.want(`DONNE "TT {3 1 2} MONTRE (TRIE :TT [CLETRI :?]) MONTRE :TT`, "{1 2 3}\n{3 9 2}\n")
	s.want(`ECRIS TRIE "MOT`, "ERR:TRIE N'AIME PAS MOT ; TRIE ATTEND : LISTE  OU  ( TRIE LISTE [ CLE AVEC :? ] )")
	s.want(`ECRIS MAXIMUM [3 9 2] ECRIS MIN [3 9 2] ECRIS (MAXIMUM [ab c defg] [COMPTE :?])`, "9\n2\ndefg\n")
	// sans cle, l'ordre de TRIE ; une cle vide est une erreur, pas l'identite
	s.want(`MONTRE TRIE [[2] [10]] MONTRE MAXIMUM [[2] [10]]`, "[[10] [2]]\n[2]\n")
	s.want(`MONTRE (TRIE [3 1 2] [])`, "ERR:OBJET MANQUANT")
	s.want(`ECRIS MAXIMUM []`, "ERR:MAXIMUM N'AIME PAS LA LISTE VIDE")
	// une cle qui reprend les memes sous-listes a chaque etage est refusee, pas depliee
	s.ok(`DONNE "L [0] REPETE 25 [DONNE "L (LISTE :L :L)]`)
	s.want(`MONTRE (TRIE (LISTE 1 2) [:L])`, "ERR:CLE TROP GROSSE")
	s.want(`MONTRE REGROUPE [1 2] [:L]`, "ERR:CLE TROP GROSSE")
	s.want(`ECRIS COMPTE SANSDOUBLONS (LISTE :L)`, "1\n")
}

func TestEntiersExacts(t *testing.T) {
	s := newSession(t)
	s.want(`ECRIS PGCD 12 18 ECRIS (PGCD 12 18 8) ECRIS (PPCM [4 6 10]) ECRIS PPCM 0 5 ECRIS PGCD -12 0`, "6\n2\n60\n0\n12\n")
	s.want(`ECRIS ETBIT 12 10 ECRIS OUBIT 12 10 ECRIS NONBIT 5 ECRIS (ETBIT -1 7 3)`, "8\n14\n-6\n3\n")
	s.want(`ECRIS DECALE 1 70 ECRIS DECALE -9 -1 ECRIS DECALE 5 -100`, "1180591620717411303424\n-5\n0\n")
	// au-dela du plafond de bits d'un decalage, mais obtenu par un produit
	s.want(`DONNE "X DECALE 1 4194303 DONNE "X :X * 4 ECRIS DECALE :X -4194305 ECRIS DECALE 0 - :X -4194306`, "1\n-1\n")
	s.want(`ECRIS PGCD 1.5 2`, "ERR:PGCD N'AIME PAS 1.5")
	s.want(`ECRIS DECALE 1 9999999999`, "ERR:CALCUL TROP GROS")
}

func TestTablesEtMemoire(t *testing.T) {
	s := newSession(t)
	s.want(`DONNEPROP "G [3 4] "# DONNEPROP "G [03 4.0] "X ECRIS PROP "G [3 4] MONTRE LISTEPROP "G EFPROP "G [3 4] MONTRE LISTEPROP "G`,
		"X\n[[3 4] X]\n[]\n")
	s.want(`ACTUALISE "C "ROUGE 0 [:? + 1] ACTUALISE "C "rouge 0 [:? + 1] ECRIS PROP "C "ROUGE`, "2\n")
	s.want(`ACTUALISE "C "ROUGE 0 [:? / 0]`, "ERR:DIVISION PAR ZERO")
	s.want(`ECRIS PROP "C "ROUGE`, "2\n")
	s.want(`MONTRE REGROUPE [POMME KIWI ANANAS FIGUE] [COMPTE :?]`, "[[5 [POMME FIGUE]] [4 [KIWI]] [6 [ANANAS]]]\n")
	s.want(`MONTRE FREQUENCES [A B a C A] MONTRE FREQUENCES "banane MONTRE FREQUENCES {1 1 2}`,
		"[[A 3] [B 1] [C 1]]\n[[b 1] [a 2] [n 2] [e 1]]\n[[1 2] [2 1]]\n")
	s.ok(`POUR FIB :N SI :N < 2 [RENDS :N] RENDS MEMORISE "FIB :N [(FIB :N - 1) + (FIB :N - 2)] FIN`)
	s.want(`ECRIS FIB 90`, "2880067194370816120\n")
	s.want(`REPETE 3 [DONNE "X MEMORISE "C 1 [COMPTEUR]] ECRIS :X VIDEMEMO "C ECRIS MEMORISE "C 1 [7]`, "1\n7\n")
	s.want(`ECRIS MEMORISE "E 1 [1 / 0]`, "ERR:DIVISION PAR ZERO")
	s.want(`ECRIS MEMORISE "E 1 [5] RAZ`, "5\n")
	if len(s.in.memos) != 0 {
		t.Error("RAZ garde les caches")
	}
}

func TestGrillesEtChemins(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE VOISINS [1 1] [3 3] MONTRE (VOISINS [2 2] [3 3] 8) MONTRE (VOISINS [2 2] [3 3] [[2 2] [-1 0]])`,
		"[[1 2] [2 1]]\n[[1 2] [1 3] [2 3] [3 3] [3 2] [3 1] [2 1] [1 1]]\n[[1 2]]\n")
	s.want(`MONTRE VOISINS [9223372036854775807 1] [3 3]`, "[]\n")
	s.want(`MONTRE VOISINAGE {{1 0} {0 1}} [COMPTE FILTRE :?1 [:? = 1]]`, "{{1 2} {2 1}}\n")
	s.want(`ECRIS CHEMIN 1 [LISTE :? + 1 :? * 2] [:? = 10]`, "1 2 4 5 10\n")
	s.want(`MONTRE CHEMINCOUT 1 [LISTE (LISTE :? + 1 1) (LISTE :? * 2 3)] [:? = 10]`, "[7 [1 2 3 4 5 10]]\n")
	s.want(`MONTRE (ACCESSIBLES 0 [LISTE :? + 1 :? - 1] 2)`, "[[0 0] [1 1] [-1 1] [2 2] [-2 2]]\n")
	s.want(`MONTRE CHEMIN 1 [(LISTE :? + 2)] [:? = 1] MONTRE CHEMIN 1 [[]] [:? = 2]`, "[1]\n[]\n")
	s.want(`ECRIS CHEMINCOUT 1 [(LISTE (LISTE 2 -1))] [:? = 2]`, "ERR:CHEMINCOUT N'AIME PAS [2 -1] ; CHEMINCOUT ATTEND : DEPART [ [ SUCCESSEUR COUT ] ... DE :? ] [ BUT ATTEINT PAR :? ]")
	s.fichier("lab.txt", "#####\n#S..#\n#.#.#\n#..E#\n#####\n")
	s.ok(`DONNE "G LISFICHIER "lab.txt "GRILLE POUR LIBRES :P RENDS FILTRE VOISINS :P :G [(ITEMMD :? :G) <> "#] FIN`)
	s.want(`ECRIS (COMPTE CHEMIN [2 2] [LIBRES :?] [(ITEMMD :? :G) = "E]) - 1 ECRIS COMPTE ACCESSIBLES [2 2] [LIBRES :?]`, "4\n8\n")
	// un espace d'etats sans fin s'interrompt
	go func() { time.Sleep(50 * time.Millisecond); s.in.Interrupt() }()
	s.want(`ECRIS CHEMIN 1 [(LISTE :? + 2)] [:? = 2]`, "ERR:INTERROMPU !")
}

// une cle n'unit que des valeurs egales pour EGAL? (mots exacts, booleens a part,
// tableaux par identite), et reste bornee
func TestClesCommeEgal(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE FREQUENCES (LISTE "007 "7 7 7.0) MONTRE FREQUENCES [[VRAI] [TRUE]]`,
		"[[007 1] [7 3]]\n[[[VRAI] 1] [[TRUE] 1]]\n")
	s.want(`ECRIS MEMORISE "C "007 [1] ECRIS MEMORISE "C "7 [2]`, "1\n2\n")
	s.want("MONTRE FREQUENCES [ı I] MONTRE FREQUENCES [k K]", "[[ı 1] [I 1]]\n[[k 2]]\n")
	s.want(`DONNE "A {1} DONNE "B {1} MONTRE FREQUENCES (LISTE :A :B :A) MONTRE CHEMIN :A [(LISTE :B)] [EGAL? :? :B]`,
		"[[{1} 2] [{1} 1]]\n[{1} {1}]\n")
	s.want(`DONNEPROP "OBJ [3 4] 10 DONNEPROP "OBJ (MOT CAR 0 CAR 91 CAR 35 3 CAR 59 CAR 35 4 CAR 59 CAR 93) 20 ECRIS PROP "OBJ [3 4]`, "10\n")
	s.want(`POUR MODIF :V FIXEITEMMD [1 2] :G 9 RENDS :V FIN DONNE "G {{1 2}} MONTRE VOISINAGE :G [MODIF :?] MONTRE :G`,
		"{{1 2}}\n{{1 9}}\n")
	s.want(`DONNE "W "x REPETE 21 [DONNE "W MOT :W :W] ECRIS MEMORISE "LONG :W [42]`, "ERR:CLE TROP GROSSE")
}

// les longs traitements s'arretent sur Ctrl+C
func TestInterruptionDonnees(t *testing.T) {
	s := newSession(t)
	s.in.Interrupt()
	if _, err := s.in.extractInts(strings.Repeat("x", 4<<20)); err != ErrInterrompu {
		t.Errorf("ENTIERS : %v", err)
	}
	items := make([]Value, 100000)
	for k := range items {
		items[k] = NumberValue(float64(k))
	}
	if _, _, err := s.in.groupBy(items, items); err != ErrInterrompu {
		t.Errorf("FREQUENCES : %v", err)
	}
}

// troisieme relecture : tableaux litteraux dans une cle, NaN, interruption a tout
// alignement
func TestClesTableauxEtNaN(t *testing.T) {
	s := newSession(t)
	for j := 1; j <= 30; j++ {
		runtime.GC()
		s.want(fmt.Sprintf(`ECRIS MEMORISE "L [{%d}] [%d]`, j, j), fmt.Sprintf("%d\n", j))
	}
	s.want(`ECRIS EGAL? [{1}] [{1}] MONTRE FREQUENCES (LISTE [{1}] [{1}] [{2}])`, "VRAI\n[[[{1}] 2] [[{2}] 1]]\n")
	s.want(`DONNE "N (1e308 * 10) - (1e308 * 10) MONTRE FREQUENCES (LISTE :N :N)`, "ERR:FREQUENCES N'AIME PAS NaN")
	s.in.Interrupt()
	if _, err := s.in.extractInts(" " + strings.Repeat("1 ", 1000000)); err != ErrInterrompu {
		t.Errorf("ENTIERS : %v", err)
	}
}

// un tableau dans une liste compte par son ecriture, comme pour EGAL?
func TestClesTableauxEcrits(t *testing.T) {
	s := newSession(t)
	s.want(`DONNE "A [{[a]}] DONNE "B (LISTE PREM :A) ECRIS EGAL? :A :B ECRIS MEMORISE "C :A [11] ECRIS MEMORISE "C :B [22]`,
		"FAUX\n11\n22\n")
	s.want(`DONNE "T (TABLEAU 1 -7) FIXEITEM -7 :T 5 DONNE "U {5}@-7 ECRIS EGAL? (LISTE :T) (LISTE :U) ECRIS MEMORISE "D (LISTE :T) [1] ECRIS MEMORISE "D (LISTE :U) [2]`,
		"VRAI\n1\n1\n")
	s.want(`ECRIS MEMORISE "E [{1}] [1] ECRIS MEMORISE "E [{1}@0] [2]`, "1\n2\n")
	// tres profond : la cle suit la troncature de l'affichage
	s.want(`DONNE "A [{[a]}] DONNE "T TABLEAU 1 FIXEITEM 1 :T (MOT CAR 91 "a CAR 93) DONNE "B (LISTE :T)
REPETE 9998 [DONNE "A (LISTE :A) DONNE "B (LISTE :B)]
ECRIS EGAL? :A :B ECRIS MEMORISE "P :A [11] ECRIS MEMORISE "P :B [22]`, "FAUX\n11\n22\n")
}

// POURCHAQUE parcourt aussi un tableau (les lignes d'une grille)
func TestPourchaqueTableau(t *testing.T) {
	s := newSession(t)
	s.want(`POURCHAQUE {{1 2} {3 4}} [POURCHAQUE :? [TAPE :?]] ECRIS []`, "1234\n")
	s.want(`POURCHAQUE "I {5 6} [ECRIS :I]`, "5\n6\n")
}

// POSITIONS : rangs, indices, ou positions [ligne colonne] dans une grille
func TestPositions(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE POSITIONS "S {{X S} {S .}} MONTRE POSITIONS "b [a B c b] MONTRE POSITIONS 3 {1 3 3}@0`, "[[1 2] [2 1]]\n[2 4]\n[1 2]\n")
	s.want(`MONTRE POSITIONS "n "banane MONTRE POSITIONS 7 [1 2] MONTRE POSITIONS "x {} MONTRE POSITIONS 1 {{1} 1}`, "[3 5]\n[]\n[]\n[2]\n")
	s.want(`ECRIS COMPTE POSITIONS VRAI {{VRAI FAUX} {VRAI VRAI}} DONNE "G (TABLEAUMD [2 2] 0) FIXEITEMMD [1 0] :G 5 MONTRE POSITIONS 5 :G`, "3\n[[1 0]]\n")
}

// DECOUPE : les mots d'une ligne, ou une coupe a des positions
func TestDecoupe(t *testing.T) {
	s := newSession(t)
	s.want(`MONTRE DECOUPE "R48 [2] MONTRE DECOUPE "2025-12-01 [5 6 8 9] MONTRE DECOUPE "abc [4]`, "[R 48]\n[2025 - 12 - 01]\n[abc ]\n")
	s.want(`MONTRE (DECOUPE (MOT CAR 32 "a CAR 32 CAR 32 "b CAR 9))`, "[a b]\n")
	s.want(`MONTRE DECOUPE "1-2--3 "-`, "[1 2  3]\n")
	s.want(`MONTRE DECOUPE "abc [1]`, "ERR:DECOUPE N'AIME PAS [1] ; DECOUPE ATTEND : MOT \"SEPARATEUR  OU  MOT [ POSITIONS ]  OU  ( DECOUPE MOT )")
	s.want(`MONTRE DECOUPE "abc [3 2]`, "ERR:DECOUPE N'AIME PAS [3 2] ; DECOUPE ATTEND : MOT \"SEPARATEUR  OU  MOT [ POSITIONS ]  OU  ( DECOUPE MOT )")
	s.want(`MONTRE DECOUPE "abc "`, "ERR:DECOUPE VEUT UN SEPARATEUR NON VIDE")
}

// l'aide interne calcule les resultats des exemples dans la langue de la fiche
func TestAideResultatsAnglais(t *testing.T) {
	lines, ok := aideDetail("EN", "SOLVE")
	if !ok {
		t.Fatal("pas de fiche SOLVE")
	}
	if got := strings.Join(lines, "\n"); !strings.Contains(got, "X = 2 or X = 3") {
		t.Errorf("resultat non traduit :\n%s", got)
	}
}

// DONNE [noms] valeurs : plusieurs variables d'un coup, l'ancienne forme intacte
func TestDonnePlusieurs(t *testing.T) {
	s := newSession(t)
	s.want(`DONNE [X Y] [3 4] ECRIS :X + :Y DONNE [S C] DECOUPE "R48 [2] ECRIS :S ECRIS :C`, "7\nR\n48\n")
	s.want(`DONNE [A B] {5 [6 7]} MONTRE :B DONNE "Z [1 2] MONTRE :Z DONNE [] [] FIXE [W] [9] ECRIS :W`, "[6 7]\n[1 2]\n9\n")
	s.want(`POUR P LOCAL "U DONNE [U V] [1 2] ECRIS :U FIN P ECRIS :V ECRIS NOM? "U`, "1\n2\nFAUX\n")
	s.want(`DONNE [X Y] [1 2 3]`, "ERR:DONNE VEUT AUTANT DE NOMS QUE DE VALEURS")
	s.want(`DONNE [X Y] 5`, "ERR:DONNE N'AIME PAS 5")
	s.want(`DONNE "Q 0 DONNE [Q [R]] [1 2] ECRIS :Q`, "ERR:DONNE N'AIME PAS [Q [R]]")
	s.want(`ECRIS :Q`, "0\n")
	s.in.SetLang("EN")
	s.want(`MAKE [A B] [1 2] PRINT :A + :B`, "3\n")
	if got := s.in.ErrorText(fmt.Errorf("DONNE VEUT AUTANT DE NOMS QUE DE VALEURS")); got != "MAKE WANTS AS MANY NAMES AS VALUES" {
		t.Error(got)
	}
}

// la console et l'editeur passent en majuscules tout ce qu'on tape : un exemple
// de l'aide doit pouvoir se taper tel quel, donc sans minuscule (hors
// commentaire)
func TestExemplesTapables(t *testing.T) {
	for fr, e := range helpData {
		for _, ex := range append(append([]string{}, e.exemples...), enExamples(e)...) {
			code, _, _ := strings.Cut(ex, ";")
			if code != strings.ToUpper(code) {
				t.Errorf("%s : %s", fr, ex)
			}
		}
	}
}
