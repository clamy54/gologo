package logo

// plages d'entiers [ debut fin ], bornes comprises : REUNIONPLAGES,
// INTERPLAGES, OTEPLAGES, TAILLEPLAGES, SUPERPOSEPLAGES. les bornes sont des
// entiers exacts (big.Int), les resultats tries, sans chevauchement, les
// plages qui se touchent recollees

import (
	"math"
	"math/big"
)

type plage struct{ deb, fin *big.Int }

// plage valuee de SUPERPOSEPLAGES
type plageVal struct {
	deb, fin *big.Int
	val      Value
}

var bigUn = big.NewInt(1)

// place comptee par plage lue ou rendue (objets Go, a peu pres), en plus de
// l'ecriture de ses nombres ; le total d'un appel est borne par maxOctetsCumuls
const octetsParPlage = 512

// place prise par un appel ; au-dela de maxOctetsCumuls, PLUS DE PLACE
type budgetPlages struct{ octets int64 }

func (b *budgetPlages) prend(n int64) error {
	if b.octets += n; b.octets > maxOctetsCumuls {
		return errPlusDePlace
	}
	return nil
}

func octetsEntier(x *big.Int) int64 { return int64(x.BitLen()) / 8 }

// les elements d'une liste ou d'un tableau
func (i *Interp) elementsPlages(v Value) ([]Value, error) {
	switch v.Kind {
	case KList:
		return i.vecteurElems(v)
	case KArray:
		return append([]Value(nil), v.Arr.Items...), nil
	}
	return nil, nAimePas(v)
}

func nbElements(v Value) int {
	switch v.Kind {
	case KList:
		return len(v.List)
	case KArray:
		return len(v.Arr.Items)
	}
	return 0
}

// une plage seule (premier element nombre) ou une liste de plages. la place
// est comptee avant toute copie
func (i *Interp) listeDePlages(v Value, b *budgetPlages) ([]Value, error) {
	if i.brk.Load() {
		return nil, ErrInterrompu
	}
	if err := b.prend(int64(nbElements(v)) * octetsParPlage); err != nil {
		return nil, err
	}
	xs, err := i.elementsPlages(v)
	if err != nil {
		return nil, err
	}
	if len(xs) > 0 && xs[0].Kind != KList && xs[0].Kind != KArray {
		return []Value{v}, nil
	}
	return xs, nil
}

// [ debut fin ] ou [ debut fin valeur ] : n nombres, les deux premiers entiers
func (i *Interp) bornesPlage(p Value, n int, b *budgetPlages) (*big.Int, *big.Int, []Value, error) {
	if nbElements(p) != n {
		return nil, nil, nil, nAimePas(p)
	}
	xs, err := i.elementsPlages(p)
	if err != nil {
		return nil, nil, nil, nAimePas(p)
	}
	deb, ok1 := asIntOperand(xs[0])
	fin, ok2 := asIntOperand(xs[1])
	if !ok1 || !ok2 {
		return nil, nil, nil, nAimePas(p)
	}
	if err := b.prend(2 * (octetsEntier(deb) + octetsEntier(fin))); err != nil {
		return nil, nil, nil, err
	}
	return deb, fin, xs, nil
}

// les plages non vides de v, dans l'ordre donne
func (i *Interp) lisPlages(v Value, b *budgetPlages) ([]plage, error) {
	xs, err := i.listeDePlages(v, b)
	if err != nil {
		return nil, err
	}
	out := make([]plage, 0, len(xs))
	for k, p := range xs {
		if k&0xfff == 0xfff && i.brk.Load() {
			return nil, ErrInterrompu
		}
		deb, fin, _, err := i.bornesPlage(p, 2, b)
		if err != nil {
			return nil, err
		}
		if deb.Cmp(fin) <= 0 {
			out = append(out, plage{deb, fin})
		}
	}
	return out, nil
}

// triees, fusionnees : chevauchement ou contact ([1 3] [4 6] -> [1 6])
func (i *Interp) reunionPlages(ps []plage) ([]plage, error) {
	if err := i.sortStable(ps, func(a, b int) bool { return ps[a].deb.Cmp(ps[b].deb) < 0 }); err != nil {
		return nil, err
	}
	var out []plage
	suivant := new(big.Int)
	for k, p := range ps {
		if k&0xfff == 0xfff && i.brk.Load() {
			return nil, ErrInterrompu
		}
		if n := len(out); n > 0 && p.deb.Cmp(suivant.Add(out[n-1].fin, bigUn)) <= 0 {
			if p.fin.Cmp(out[n-1].fin) > 0 {
				out[n-1].fin = p.fin
			}
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

// les morceaux communs de deux listes propres
func (i *Interp) interPlages(a, b []plage) ([]plage, error) {
	var out []plage
	for x, y, k := 0, 0, 0; x < len(a) && y < len(b); k++ {
		if k&0xfff == 0xfff && i.brk.Load() {
			return nil, ErrInterrompu
		}
		deb, fin := a[x].deb, a[x].fin
		if b[y].deb.Cmp(deb) > 0 {
			deb = b[y].deb
		}
		if b[y].fin.Cmp(fin) < 0 {
			fin = b[y].fin
		}
		if deb.Cmp(fin) <= 0 {
			out = append(out, plage{deb, fin})
		}
		if a[x].fin.Cmp(b[y].fin) < 0 {
			x++
		} else {
			y++
		}
	}
	return out, nil
}

// ce qui est dans a et pas dans b (listes propres)
func (i *Interp) otePlages(a, b []plage) ([]plage, error) {
	var out []plage
	y, k := 0, 0
	for _, p := range a {
		deb := p.deb
		for y < len(b) && b[y].fin.Cmp(deb) < 0 {
			y++ // b[y] entierement avant ce qui reste de p
		}
		for z := y; z < len(b) && b[z].deb.Cmp(p.fin) <= 0; z++ {
			if k++; k&0xfff == 0xfff && i.brk.Load() {
				return nil, ErrInterrompu
			}
			if b[z].deb.Cmp(deb) > 0 {
				out = append(out, plage{deb, new(big.Int).Sub(b[z].deb, bigUn)})
			}
			if b[z].fin.Cmp(deb) >= 0 {
				deb = new(big.Int).Add(b[z].fin, bigUn)
			}
			if deb.Cmp(p.fin) > 0 {
				break
			}
		}
		if k++; k&0xfff == 0xfff && i.brk.Load() {
			return nil, ErrInterrompu
		}
		if deb.Cmp(p.fin) <= 0 {
			out = append(out, plage{deb, p.fin})
		}
	}
	return out, nil
}

// le resultat dans la forme de l'entree : liste, ou tableau de meme origine
func (i *Interp) rendPlages(modele Value, items []Value) (Value, error) {
	if modele.Kind == KArray {
		return ArrayValue(&Array{Items: items, Origin: modele.Arr.Origin}), nil
	}
	return i.listeVecteur(items)
}

func (i *Interp) plagesValeur(modele Value, ps []plage, b *budgetPlages) (Value, error) {
	if err := b.prend(int64(len(ps)) * octetsParPlage); err != nil {
		return Value{}, err
	}
	items := make([]Value, len(ps))
	for k, p := range ps {
		if k&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		items[k] = ListValue([]Datum{valueToDatum(intResult(p.deb)), valueToDatum(intResult(p.fin))})
	}
	return i.rendPlages(modele, items)
}

// les deux arguments en listes propres
func (i *Interp) deuxListesPlages(a, b Value, bu *budgetPlages) ([]plage, []plage, error) {
	pa, err := i.lisPlages(a, bu)
	if err != nil {
		return nil, nil, err
	}
	pb, err := i.lisPlages(b, bu)
	if err != nil {
		return nil, nil, err
	}
	if pa, err = i.reunionPlages(pa); err != nil {
		return nil, nil, err
	}
	if pb, err = i.reunionPlages(pb); err != nil {
		return nil, nil, err
	}
	return pa, pb, nil
}

// une valeur de SUPERPOSEPLAGES : exacte (entier, fraction, decimal fini pris
// pour son ecriture, 0.1 = 1/10), ou infinie, ou NaN
type apport struct {
	r   *big.Rat // nil si infini ou NaN ; partage, ne pas modifier
	dec bool     // un decimal : la somme sera decimale
	inf int      // -1, +1
	nan bool
}

func apportDe(v Value) (apport, bool) {
	if r, ok := asRatOperand(v); ok {
		return apport{r: r}, true
	}
	f, err := toNumber(v)
	switch {
	case err != nil:
		return apport{}, false
	case math.IsNaN(f):
		return apport{nan: true}, true
	case math.IsInf(f, 0):
		return apport{inf: int(math.Copysign(1, f))}, true
	}
	return apport{r: decimalRat(f), dec: true}, true
}

func (a apport) nul() bool { return a.r != nil && a.r.Sign() == 0 }

// somme des plages actives. ajouter puis retirer une valeur redonne exactement
// la somme d'avant, meme avec des decimaux, des infinis ou NaN : on garde la
// somme exacte des valeurs finies et le compte des autres
type cumulPlages struct {
	somme            big.Rat
	nDec, nPos, nNeg int
	nNaN             int
}

func (c *cumulPlages) ajoute(a apport, signe int) error {
	switch {
	case a.nan:
		c.nNaN += signe
	case a.inf > 0:
		c.nPos += signe
	case a.inf < 0:
		c.nNeg += signe
	default:
		if signe > 0 {
			c.somme.Add(&c.somme, a.r)
		} else {
			c.somme.Sub(&c.somme, a.r)
		}
		if a.dec {
			c.nDec += signe
		}
		if c.somme.Num().BitLen()+c.somme.Denom().BitLen() > maxPowBits {
			return errAlgTropGros
		}
	}
	return nil
}

// la valeur courante, comme + la donnerait (un seul arrondi) ; ok faux si 0
func (c *cumulPlages) valeur() (Value, bool) {
	switch {
	case c.nNaN > 0 || c.nPos > 0 && c.nNeg > 0:
		return NumberValue(math.NaN()), true
	case c.nPos > 0:
		return NumberValue(math.Inf(1)), true
	case c.nNeg > 0:
		return NumberValue(math.Inf(-1)), true
	case c.somme.Sign() == 0:
		return Value{}, false
	case c.nDec > 0:
		return numResult(ratFloat(&c.somme)), true
	}
	return ratResult(new(big.Rat).Set(&c.somme)), true
}

func memeValeur(a, b Value) bool {
	if a.Kind == KNumber && b.Kind == KNumber && math.IsNaN(a.Num) && math.IsNaN(b.Num) {
		return true
	}
	return valuesEqual(a, b)
}

// SUPERPOSEPLAGES : balayage. chaque plage donne (debut, +valeur) et
// (fin+1, -valeur) ; entre deux positions qui se suivent, la somme courante
func (i *Interp) superposePlages(v Value) (Value, error) {
	var b budgetPlages
	xs, err := i.listeDePlages(v, &b)
	if err != nil {
		return Value{}, err
	}
	type evenement struct {
		pos   *big.Int
		val   apport
		signe int
	}
	evs := make([]evenement, 0, 2*len(xs))
	for k, p := range xs {
		if k&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		deb, fin, elems, err := i.bornesPlage(p, 3, &b)
		if err != nil {
			return Value{}, err
		}
		a, ok := apportDe(elems[2])
		if !ok {
			return Value{}, nAimePas(p)
		}
		if a.r != nil {
			if err := b.prend(2 * valeurOctets(ratResult(a.r))); err != nil {
				return Value{}, err
			}
		}
		if deb.Cmp(fin) > 0 || a.nul() {
			continue
		}
		evs = append(evs, evenement{deb, a, 1}, evenement{new(big.Int).Add(fin, bigUn), a, -1})
	}
	if err := i.sortStable(evs, func(a, b int) bool { return evs[a].pos.Cmp(evs[b].pos) < 0 }); err != nil {
		return Value{}, err
	}
	var out []plageVal
	var cumul cumulPlages
	for k := 0; k < len(evs); {
		pos := evs[k].pos
		for ; k < len(evs) && evs[k].pos.Cmp(pos) == 0; k++ {
			if k&0xfff == 0xfff && i.brk.Load() {
				return Value{}, ErrInterrompu
			}
			if err := cumul.ajoute(evs[k].val, evs[k].signe); err != nil {
				return Value{}, err
			}
		}
		if k == len(evs) {
			break
		}
		val, ok := cumul.valeur()
		if !ok {
			continue
		}
		fin := new(big.Int).Sub(evs[k].pos, bigUn)
		if n := len(out); n > 0 && memeValeur(out[n-1].val, val) &&
			new(big.Int).Add(out[n-1].fin, bigUn).Cmp(pos) == 0 {
			out[n-1].fin = fin
			continue
		}
		if err := b.prend(octetsParPlage + octetsEntier(pos) + octetsEntier(fin) + valeurOctets(val)); err != nil {
			return Value{}, err
		}
		out = append(out, plageVal{pos, fin, val})
	}
	items := make([]Value, len(out))
	for k, p := range out {
		if k&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		items[k] = ListValue([]Datum{valueToDatum(intResult(p.deb)), valueToDatum(intResult(p.fin)), valueToDatum(p.val)})
	}
	return i.rendPlages(v, items)
}

// place a peu pres prise par l'ecriture d'un nombre
func valeurOctets(v Value) int64 {
	switch v.Kind {
	case KInt:
		return int64(v.Int.BitLen())*3/10 + 1
	case KRat:
		return int64(v.Rat.Num().BitLen()+v.Rat.Denom().BitLen())*3/10 + 2
	}
	return 8
}

func (i *Interp) registerPlages() {
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}
	// ensemble : union, intersection ou difference, sur des listes propres
	ensemble := func(f func(in *Interp, a, b []plage) ([]plage, error)) func(*Interp, []Value) (Value, error) {
		return func(in *Interp, a []Value) (Value, error) {
			var b budgetPlages
			pa, pb, err := in.deuxListesPlages(a[0], a[1], &b)
			if err != nil {
				return Value{}, err
			}
			ps, err := f(in, pa, pb)
			if err != nil {
				return Value{}, err
			}
			if ps, err = in.reunionPlages(ps); err != nil {
				return Value{}, err
			}
			return in.plagesValeur(a[0], ps, &b)
		}
	}
	op(1, func(in *Interp, a []Value) (Value, error) {
		var b budgetPlages
		ps, err := in.lisPlages(a[0], &b)
		if err != nil {
			return Value{}, err
		}
		if ps, err = in.reunionPlages(ps); err != nil {
			return Value{}, err
		}
		return in.plagesValeur(a[0], ps, &b)
	}, "REUNIONPLAGES")
	op(2, ensemble((*Interp).interPlages), "INTERPLAGES")
	op(2, ensemble((*Interp).otePlages), "OTEPLAGES")
	op(1, func(in *Interp, a []Value) (Value, error) {
		var b budgetPlages
		ps, err := in.lisPlages(a[0], &b)
		if err != nil {
			return Value{}, err
		}
		if ps, err = in.reunionPlages(ps); err != nil {
			return Value{}, err
		}
		total, d := new(big.Int), new(big.Int)
		for k, p := range ps {
			if k&0xfff == 0xfff && in.brk.Load() {
				return Value{}, ErrInterrompu
			}
			total.Add(total, d.Sub(p.fin, p.deb))
			total.Add(total, bigUn)
		}
		return intResult(total), nil
	}, "TAILLEPLAGES")
	op(1, func(in *Interp, a []Value) (Value, error) {
		return in.superposePlages(a[0])
	}, "SUPERPOSEPLAGES")
}
