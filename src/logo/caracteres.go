package logo

import (
	"sync/atomic"
	"unicode/utf8"
	"unsafe"
)

// caracteres d'un mot sans le convertir en []rune a chaque appel. un long mot
// garde ses infos (ascii, caracteres) tant que c'est le dernier vu : ITEM :I :M
// dans une boucle ne reparcourt plus tout :M. memes resultats que []rune, y
// compris sur de l'UTF-8 invalide (un octet invalide = un caractere U+FFFD)

const motLong = 64 // en dessous, parcours direct

type infoMot struct {
	w     string
	ascii bool
	r     []rune // caracteres si pas ascii, en lecture seule
}

var dernierMot atomic.Pointer[infoMot]

// infos du dernier long mot vu, nil si c'est un autre. c.w tient la memoire :
// meme adresse et meme longueur, c'est le meme mot
func motConnu(w string) *infoMot {
	c := dernierMot.Load()
	if c != nil && len(c.w) == len(w) && unsafe.StringData(c.w) == unsafe.StringData(w) {
		return c
	}
	return nil
}

func infosMot(w string) *infoMot {
	if c := motConnu(w); c != nil {
		return c
	}
	c := &infoMot{w: w, ascii: estASCII(w)}
	if !c.ascii {
		c.r = []rune(w)
	}
	dernierMot.Store(c)
	return c
}

func estASCII(w string) bool {
	for i := 0; i < len(w); i++ {
		if w[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// nombre de caracteres (COMPTE)
func nbCar(w string) int {
	if c := motConnu(w); c != nil {
		if c.ascii {
			return len(w)
		}
		return len(c.r)
	}
	return utf8.RuneCountInString(w)
}

// k-ieme caractere, a partir de 1. faux hors du mot
func carA(w string, k int) (string, bool) {
	if k < 1 || k > len(w) { // jamais plus de caracteres que d'octets
		return "", false
	}
	if len(w) >= motLong {
		c := infosMot(w)
		if c.ascii {
			return w[k-1 : k], true
		}
		if k > len(c.r) {
			return "", false
		}
		return string(c.r[k-1]), true
	}
	for i, r := range w {
		if k--; k == 0 {
			return sousCar(w[i:], r), true
		}
	}
	return "", false
}

// le caractere r lu en tete de s : on reprend ses octets, sauf un octet
// invalide qui devient U+FFFD comme avec []rune
func sousCar(s string, r rune) string {
	if r < utf8.RuneSelf {
		return s[:1]
	}
	if r == utf8.RuneError {
		if _, n := utf8.DecodeRuneInString(s); n == 1 {
			return string(r)
		}
	}
	return s[:utf8.RuneLen(r)]
}

// premier ou dernier caractere, faux si le mot est vide
func bordCar(w string, first bool) (string, bool) {
	if w == "" {
		return "", false
	}
	if first {
		r, _ := utf8.DecodeRuneInString(w)
		return sousCar(w, r), true
	}
	r, n := utf8.DecodeLastRuneInString(w)
	return sousCar(w[len(w)-n:], r), true
}

// caracteres d'un mot : ascii (indexer les octets) ou []rune, en lecture seule
// (gardee pour un long mot)
func carsMot(w string) (bool, []rune) {
	if len(w) >= motLong {
		c := infosMot(w)
		return c.ascii, c.r
	}
	if estASCII(w) {
		return true, nil
	}
	return false, []rune(w)
}
