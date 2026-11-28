package logo

// listes qui grandissent par un bout (MD, MP, PH, ENFILE, EMPILE) en temps amorti
// constant. une liste est une tranche de Datum jamais modifiee en place : chaque
// ajout recopiait donc toute la liste, et "DONNE "L MD :X :L" en boucle devenait
// quadratique (20 000 elements : 2 s).
//
// un tampon garde de la place libre de part et d'autre de sa zone livree [lo, hi).
// aucune liste deja rendue ne deborde de cette zone : ecrire juste apres hi, ou
// juste avant lo, n'abime donc personne. seule une liste qui finit exactement en
// hi (ou commence exactement en lo) s'etend sur place ; toute autre est recopiee
// dans un tampon neuf, avec de la marge. les listes rendues ont une capacite egale
// a leur longueur : un append ailleurs dans le code recopie, comme avant.
//
// limite : une pile qui alterne EMPILE et DEPILE recopie a chaque EMPILE (DEPILE
// laisse la case liberee a une liste peut-etre encore tenue ailleurs)
type growBuf struct {
	arr    []Datum
	lo, hi int
}

// tampons suivis par interpreteur : quelques listes construites en parallele
const nGrowBufs = 4

func (i *Interp) trackBuf(b *growBuf) {
	i.growBufs[i.growNext] = b
	i.growNext = (i.growNext + 1) % nGrowBufs
}

// l suivie de ds
func (i *Interp) appendData(l, ds []Datum) []Datum {
	n, m := len(l), len(ds)
	if m == 0 {
		return l
	}
	if n > 0 {
		for _, b := range i.growBufs {
			if b != nil && b.hi+m <= len(b.arr) && &l[n-1] == &b.arr[b.hi-1] {
				copy(b.arr[b.hi:], ds)
				b.hi += m
				return b.arr[b.hi-n-m : b.hi : b.hi]
			}
		}
	}
	arr := make([]Datum, n+m+max(n+m, 8))
	copy(arr, l)
	copy(arr[n:], ds)
	i.trackBuf(&growBuf{arr: arr, lo: 0, hi: n + m})
	return arr[: n+m : n+m]
}

// d suivi de l
func (i *Interp) prependDatum(d Datum, l []Datum) []Datum {
	n := len(l)
	if n > 0 {
		for _, b := range i.growBufs {
			if b != nil && b.lo > 0 && &l[0] == &b.arr[b.lo] {
				b.lo--
				b.arr[b.lo] = d
				return b.arr[b.lo : b.lo+n+1 : b.lo+n+1]
			}
		}
	}
	room := max(n+1, 8)
	arr := make([]Datum, room+n+1)
	arr[room] = d
	copy(arr[room+1:], l)
	i.trackBuf(&growBuf{arr: arr, lo: room, hi: room + n + 1})
	return arr[room : room+n+1 : room+n+1]
}

// oublie les tampons (RAZ, .EFT) : rend la memoire des grosses listes construites
func (i *Interp) dropBufs() {
	i.growBufs = [nGrowBufs]*growBuf{}
}
