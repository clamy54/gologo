package logo

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"beroot.com/logo/turtle"
)

// la grammaire de coloration de l'extension VS Code suit les primitives de
// l'interpreteur. GOLOG_GENGRAMMAR=1 go test . -run TestGrammaireVSCode la reecrit
func TestGrammaireVSCode(t *testing.T) {
	in := New(turtle.New(turtle.NewRecorder()), io.Discard)
	got := grammaire(in.Completions(""))
	path := filepath.Join("..", "..", "vscode", "syntaxes", "gologo.tmLanguage.json")
	if os.Getenv("GOLOG_GENGRAMMAR") != "" {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(old, []byte("\r\n"), []byte("\n")), got) {
		t.Error("grammaire VS Code perimee : GOLOG_GENGRAMMAR=1 go test . -run TestGrammaireVSCode")
	}
}

// mots de structure, colores a part des autres primitives
var motsControle = strings.Fields(`POUR TO FIN END SI IF SINON IFELSE SIVRAI IFTRUE IFT
	SIFAUX IFFALSE IFF TEST REPETE REPEAT REPETEPOUR FOR POURCHAQUE FOREACH TANTQUE
	WHILE JUSQUA UNTIL FAIS.TANTQUE DO.WHILE FAIS.JUSQUA DO.UNTIL REPETETOUJOURS
	FOREVER RENDS OUTPUT OP STOP ATTRAPE CATCH LANCE THROW QUITTE BYE SORTIE EXEC
	RUN DONNE MAKE LOCALE LOCAL SORS BREAK SUIVANT CONTINUE`)

type tmName struct {
	Name string `json:"name"`
}

type tmRule struct {
	Name     string            `json:"name,omitempty"`
	Match    string            `json:"match"`
	Captures map[string]tmName `json:"captures,omitempty"`
}

type tmGrammar struct {
	Schema    string   `json:"$schema"`
	Comment   string   `json:"comment"`
	Name      string   `json:"name"`
	ScopeName string   `json:"scopeName"`
	Patterns  []tmRule `json:"patterns"`
}

// grammaire TextMate : commentaires, POUR nom, mots cites, :variables, nombres,
// mots de structure, primitives (FR et EN), operateurs. sans la casse
func grammaire(prims []string) []byte {
	ctl := map[string]bool{}
	for _, n := range motsControle {
		ctl[n] = true
	}
	var control, other []string
	for _, n := range prims {
		if ctl[n] {
			control = append(control, n)
		} else {
			other = append(other, n)
		}
	}
	// les plus longs d'abord : l'alternative s'arrete au premier qui convient
	alt := func(names []string) string {
		q := make([]string, len(names))
		for k, n := range names {
			q[k] = regexp.QuoteMeta(n)
		}
		sort.Slice(q, func(a, b int) bool {
			if len(q[a]) != len(q[b]) {
				return len(q[a]) > len(q[b])
			}
			return q[a] < q[b]
		})
		return strings.Join(q, "|")
	}
	// un mot est entoure de blancs, de crochets, de parentheses ou d'operateurs
	// (cf readToken). '\' et '$' protegent le caractere suivant ; une espace
	// protegee termine le mot. '<' colle a #, b ou B est une alteration musicale
	// (RE<#, cf altSuffix) : il reste dans le mot
	const sep = `\s\[\](){}+\-*/=<>`
	const alter = `<[#bB]`
	before, after := `(?<![^`+sep+`])`, `(?![^`+sep+`;]|`+alter+`)`
	const esc = `[\\$]\S`
	const escEnd = `(?:[\\$][ \t]|[\\$]$)?`
	quoted := `"(?:` + esc + `|[^\s\[\](){};\\$])*` + escEnd                                // '"a-b' : un seul mot
	word := `(?:` + esc + `|(?<=[^` + sep + `])` + alter + `|[^` + sep + `;\\$])+` + escEnd // nom : coupe aux operateurs
	g := tmGrammar{
		Schema:    "https://raw.githubusercontent.com/martinring/tmlanguage/master/tmlanguage.json",
		Comment:   "genere par TestGrammaireVSCode (src/logo/grammaire_test.go), ne pas modifier",
		Name:      "GoLogo",
		ScopeName: "source.gologo",
		Patterns: []tmRule{
			// '#' en tete de mot commente (pas dans DO#), ';' partout hors echappement
			{Name: "comment.line.number-sign.gologo", Match: before + `(?<![^` + sep + `]<)#.*$`},
			{Name: "comment.line.semicolon.gologo", Match: `;.*$`},
			{Match: `(?i)^\s*(POUR|TO)\s+(` + word + `)`, Captures: map[string]tmName{
				"1": {"keyword.control.gologo"}, "2": {"entity.name.function.gologo"}}},
			{Name: "string.other.quoted-word.gologo", Match: quoted},
			{Name: "variable.other.gologo", Match: `:` + word},
			{Name: "constant.numeric.gologo", Match: before + `(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?` + after},
			{Name: "keyword.control.gologo", Match: `(?i)` + before + `(?:` + alt(control) + `)` + after},
			{Name: "support.function.gologo", Match: `(?i)` + before + `(?:` + alt(other) + `)` + after},
			{Name: "keyword.operator.gologo", Match: `[+\-*/=<>]`},
			// les autres mots, en entier : un ';' protege n'y ouvre pas de commentaire
			{Match: word},
		},
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	enc.Encode(g)
	return b.Bytes()
}
