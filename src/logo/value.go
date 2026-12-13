// Package logo : l'interpreteur Logo (lecture, valeurs, evaluateur, primitives).
// aucune dependance graphique, le rendu passe par turtle.Canvas
package logo

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// type d'une valeur Logo (nombre, mot, liste...)
type Kind int

const (
	KNone   Kind = iota // "rien", ce que rend une commande (valeur zero)
	KNumber             // nombre (float64)
	KWord               // mot (chaine)
	KList               // liste (suite de Datum non evalues)
	KBool               // booleen (VRAI/FAUX)
	KArray              // tableau (cases mutables), passe par reference
	KInt                // entier exact (au-dela de 2^53, la ou float64 decroche)
	KRat                // fraction exacte non entiere (cf fractions.go)
)

// ce que rend une commande qui ne produit aucun objet
var None = Value{Kind: KNone}

// vrai objet Logo, par opposition a "rien"
func (v Value) HasValue() bool { return v.Kind != KNone }

// une valeur Logo, type connu seulement a l'execution
type Value struct {
	Kind Kind
	Num  float64
	Word string
	Bool bool
	List []Datum  // contenu d'une liste (elements non evalues, re-executables)
	Arr  *Array   // contenu d'un tableau (KArray)
	Int  *big.Int // valeur d'un entier exact (KInt)
	Rat  *big.Rat // valeur d'une fraction (KRat)
}

// un tableau Logo : des cases evaluees + une origine (indice de la 1re case, 1 par
// defaut). pointeur, donc copier la Value partage le meme tableau (modifier l'un
// modifie l'autre) - exactement comme en FMSLogo. pour dupliquer : COPIETABLEAU
type Array struct {
	Items  []Value
	Origin int
}

func ArrayValue(a *Array) Value { return Value{Kind: KArray, Arr: a} }

func NumberValue(n float64) Value { return Value{Kind: KNumber, Num: n} }

// un entier exact (KInt). cf bignum.go pour la fabrication "intelligente" qui
// rebascule en float64 quand la valeur tient sans perte (intResult)
func IntValue(b *big.Int) Value { return Value{Kind: KInt, Int: b} }

// chiffres significatifs pour arrondir les resultats et gommer le bruit flottant
// 11 = compromis lisibilite / precision
const sigDigits = 11

// 2^53 : au-dela float64 ne compte plus les entiers un par un. en deca, tout
// entier est exact, donc inutile (et nuisible) de le raboter a 11 chiffres.
const maxExactIntFloat64 = float64(1 << 53)

// arrondit x a sigDigits chiffres significatifs (gomme le bruit flottant)
// laisse tranquille 0, l'infini et NaN
func roundSig(x float64) float64 {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	// un entier qui tient exactement dans float64 : on n'y touche pas, l'arrondi
	// a 11 chiffres ne servait qu'a gommer le bruit des fractions (0.1*10=1)
	if x == math.Trunc(x) && math.Abs(x) <= maxExactIntFloat64 {
		return x
	}
	mag := int(math.Floor(math.Log10(math.Abs(x))))
	e := sigDigits - 1 - mag
	// chemin rapide : 10^0 a 10^22 sont exacts en float64, et y = x*10^e n'est
	// faux que d'un demi-ulp. il ne decide mal que si y tombe tout pres d'un
	// demi-entier : on laisse alors l'ecriture decimale trancher
	if e >= -22 && e <= 22 {
		p := math.Pow10(absInt(e))
		y := x * p
		if e < 0 {
			y = x / p
		}
		fr := math.Abs(y - math.Trunc(y))
		if math.Abs(fr-0.5) > 4*(math.Nextafter(math.Abs(y), math.Inf(1))-math.Abs(y)) {
			if e < 0 {
				return math.Round(y) * p
			}
			return math.Round(y) / p
		}
	}
	r, err := strconv.ParseFloat(strconv.FormatFloat(x, 'g', sigDigits, 64), 64)
	if err != nil || math.IsInf(r, 0) {
		return x // pres du plus grand float64, l'arrondi deborderait : valeur gardee telle quelle
	}
	return r
}

// valeur nombre issue d'un calcul, arrondie (cf sigDigits/roundSig)
func numResult(n float64) Value { return NumberValue(roundSig(n)) }

func WordValue(s string) Value { return Value{Kind: KWord, Word: s} }

func BoolValue(b bool) Value { return Value{Kind: KBool, Bool: b} }

func ListValue(items []Datum) Value { return Value{Kind: KList, List: items} }

// veracite Logo d'une valeur (pour SI/TANTQUE). un mot vaut vrai s'il s'ecrit VRAI
// ou TRUE : les deux langues sont toujours comprises, comme pour les primitives
func (v Value) IsTrue() bool {
	switch v.Kind {
	case KBool:
		return v.Bool
	case KWord:
		return strings.EqualFold(v.Word, "VRAI") || strings.EqualFold(v.Word, "TRUE")
	default:
		return false
	}
}

// booleen porte par v : un vrai booleen, ou un mot VRAI/FAUX/TRUE/FALSE
func (v Value) asBool() (b, ok bool) {
	switch v.Kind {
	case KBool:
		return v.Bool, true
	case KWord:
		switch strings.ToUpper(v.Word) {
		case "VRAI", "TRUE":
			return true, true
		case "FAUX", "FALSE":
			return false, true
		}
	}
	return false, false
}

// la valeur telle que Logo l'afficherait (ECRIS)
func (v Value) String() string { return v.texte(false) }

// ecriture d'une valeur ; en : booleens en TRUE/FALSE (affichage en anglais).
// sans en, l'ecriture canonique VRAI/FAUX, qui sert aux comparaisons et aux cles
func (v Value) texte(en bool) string {
	switch v.Kind {
	case KNumber:
		return formatNumber(v.Num)
	case KInt:
		return v.Int.String()
	case KRat:
		return v.Rat.RatString()
	case KWord:
		return v.Word
	case KBool:
		return texteBool(v.Bool, en)
	case KList:
		parts := make([]string, len(v.List))
		for i, d := range v.List {
			parts[i] = d.texte(1, en)
		}
		return strings.Join(parts, " ")
	case KArray:
		return v.Arr.texte(0, en)
	}
	return ""
}

func texteBool(b, en bool) string {
	switch {
	case b && en:
		return "TRUE"
	case b:
		return "VRAI"
	case en:
		return "FALSE"
	}
	return "FAUX"
}

// un tableau facon FMSLogo : { a b c }, avec @origine si elle n'est pas 1
func (a *Array) String() string { return a.str(0) }

func (a *Array) str(depth int) string { return a.texte(depth, false) }

func (a *Array) texte(depth int, en bool) string {
	if depth >= maxDataDepth {
		return "{...}"
	}
	parts := make([]string, len(a.Items))
	for i, e := range a.Items {
		switch e.Kind {
		case KArray:
			parts[i] = e.Arr.texte(depth+1, en)
		case KList:
			sub := make([]string, len(e.List))
			for k, d := range e.List {
				sub[k] = d.texte(depth+2, en)
			}
			parts[i] = strings.Join(sub, " ")
		default:
			parts[i] = e.texte(en)
		}
	}
	s := "{" + strings.Join(parts, " ") + "}"
	if a.Origin != 1 {
		s += "@" + strconv.Itoa(a.Origin)
	}
	return s
}

// petits entiers deja formates : une conversion de petit entier en mot (indices
// de boucle, coordonnees de grille, chiffres d'une cle...) revient tres souvent
// dans les boucles serrees. les pre-formater evite une allocation a chaque fois.
var smallInts [1024]string

func init() {
	for i := range smallInts {
		smallInts[i] = strconv.Itoa(i)
	}
}

// nombre facon Logo : entier sans decimale, sinon decimale minimale
func formatNumber(n float64) string {
	if n == float64(int64(n)) {
		i := int64(n)
		if i >= 0 && i < int64(len(smallInts)) {
			return smallInts[i]
		}
		return strconv.FormatInt(i, 10)
	}
	return strconv.FormatFloat(n, 'g', -1, 64)
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
