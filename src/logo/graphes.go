package logo

import (
	"container/heap"
	"fmt"
	"math"
	"math/big"
	"math/bits"
)

// graphes : COMPOSANTES, TRITOPOLOGIQUE et TOUTESDISTANCES lisent un graphe
// donne par une liste d'endroits et un gabarit de successeurs (comme
// ACCESSIBLES) ; ARBRECOUVRANT lit une liste de liens [a b cout]

// au-dela, TOUTESDISTANCES (n x n distances, n^3 calculs) serait trop long
const maxToutesDistances = 2000

// liens lus en tout (doublons retires), octets des cles des endroits, et
// octets des cles [depart arrivee] que TOUTESDISTANCES peut poser (variables
// pour les tests)
var (
	maxLiensGraphe  = maxArrayCells
	maxOctetsGraphe = maxOctetsEnsembles
	maxOctetsCarnet = maxOctetsEnsembles
)

// les endroits de la liste, puis ceux qu'on atteint depuis eux, numerotes dans
// cet ordre ; liens[k] : les successeurs de k (et leurs couts si avecCout)
type graphe struct {
	vals        []Value
	index       map[string]int
	octets      int // octets des cles en tout
	liens       [][]int
	couts       [][]int64
	sansTableau bool // un tableau seul est refuse comme endroit
}

func (g *graphe) ajoute(v Value, limite int) (int, error) {
	k, err := keyOf(v)
	if err != nil {
		return 0, err
	}
	if n, ok := g.index[k]; ok {
		return n, nil
	}
	if g.sansTableau && v.Kind == KArray {
		return 0, nAimePas(v)
	}
	if len(g.vals) >= limite {
		return 0, errTropDEtats
	}
	if g.octets += len(k); g.octets > maxOctetsGraphe {
		return 0, errPlusDePlace
	}
	g.index[k] = len(g.vals)
	g.vals = append(g.vals, v)
	g.liens = append(g.liens, nil)
	g.couts = append(g.couts, nil)
	return len(g.vals) - 1, nil
}

// [successeur cout], cout entier (negatif permis)
func coutSigne(v Value) (Value, int64, error) {
	if v.Kind == KList && len(v.List) == 2 {
		st, err := datumToValue(v.List[0])
		if err != nil {
			return Value{}, 0, err
		}
		cv, err := datumToValue(v.List[1])
		if err != nil {
			return Value{}, 0, err
		}
		if c, ok := asIntOperand(cv); ok && c.IsInt64() {
			return st, c.Int64(), nil
		}
	}
	return Value{}, 0, nAimePas(v)
}

// un lien en double n'est garde qu'une fois (avec le plus petit cout)
func (i *Interp) lisGraphe(liste Value, succ []Datum, avecCout bool, limite int) (*graphe, error) {
	return i.lisGrapheDe(&graphe{index: map[string]int{}}, liste, succ, avecCout, limite)
}

func (i *Interp) lisGrapheDe(g *graphe, liste Value, succ []Datum, avecCout bool, limite int) (*graphe, error) {
	if liste.Kind != KList {
		return nil, nAimePas(liste)
	}
	for _, d := range liste.List {
		if i.brk.Load() {
			return nil, ErrInterrompu
		}
		v, err := datumToValue(d)
		if err != nil {
			return nil, err
		}
		if _, err := g.ajoute(v, limite); err != nil {
			return nil, err
		}
	}
	total := 0
	deja := map[int]int{} // successeurs de n deja vus -> rang dans liens[n]
	for n := 0; n < len(g.vals); n++ {
		if i.brk.Load() {
			return nil, ErrInterrompu
		}
		next, err := i.successors(succ, g.vals[n])
		if err != nil {
			return nil, err
		}
		clear(deja)
		for k, p := range next {
			if k&0xff == 0xff && i.brk.Load() {
				return nil, ErrInterrompu
			}
			v, c := p, int64(0)
			if avecCout {
				if v, c, err = coutSigne(p); err != nil {
					return nil, err
				}
			}
			m, err := g.ajoute(v, limite)
			if err != nil {
				return nil, err
			}
			if r, ok := deja[m]; ok {
				if avecCout && c < g.couts[n][r] {
					g.couts[n][r] = c
				}
				continue
			}
			if total++; total > maxLiensGraphe {
				return nil, errPlusDePlace
			}
			deja[m] = len(g.liens[n])
			g.liens[n] = append(g.liens[n], m)
			if avecCout {
				g.couts[n] = append(g.couts[n], c)
			}
		}
	}
	return g, nil
}

// union-find
type groupes []int

func nouveauxGroupes(n int) groupes {
	g := make(groupes, n)
	for k := range g {
		g[k] = k
	}
	return g
}

func (g groupes) chef(k int) int {
	for g[k] != k {
		g[k] = g[g[k]]
		k = g[k]
	}
	return k
}

// faux si a et b etaient deja ensemble
func (g groupes) relie(a, b int) bool {
	a, b = g.chef(a), g.chef(b)
	if a == b {
		return false
	}
	if a > b {
		a, b = b, a
	}
	g[b] = a
	return true
}

// COMPOSANTES liste [ voisins ] : les groupes d'endroits relies entre eux (un
// lien compte dans les deux sens), dans l'ordre de leur premier endroit
func (i *Interp) composantes(a []Value) (Value, error) {
	succ, err := templateArg(a[1])
	if err != nil {
		return Value{}, err
	}
	g, err := i.lisGraphe(a[0], succ, false, maxStates)
	if err != nil {
		return Value{}, err
	}
	uf := nouveauxGroupes(len(g.vals))
	for n, ls := range g.liens {
		if n&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		for _, m := range ls {
			uf.relie(n, m)
		}
	}
	rang := map[int]int{}
	var out [][]Datum
	for n, v := range g.vals {
		if n&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		c := uf.chef(n)
		r, ok := rang[c]
		if !ok {
			r = len(out)
			rang[c] = r
			out = append(out, nil)
		}
		out[r] = append(out[r], valueToDatum(v))
	}
	res := make([]Datum, len(out))
	for k, l := range out {
		res[k] = Datum{Kind: DList, List: l}
	}
	return ListValue(res), nil
}

// file des endroits prets : le plus petit numero d'abord
type filePrets []int

func (q filePrets) Len() int           { return len(q) }
func (q filePrets) Less(a, b int) bool { return q[a] < q[b] }
func (q filePrets) Swap(a, b int)      { q[a], q[b] = q[b], q[a] }
func (q *filePrets) Push(x any)        { *q = append(*q, x.(int)) }
func (q *filePrets) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

// TRITOPOLOGIQUE liste [ suivants ] : chaque endroit avant ses suivants ; a
// choix egal, le premier dans l'ordre de la liste
func (i *Interp) triTopologique(a []Value) (Value, error) {
	succ, err := templateArg(a[1])
	if err != nil {
		return Value{}, err
	}
	g, err := i.lisGraphe(a[0], succ, false, maxStates)
	if err != nil {
		return Value{}, err
	}
	avant := make([]int, len(g.vals)) // nombre de liens qui arrivent
	for n, ls := range g.liens {
		if n&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		for _, m := range ls {
			avant[m]++
		}
	}
	q := &filePrets{}
	for n, c := range avant {
		if c == 0 {
			*q = append(*q, n)
		}
	}
	heap.Init(q)
	out := make([]Datum, 0, len(g.vals))
	for q.Len() > 0 {
		if len(out)&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		n := heap.Pop(q).(int)
		out = append(out, valueToDatum(g.vals[n]))
		for _, m := range g.liens[n] {
			if avant[m]--; avant[m] == 0 {
				heap.Push(q, m)
			}
		}
	}
	if len(out) < len(g.vals) {
		return Value{}, fmt.Errorf("TRITOPOLOGIQUE : LES LIENS FORMENT UN CYCLE")
	}
	return ListValue(out), nil
}

// entier sur 128 bits : une distance est la somme d'au plus 2000 couts int64,
// et un detour qui deborde d'un int64 peut encore etre battu ou redescendre
type i128 struct {
	hi int64
	lo uint64
}

func i128De(v int64) i128 { return i128{v >> 63, uint64(v)} }

func (a i128) plus(b i128) i128 {
	lo, c := bits.Add64(a.lo, b.lo, 0)
	return i128{a.hi + b.hi + int64(c), lo}
}

func (a i128) avant(b i128) bool { return a.hi < b.hi || (a.hi == b.hi && a.lo < b.lo) }

func (a i128) valeur() Value {
	if a.hi == int64(a.lo)>>63 {
		return intResultFromInt64(int64(a.lo))
	}
	b := new(big.Int).Lsh(big.NewInt(a.hi), 64)
	return intResult(b.Add(b, new(big.Int).SetUint64(a.lo)))
}

// TOUTESDISTANCES "carnet liste [ [successeur cout] ... ] : la distance la plus
// courte de chaque endroit a chaque autre (Floyd-Warshall), notee comme
// DONNEPROP "carnet [ depart arrivee ] distance. couts entiers, negatifs permis.
// un tableau seul n'est pas un endroit : [ depart arrivee ] l'ecrirait par son
// contenu, et deux tableaux distincts y prendraient la meme cle
func (i *Interp) toutesDistances(a []Value) error {
	obj, err := toWord(a[0])
	if err != nil {
		return err
	}
	succ, err := templateArg(a[2])
	if err != nil {
		return err
	}
	g, err := i.lisGrapheDe(&graphe{index: map[string]int{}, sansTableau: true}, a[1], succ, true, maxToutesDistances)
	if err != nil {
		return err
	}
	n := len(g.vals)
	d := make([]i128, n*n)
	vu := make([]bool, n*n) // une distance est connue
	for x := 0; x < n; x++ {
		vu[x*n+x] = true
		for k, y := range g.liens[x] {
			if c := i128De(g.couts[x][k]); !vu[x*n+y] || c.avant(d[x*n+y]) {
				d[x*n+y], vu[x*n+y] = c, true
			}
		}
	}
	for k := 0; k < n; k++ {
		if i.brk.Load() {
			return ErrInterrompu
		}
		lk, vk := d[k*n:k*n+n], vu[k*n:k*n+n]
		for x := 0; x < n; x++ {
			if !vu[x*n+k] {
				continue
			}
			dxk := d[x*n+k]
			lx, vx := d[x*n:x*n+n], vu[x*n:x*n+n]
			for y, dky := range lk {
				if !vk[y] {
					continue
				}
				if s := dxk.plus(dky); !vx[y] || s.avant(lx[y]) {
					lx[y], vx[y] = s, true
				}
			}
		}
		for x := 0; x < n; x++ {
			if d[x*n+x].hi < 0 {
				return fmt.Errorf("TOUTESDISTANCES : CYCLE DE COUT NEGATIF")
			}
		}
	}
	// chaque [ depart arrivee ] ecrit (pose faux) ou verifie (pose vrai) : tout
	// est verifie, cles et place, avant de poser la premiere distance
	objKey := upperKey(obj)
	octets := 0
	parcours := func(pose bool) error {
		poses := map[propIdx]bool{}
		for x := 0; x < n; x++ {
			for y := 0; y < n; y++ {
				if !vu[x*n+y] {
					continue
				}
				if y&0xff == 0 && i.brk.Load() {
					return ErrInterrompu
				}
				name, pk, err := propKey(ListValue([]Datum{valueToDatum(g.vals[x]), valueToDatum(g.vals[y])}))
				if err != nil {
					return err
				}
				if poses[pk] {
					continue
				}
				poses[pk] = true
				if !pose {
					if octets += len(pk.key); octets > maxOctetsCarnet {
						return errPlusDePlace
					}
					continue
				}
				i.setProp(objKey, name, pk, d[x*n+y].valeur())
			}
		}
		return nil
	}
	if err := parcours(false); err != nil {
		return err
	}
	return parcours(true)
}

// un cout lu une fois : entier exact, ou decimal fini
type coutLu struct {
	ent *big.Int // nil : decimal
	f   float64
}

func lisCout(v Value) (coutLu, bool) {
	if n, ok := asIntOperand(v); ok {
		return coutLu{ent: n}, true
	}
	f, err := toNumber(v)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return coutLu{}, false
	}
	return coutLu{f: f}, true
}

// comparaison exacte, meme entre un grand entier et un decimal
func (x coutLu) cmp(y coutLu) int {
	switch {
	case x.ent != nil && y.ent != nil:
		return x.ent.Cmp(y.ent)
	case x.ent == nil && y.ent == nil:
		switch {
		case x.f < y.f:
			return -1
		case x.f > y.f:
			return 1
		}
		return 0
	}
	return x.big().Cmp(y.big())
}

func (x coutLu) big() *big.Float {
	if x.ent != nil {
		return new(big.Float).SetInt(x.ent)
	}
	return new(big.Float).SetFloat64(x.f)
}

// ARBRECOUVRANT [ [a b cout] ... ] : les liens qui relient tous les endroits au
// moindre cout total (Kruskal). rend [ total [ liens gardes ] ], les liens dans
// l'ordre ou ils sont choisis, du moins cher au plus cher
func (i *Interp) arbreCouvrant(liste Value) (Value, error) {
	if liste.Kind != KList {
		return Value{}, nAimePas(liste)
	}
	type lien struct {
		a, b int
		cout Value
		lu   coutLu
		d    Datum
	}
	ids := map[string]int{}
	id := func(v Value) (int, error) {
		k, err := keyOf(v)
		if err != nil {
			return 0, err
		}
		n, ok := ids[k]
		if !ok {
			n = len(ids)
			ids[k] = n
		}
		return n, nil
	}
	liens := make([]lien, 0, len(liste.List))
	for k, d := range liste.List {
		if k&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		if d.Kind != DList || len(d.List) != 3 {
			return Value{}, &badData{obj: apercuDatum(d)}
		}
		var v [3]Value
		for j := range v {
			x, err := datumToValue(d.List[j])
			if err != nil {
				return Value{}, err
			}
			v[j] = x
		}
		lu, ok := lisCout(v[2])
		if !ok {
			return Value{}, &badData{obj: apercuDatum(d)}
		}
		na, err := id(v[0])
		if err != nil {
			return Value{}, err
		}
		nb, err := id(v[1])
		if err != nil {
			return Value{}, err
		}
		liens = append(liens, lien{na, nb, v[2], lu, d})
	}
	if err := i.sortStable(liens, func(x, y int) bool { return liens[x].lu.cmp(liens[y].lu) < 0 }); err != nil {
		return Value{}, err
	}
	uf := nouveauxGroupes(len(ids))
	total := intResultFromInt64(0)
	var gardes []Datum
	for k, l := range liens {
		if k&0xfff == 0xfff && i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		if !uf.relie(l.a, l.b) {
			continue
		}
		s, err := applyOp("+", total, l.cout)
		if err != nil {
			return Value{}, err
		}
		if s.Kind == KNumber && (math.IsInf(s.Num, 0) || math.IsNaN(s.Num)) {
			return Value{}, fmt.Errorf("CALCUL TROP GROS")
		}
		total = s
		gardes = append(gardes, l.d)
	}
	return ListValue([]Datum{valueToDatum(total), {Kind: DList, List: gardes}}), nil
}

func (i *Interp) registerGraphes() {
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}
	op(2, func(in *Interp, a []Value) (Value, error) { return in.composantes(a) }, "COMPOSANTES")
	op(2, func(in *Interp, a []Value) (Value, error) { return in.triTopologique(a) }, "TRITOPOLOGIQUE")
	op(1, func(in *Interp, a []Value) (Value, error) { return in.arbreCouvrant(a[0]) }, "ARBRECOUVRANT")
	i.register(cmd(3, func(in *Interp, a []Value) error { return in.toutesDistances(a) }), "TOUTESDISTANCES")
}
