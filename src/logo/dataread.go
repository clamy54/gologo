package logo

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// lecture de donnees : un fichier texte d'un coup, deja decoupe (LISFICHIER), et
// les entiers ecrits dans un texte (ENTIERS)

// au-dela, un "entier" de l'entree est plus probablement une erreur : SetString
// sur des millions de chiffres prendrait un temps fou
const maxIntDigits = 10000

var errNombreTropLong = fmt.Errorf("NOMBRE TROP LONG")

// tout le texte du fichier de donnees nomme par nameVal (dossier de travail,
// memes regles et plafonds que FICHIERVERSTABLEAU). refuse un fichier binaire
func (i *Interp) readTextFile(nameVal Value) (string, error) {
	name, err := toWord(nameVal)
	if err != nil {
		return "", err
	}
	rel, err := dataName(name)
	if err != nil {
		return "", err
	}
	root, err := i.openWorkRoot()
	if err != nil {
		return "", err
	}
	defer root.Close()
	data, err := readRegular(root, foldName(root, rel), maxDataBytes)
	if err != nil {
		return "", err
	}
	if !isTextData(data) {
		return "", errBinaire // un binaire ferait n'importe quoi en "lignes"
	}
	return string(data), nil
}

// les entiers ecrits dans s, dans l'ordre (interruptible). un '-' colle devant des chiffres est un
// signe, sauf juste apres une lettre ou un chiffre : "x=-3" donne -3, mais
// "12-34" donne 12 et 34 (une plage) et "a-1" donne 1
func (i *Interp) extractInts(s string) ([]Value, error) {
	var out []Value
	next := 0 // prochain controle d'interruption
	for k := 0; k < len(s); k++ {
		if k >= next {
			if i.brk.Load() {
				return nil, ErrInterrompu
			}
			next = k + 1<<16
		}
		if s[k] < '0' || s[k] > '9' {
			continue
		}
		start := k
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k-start > maxIntDigits {
			return nil, errNombreTropLong
		}
		digits := s[start:k]
		if start > 0 && s[start-1] == '-' {
			prev, _ := utf8.DecodeLastRuneInString(s[:start-1])
			if start < 2 || !unicode.IsLetter(prev) && !unicode.IsDigit(prev) {
				digits = "-" + digits
			}
		}
		if len(out) >= maxArrayCells {
			return nil, fmt.Errorf("TABLEAU TROP GRAND")
		}
		if n, err := strconv.ParseInt(digits, 10, 64); err == nil {
			out = append(out, intResultFromInt64(n))
		} else {
			b, _ := new(big.Int).SetString(digits, 10)
			out = append(out, intResult(b))
		}
	}
	return out, nil
}

func valuesToList(vs []Value) Value {
	out := make([]Datum, len(vs))
	for k, v := range vs {
		out[k] = valueToDatum(v)
	}
	return ListValue(out)
}

// les lignes en blocs : une ligne vide (ou faite de blancs) separe deux blocs,
// plusieurs de suite n'en font pas un vide
func splitBlocks(lines []string) [][]string {
	var out [][]string
	var cur []string
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			if cur != nil {
				out = append(out, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, l)
	}
	if cur != nil {
		out = append(out, cur)
	}
	return out
}

func wordsToList(ws []string) Value {
	out := make([]Datum, len(ws))
	for k, w := range ws {
		out[k] = valueToDatum(WordValue(w))
	}
	return ListValue(out)
}

// les lignes en tableau a 2 dimensions de caracteres [ligne colonne], origine 1.
// une ligne plus courte que la plus longue est completee par des espaces
func linesToGrid(lines []string) (Value, error) {
	if len(lines) == 0 {
		return ArrayValue(&Array{Origin: 1}), nil
	}
	rows := make([][]rune, len(lines))
	w := 1
	for k, l := range lines {
		rows[k] = []rune(l)
		w = max(w, len(rows[k]))
	}
	if !mdSizeOK([]int{len(rows), w}) { // cases ET tableaux de lignes
		return Value{}, fmt.Errorf("TABLEAU TROP GRAND")
	}
	grid, err := buildMD([]int{len(rows), w}, 1)
	if err != nil {
		return Value{}, err
	}
	for r, row := range rows {
		cells := grid.Items[r].Arr.Items
		for c := range cells {
			ch := ' '
			if c < len(row) {
				ch = row[c]
			}
			cells[c] = WordValue(string(ch))
		}
	}
	return ArrayValue(grid), nil
}

func (i *Interp) registerData() {
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}

	// LISFICHIER nomfichier format : lit tout un fichier texte et le rend deja
	// decoupe. format (FR ou EN) :
	//	"TEXTE   tout le fichier en un mot (sans le dernier saut de ligne)
	//	"LIGNES  liste des lignes
	//	"BLOCS   liste des blocs separes par une ligne vide, chacun liste de lignes
	//	"NOMBRES pour chaque ligne, la liste de ses entiers
	//	"ENTIERS liste de tous les entiers du fichier
	//	"GRILLE  tableau [ligne colonne] des caracteres (cf ITEMMD)
	op(2, func(in *Interp, a []Value) (Value, error) {
		format, err := toWord(a[1])
		if err != nil {
			return Value{}, err
		}
		text, err := in.readTextFile(a[0])
		if err != nil {
			return Value{}, err
		}
		text = strings.ReplaceAll(text, "\r\n", "\n")
		format = strings.ToUpper(format)
		switch format {
		case "TEXTE", "TEXT":
			return WordValue(strings.TrimSuffix(text, "\n")), nil
		case "ENTIERS", "INTEGERS":
			ns, err := in.extractInts(text)
			if err != nil {
				return Value{}, err
			}
			return valuesToList(ns), nil
		}
		lines := splitLines(text)
		switch format {
		case "LIGNES", "LINES":
			return wordsToList(lines), nil
		case "BLOCS", "BLOCKS":
			blocks := splitBlocks(lines)
			out := make([]Datum, len(blocks))
			for k, b := range blocks {
				out[k] = valueToDatum(wordsToList(b))
			}
			return ListValue(out), nil
		case "NOMBRES", "NUMBERS":
			out := make([]Datum, len(lines))
			for k, l := range lines {
				ns, err := in.extractInts(l)
				if err != nil {
					return Value{}, err
				}
				out[k] = valueToDatum(valuesToList(ns))
			}
			return ListValue(out), nil
		case "GRILLE", "GRID":
			return linesToGrid(lines)
		}
		return Value{}, fmt.Errorf("LISFICHIER N'AIME PAS %s", format)
	}, "LISFICHIER")

	// ENTIERS texte : la liste des entiers ecrits dans texte (mot ou liste), cf
	// extractInts pour le signe
	op(1, func(in *Interp, a []Value) (Value, error) {
		ns, err := in.extractInts(a[0].String())
		if err != nil {
			return Value{}, err
		}
		return valuesToList(ns), nil
	}, "ENTIERS")
}
