package logo

import (
	"container/heap"
	"fmt"
	"math"
)

// grilles et chemins. une grille est un tableau de lignes (LISFICHIER "GRILLE,
// TABLEAUMD), lue avec ITEMMD [ ligne colonne ] ; une position est la liste
// [ligne colonne]. les recherches de chemin explorent des etats quelconques (une
// position, une liste [position direction]...) : le gabarit des successeurs dit ou
// l'on peut aller depuis :?, l'interpreteur gere la file, les etats deja vus et la
// reconstitution du chemin

// au-dela, une recherche a sans doute un espace d'etats sans fin : on s'arrete
// avant de remplir la memoire (Ctrl+C reste possible avant)
const maxStates = 5_000_000

var errTropDEtats = fmt.Errorf("TROP D'ETATS")

var (
	dirs4 = [][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}                                     // haut, droite, bas, gauche
	dirs8 = [][2]int{{-1, 0}, {-1, 1}, {0, 1}, {1, 1}, {1, 0}, {1, -1}, {0, -1}, {-1, -1}} // dans le sens des aiguilles
)

// une grille : un tableau de lignes, ou seulement sa taille [hauteur largeur]
// (indices a partir de 1)
type gridShape struct {
	arr  *Array
	h, w int
}

func gridOf(v Value) (gridShape, error) {
	switch v.Kind {
	case KArray:
		return gridShape{arr: v.Arr}, nil
	case KList:
		if len(v.List) == 2 {
			h, ok1 := datumInt(v.List[0])
			w, ok2 := datumInt(v.List[1])
			if ok1 && ok2 && h >= 0 && w >= 0 {
				return gridShape{h: h, w: w}, nil
			}
		}
	}
	return gridShape{}, nAimePas(v)
}

// n dans [origin, origin+size) sans debordement d'entier
func inSpan(n, origin, size int) bool {
	return n >= origin && uint64(n)-uint64(origin) < uint64(size)
}

// la case (r, c) de la grille, si elle existe
func (g gridShape) cell(r, c int) (Value, bool) {
	if g.arr == nil {
		return Value{}, inSpan(r, 1, g.h) && inSpan(c, 1, g.w)
	}
	if !inSpan(r, g.arr.Origin, len(g.arr.Items)) {
		return Value{}, false
	}
	row := g.arr.Items[r-g.arr.Origin]
	if row.Kind != KArray || !inSpan(c, row.Arr.Origin, len(row.Arr.Items)) {
		return Value{}, false
	}
	return row.Arr.Items[c-row.Arr.Origin], true
}

// une grille : un tableau non vide dont toutes les cases sont des tableaux
func isGrid(g *Array) bool {
	if len(g.Items) == 0 {
		return false
	}
	for _, row := range g.Items {
		if row.Kind != KArray {
			return false
		}
	}
	return true
}

// copie des lignes d'une grille (pas des valeurs des cases) : VOISINAGE lit
// l'etat d'avant, meme si le gabarit modifie la grille en cours de route
func snapshotGrid(g *Array) *Array {
	rows := make([]Value, len(g.Items))
	for k, row := range g.Items {
		if row.Kind == KArray {
			row = ArrayValue(&Array{Items: append([]Value(nil), row.Arr.Items...), Origin: row.Arr.Origin})
		}
		rows[k] = row
	}
	return &Array{Items: rows, Origin: g.Origin}
}

// une position [ligne colonne]
func posArg(v Value) (int, int, error) {
	if v.Kind == KList && len(v.List) == 2 {
		r, ok1 := datumInt(v.List[0])
		c, ok2 := datumInt(v.List[1])
		if ok1 && ok2 {
			return r, c, nil
		}
	}
	return 0, 0, nAimePas(v)
}

// directions : 4, 8, ou une liste de deplacements [ [dligne dcolonne] ... ]
func dirsArg(v Value) ([][2]int, error) {
	if v.Kind == KList {
		out := make([][2]int, len(v.List))
		for k, d := range v.List {
			x, err := datumToValue(d)
			if err != nil {
				return nil, err
			}
			dr, dc, err := posArg(x)
			if err != nil {
				return nil, err
			}
			out[k] = [2]int{dr, dc}
		}
		return out, nil
	}
	switch n, err := intArg(v); {
	case err == nil && n == 4:
		return dirs4, nil
	case err == nil && n == 8:
		return dirs8, nil
	}
	return nil, nAimePas(v)
}

// (r, c) + (dr, dc), faux si ca deborde des entiers
func addPos(r, c int, d [2]int) (int, int, bool) {
	if d[0] > 0 && r > math.MaxInt-d[0] || d[0] < 0 && r < math.MinInt-d[0] ||
		d[1] > 0 && c > math.MaxInt-d[1] || d[1] < 0 && c < math.MinInt-d[1] {
		return 0, 0, false
	}
	return r + d[0], c + d[1], true
}

func posValue(r, c int) Value {
	return ListValue([]Datum{valueToDatum(intResultFromInt64(int64(r))), valueToDatum(intResultFromInt64(int64(c)))})
}

// les successeurs d'un etat : le gabarit, :? = etat, rend la liste des etats
// voisins (ou, pour CHEMINCOUT, des paires [etat cout])
func (i *Interp) successors(tmpl []Datum, v Value) ([]Value, error) {
	r, err := i.evalTemplate(tmpl, map[string]Value{"?": v})
	if err != nil {
		return nil, err
	}
	if r.Kind != KList {
		return nil, nAimePas(r)
	}
	out := make([]Value, len(r.List))
	for k, d := range r.List {
		if k&0xfff == 0xfff && i.brk.Load() {
			return nil, ErrInterrompu
		}
		if out[k], err = datumToValue(d); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (i *Interp) predicate(tmpl []Datum, v Value) (bool, error) {
	r, err := i.evalTemplate(tmpl, map[string]Value{"?": v})
	if err != nil {
		return false, err
	}
	return r.IsTrue(), nil
}

// un etat atteint : sa valeur, d'ou l'on vient (-1 au depart), sa distance
type searchNode struct {
	v      Value
	parent int
	dist   int64
}

// le nombre de pas maximal, argument k facultatif : -1 sans limite
func etapesMax(a []Value, k int) (int64, error) {
	if len(a) <= k {
		return -1, nil
	}
	n, ok := asIntOperand(a[k])
	if !ok || n.Sign() < 0 || !n.IsInt64() {
		return 0, nAimePas(a[k])
	}
	return n.Int64(), nil
}

// le chemin du depart jusqu'au noeud k
func pathTo(nodes []searchNode, k int) Value {
	var rev []Datum
	for ; k >= 0; k = nodes[k].parent {
		rev = append(rev, valueToDatum(nodes[k].v))
	}
	for a, b := 0, len(rev)-1; a < b; a, b = a+1, b-1 {
		rev[a], rev[b] = rev[b], rev[a]
	}
	return ListValue(rev)
}

// parcours en largeur depuis start, pas plus loin que maxDist (< 0 : sans
// limite). goal (si non nil) arrete au premier etat qui le verifie, depart
// compris : rend son rang, ou -1
func (i *Interp) bfs(start Value, succ []Datum, maxDist int64, goal []Datum) ([]searchNode, int, error) {
	vus := 0 // local : une recherche lancee par un gabarit ne fausse pas le compte
	defer func() { i.explores = vus }()
	k0, err := keyOf(start)
	if err != nil {
		return nil, -1, err
	}
	nodes := []searchNode{{v: start, parent: -1}}
	seen := map[string]bool{k0: true}
	octets := len(k0) // cles gardees : meme plafond que les ensembles
	for head := 0; head < len(nodes); head++ {
		if i.brk.Load() {
			return nil, -1, ErrInterrompu
		}
		n := nodes[head]
		vus++
		if goal != nil {
			ok, err := i.predicate(goal, n.v)
			if err != nil {
				return nil, -1, err
			}
			if ok {
				return nodes, head, nil
			}
		}
		if maxDist >= 0 && n.dist >= maxDist {
			continue
		}
		next, err := i.successors(succ, n.v)
		if err != nil {
			return nil, -1, err
		}
		for _, v := range next {
			k, err := keyOf(v)
			if err != nil {
				return nil, -1, err
			}
			if seen[k] {
				continue
			}
			if len(nodes) >= maxStates {
				return nil, -1, errTropDEtats
			}
			if octets += len(k); octets > maxOctetsEnsembles {
				return nil, -1, errPlusDePlace
			}
			seen[k] = true
			nodes = append(nodes, searchNode{v: v, parent: head, dist: n.dist + 1})
		}
	}
	return nodes, -1, nil
}

// file de priorite de CHEMINCOUT et CHEMINESTIME : estimation totale f = cout
// deja fait + estimation du reste (f = cout pour CHEMINCOUT) ; a f egal, le plus
// avance d'abord, puis le plus ancien (resultat reproductible)
type pqItem struct {
	f, dist int64
	seq     int
	node    int
}

// une entree au plus par etat (pos : sa place, -1 hors de la file) : un etat
// atteint moins cher est mis a jour sur place, la file ne grossit pas
type pqueue struct {
	items []pqItem
	pos   []int
}

func (q *pqueue) Len() int { return len(q.items) }
func (q *pqueue) Less(a, b int) bool {
	x, y := q.items[a], q.items[b]
	if x.f != y.f {
		return x.f < y.f
	}
	if x.dist != y.dist {
		return x.dist > y.dist
	}
	return x.seq < y.seq
}
func (q *pqueue) Swap(a, b int) {
	q.items[a], q.items[b] = q.items[b], q.items[a]
	q.pos[q.items[a].node], q.pos[q.items[b].node] = a, b
}
func (q *pqueue) Push(x any) {
	it := x.(pqItem)
	q.pos[it.node] = len(q.items)
	q.items = append(q.items, it)
}
func (q *pqueue) Pop() any {
	it := q.items[len(q.items)-1]
	q.items = q.items[:len(q.items)-1]
	q.pos[it.node] = -1
	return it
}

// ajoute it, ou remplace l'entree de son etat
func (q *pqueue) pose(it pqItem) {
	if k := q.pos[it.node]; k >= 0 {
		q.items[k] = it
		heap.Fix(q, k)
		return
	}
	heap.Push(q, it)
}

// une paire [etat cout] rendue par les successeurs de CHEMINCOUT (cout entier >= 0)
func costPair(v Value) (Value, int64, error) {
	if v.Kind == KList && len(v.List) == 2 {
		st, err := datumToValue(v.List[0])
		if err != nil {
			return Value{}, 0, err
		}
		cv, err := datumToValue(v.List[1])
		if err != nil {
			return Value{}, 0, err
		}
		if c, ok := asIntOperand(cv); ok && c.Sign() >= 0 && c.IsInt64() {
			return st, c.Int64(), nil
		}
	}
	return Value{}, 0, nAimePas(v)
}

// estimation du cout restant depuis v (gabarit de CHEMINESTIME) : entier >= 0
func (i *Interp) estimation(tmpl []Datum, v Value) (int64, error) {
	r, err := i.evalTemplate(tmpl, map[string]Value{"?": v})
	if err != nil {
		return 0, err
	}
	if c, ok := asIntOperand(r); ok && c.Sign() >= 0 && c.IsInt64() {
		return c.Int64(), nil
	}
	return 0, nAimePas(r)
}

// chemin le moins couteux a couts positifs ou nuls : Dijkstra, ou A* si estime
// (gabarit d'estimation du cout restant) n'est pas nil. rend [cout chemin], ou
// la liste vide. in.explores compte les etats examines
func (i *Interp) cheminCout(start Value, succ, goal, estime []Datum) (Value, error) {
	nodes, _, k, err := i.dijkstra(start, succ, goal, estime, -1)
	if err != nil {
		return Value{}, err
	}
	if k < 0 {
		return ListValue(nil), nil
	}
	return ListValue([]Datum{valueToDatum(intResultFromInt64(nodes[k].dist)), valueToDatum(pathTo(nodes, k))}), nil
}

// coeur de CHEMINCOUT, CHEMINESTIME et NOTECOUTS. un etat deja traite est repris
// si on l'atteint ensuite moins cher : une estimation qui ne surestime jamais
// donne encore le meilleur chemin. goal nil : jusqu'au bout. coutMax >= 0 :
// rien au-dela de ce cout. rend les etats, leurs rangs dans l'ordre ou ils sont
// traites, et le rang du but atteint (-1 sinon)
func (i *Interp) dijkstra(start Value, succ, goal, estime []Datum, coutMax int64) ([]searchNode, []int, int, error) {
	vus := 0
	defer func() { i.explores = vus }()
	k0, err := keyOf(start)
	if err != nil {
		return nil, nil, -1, err
	}
	h := func(v Value) (int64, error) {
		if estime == nil {
			return 0, nil
		}
		return i.estimation(estime, v)
	}
	h0, err := h(start)
	if err != nil {
		return nil, nil, -1, err
	}
	nodes := []searchNode{{v: start, parent: -1}}
	index := map[string]int{k0: 0}
	octets := len(k0) // cles gardees : meme plafond que les ensembles
	done := []bool{false}
	hs := []int64{h0}
	q := &pqueue{items: []pqItem{{f: h0, dist: 0, seq: 0, node: 0}}, pos: []int{0}}
	var ordre []int
	seq := 1
	for q.Len() > 0 {
		if i.brk.Load() {
			return nil, nil, -1, ErrInterrompu
		}
		it := heap.Pop(q).(pqItem)
		n := it.node
		if done[n] || it.dist > nodes[n].dist {
			continue // deja traite, ou une entree perimee
		}
		done[n] = true
		vus++
		if goal == nil {
			ordre = append(ordre, n) // NOTECOUTS seul s'en sert
		}
		if goal != nil {
			ok, err := i.predicate(goal, nodes[n].v)
			if err != nil {
				return nil, nil, -1, err
			}
			if ok {
				return nodes, ordre, n, nil
			}
		}
		next, err := i.successors(succ, nodes[n].v)
		if err != nil {
			return nil, nil, -1, err
		}
		for j, p := range next {
			if j&0xfff == 0xfff && i.brk.Load() {
				return nil, nil, -1, ErrInterrompu
			}
			v, c, err := costPair(p)
			if err != nil {
				return nil, nil, -1, err
			}
			if coutMax >= 0 && c > coutMax-nodes[n].dist {
				continue // au-dela de coutMax : ni en file, ni calcule
			}
			if c > math.MaxInt64-nodes[n].dist {
				return nil, nil, -1, fmt.Errorf("CALCUL TROP GROS")
			}
			d := nodes[n].dist + c
			k, err := keyOf(v)
			if err != nil {
				return nil, nil, -1, err
			}
			m, seen := index[k]
			if seen && nodes[m].dist <= d {
				continue
			}
			if !seen {
				if len(nodes) >= maxStates {
					return nil, nil, -1, errTropDEtats
				}
				if octets += len(k); octets > maxOctetsEnsembles {
					return nil, nil, -1, errPlusDePlace
				}
				hv, err := h(v)
				if err != nil {
					return nil, nil, -1, err
				}
				m = len(nodes)
				index[k] = m
				nodes = append(nodes, searchNode{v: v})
				done = append(done, false)
				hs = append(hs, hv)
				q.pos = append(q.pos, -1)
			}
			if hs[m] > math.MaxInt64-d {
				return nil, nil, -1, fmt.Errorf("CALCUL TROP GROS")
			}
			nodes[m].parent, nodes[m].dist = n, d
			done[m] = false // moins cher que la premiere fois : on le reprend
			q.pose(pqItem{f: d + hs[m], dist: d, seq: seq, node: m})
			seq++
		}
	}
	return nodes, ordre, -1, nil
}

func (i *Interp) registerGrids() {
	vop := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) *primitive {
		p := &primitive{arity: arity, reporter: true, variadic: true, fn: fn}
		i.register(p, names...)
		return p
	}
	op := func(arity int, fn func(*Interp, []Value) (Value, error), names ...string) {
		i.register(&primitive{arity: arity, reporter: true, fn: fn}, names...)
	}

	// VOISINS position grille : les positions voisines [ligne colonne] qui sont
	// dans la grille (haut, droite, bas, gauche). (VOISINS position grille 8) avec
	// les diagonales, ou une liste de deplacements [ [-1 0] [1 0] ... ]. la grille
	// peut n'etre que sa taille [hauteur largeur]
	vop(2, func(in *Interp, a []Value) (Value, error) {
		r, c, err := posArg(a[0])
		if err != nil {
			return Value{}, err
		}
		g, err := gridOf(a[1])
		if err != nil {
			return Value{}, err
		}
		dirs := dirs4
		if len(a) == 3 {
			if dirs, err = dirsArg(a[2]); err != nil {
				return Value{}, err
			}
		}
		out := []Datum{}
		for _, d := range dirs {
			nr, nc, ok := addPos(r, c, d)
			if !ok {
				continue
			}
			if _, ok := g.cell(nr, nc); ok {
				out = append(out, valueToDatum(posValue(nr, nc)))
			}
		}
		return ListValue(out), nil
	}, "VOISINS").argRange(2, 3)

	// POSITIONS chose conteneur : toutes les places ou se trouve chose (egalite
	// d'EGAL?) : rangs dans un mot ou une liste, indices dans un tableau, et
	// positions [ligne colonne] dans une grille (un tableau dont toutes les cases
	// sont des tableaux, ses lignes). PREM en donne la premiere, COMPTE le nombre
	op(2, func(in *Interp, a []Value) (Value, error) {
		chose, c := a[0], a[1]
		out := []Datum{}
		hit := func(v Value, at Value) {
			if valuesEqual(chose, v) {
				out = append(out, valueToDatum(at))
			}
		}
		switch c.Kind {
		case KArray:
			if isGrid(c.Arr) {
				for k, row := range c.Arr.Items {
					if in.brk.Load() {
						return Value{}, ErrInterrompu
					}
					for j, v := range row.Arr.Items {
						if j&0xfff == 0xfff && in.brk.Load() {
							return Value{}, ErrInterrompu
						}
						hit(v, posValue(c.Arr.Origin+k, row.Arr.Origin+j))
					}
				}
				break
			}
			for k, v := range c.Arr.Items {
				if k&0xfff == 0 && in.brk.Load() {
					return Value{}, ErrInterrompu
				}
				hit(v, intResultFromInt64(int64(c.Arr.Origin+k)))
			}
		case KList:
			for k, d := range c.List {
				if k&0xfff == 0 && in.brk.Load() {
					return Value{}, ErrInterrompu
				}
				v, err := datumToValue(d)
				if err != nil {
					return Value{}, err
				}
				hit(v, intResultFromInt64(int64(k+1)))
			}
		default: // un mot : ses caracteres (k compte les caracteres, pas les octets)
			k := 0
			for _, r := range c.String() {
				if k&0xfff == 0 && in.brk.Load() {
					return Value{}, ErrInterrompu
				}
				k++
				hit(WordValue(string(r)), intResultFromInt64(int64(k)))
			}
		}
		return ListValue(out), nil
	}, "POSITIONS")

	// VOISINAGE grille [ expr ] : une nouvelle grille, de meme forme, ou chaque case
	// vaut le gabarit evalue avec :? = la case, :?1 = la liste des valeurs voisines
	// (8 directions), :?2 = sa position. toutes les cases lisent l'ancienne grille :
	// une generation d'automate cellulaire. (VOISINAGE grille [ expr ] 4) sans les
	// diagonales
	vop(2, func(in *Interp, a []Value) (Value, error) {
		if a[0].Kind != KArray {
			return Value{}, nAimePas(a[0])
		}
		g := gridShape{arr: snapshotGrid(a[0].Arr)}
		tmpl, err := templateArg(a[1])
		if err != nil {
			return Value{}, err
		}
		dirs := dirs8
		if len(a) == 3 {
			if dirs, err = dirsArg(a[2]); err != nil {
				return Value{}, err
			}
		}
		rows := make([]Value, len(g.arr.Items))
		for k, row := range g.arr.Items {
			if row.Kind != KArray {
				return Value{}, nAimePas(row)
			}
			r := g.arr.Origin + k
			cells := make([]Value, len(row.Arr.Items))
			for j, v := range row.Arr.Items {
				if in.brk.Load() {
					return Value{}, ErrInterrompu
				}
				c := row.Arr.Origin + j
				var near []Datum
				for _, d := range dirs {
					if nr, nc, ok := addPos(r, c, d); ok {
						if nv, ok := g.cell(nr, nc); ok {
							near = append(near, valueToDatum(nv))
						}
					}
				}
				cells[j], err = in.evalTemplate(tmpl, map[string]Value{"?": v, "?1": ListValue(near), "?2": posValue(r, c)})
				if err != nil {
					return Value{}, err
				}
			}
			rows[k] = ArrayValue(&Array{Items: cells, Origin: row.Arr.Origin})
		}
		return ArrayValue(&Array{Items: rows, Origin: g.arr.Origin}), nil
	}, "VOISINAGE").argRange(2, 3)

	// ACCESSIBLES depart [ successeurs ] : tous les etats qu'on peut atteindre depuis
	// depart, en [ [etat distance] ... ], les plus proches d'abord (parcours en
	// largeur ; :? = etat, le gabarit rend la liste des etats voisins).
	// (ACCESSIBLES depart [ successeurs ] n) ne va pas plus loin que n pas
	vop(2, func(in *Interp, a []Value) (Value, error) {
		succ, err := templateArg(a[1])
		if err != nil {
			return Value{}, err
		}
		maxDist, err := etapesMax(a, 2)
		if err != nil {
			return Value{}, err
		}
		nodes, _, err := in.bfs(a[0], succ, maxDist, nil)
		if err != nil {
			return Value{}, err
		}
		out := make([]Datum, len(nodes))
		for k, n := range nodes {
			out[k] = Datum{Kind: DList, List: []Datum{valueToDatum(n.v), valueToDatum(intResultFromInt64(n.dist))}}
		}
		return ListValue(out), nil
	}, "ACCESSIBLES").argRange(2, 3)

	// NOTEDISTANCES "carnet depart [ successeurs ] : le parcours d'ACCESSIBLES, et
	// DONNEPROP "carnet etat distance pour chaque etat atteint. le carnet n'est pas
	// vide avant. (NOTEDISTANCES "carnet depart [ successeurs ] n) : n pas au plus
	i.register(vcmd(3, func(in *Interp, a []Value) error {
		obj, err := toWord(a[0])
		if err != nil {
			return err
		}
		succ, err := templateArg(a[2])
		if err != nil {
			return err
		}
		maxDist, err := etapesMax(a, 3)
		if err != nil {
			return err
		}
		nodes, _, err := in.bfs(a[1], succ, maxDist, nil)
		if err != nil {
			return err
		}
		objKey := upperKey(obj)
		// deux etats distincts pour la recherche peuvent avoir la meme cle de
		// propriete : on garde le plus proche, vu en premier
		if in.brk.Load() {
			return ErrInterrompu
		}
		poses := make(map[propIdx]bool, len(nodes))
		for k, n := range nodes {
			if k&0xff == 0xff && in.brk.Load() {
				return ErrInterrompu
			}
			name, pk, err := propKey(n.v)
			if err != nil {
				return err
			}
			if poses[pk] {
				continue
			}
			poses[pk] = true
			in.setProp(objKey, name, pk, intResultFromInt64(n.dist))
		}
		return nil
	}).argRange(3, 4), "NOTEDISTANCES")

	// NOTECOUTS "carnet depart [ successeurs ] : le parcours de CHEMINCOUT sans
	// but, et DONNEPROP "carnet etat cout pour chaque etat atteint (le cout le
	// plus faible). (NOTECOUTS "carnet depart [ successeurs ] coutmax) : rien
	// au-dela de coutmax
	i.register(vcmd(3, func(in *Interp, a []Value) error {
		obj, err := toWord(a[0])
		if err != nil {
			return err
		}
		succ, err := templateArg(a[2])
		if err != nil {
			return err
		}
		coutMax, err := etapesMax(a, 3)
		if err != nil {
			return err
		}
		nodes, ordre, _, err := in.dijkstra(a[1], succ, nil, nil, coutMax)
		if err != nil {
			return err
		}
		objKey := upperKey(obj)
		if in.brk.Load() {
			return ErrInterrompu
		}
		// meme cle de propriete pour deux etats : le premier traite coute le moins
		poses := make(map[propIdx]bool, len(ordre))
		for k, n := range ordre {
			if k&0xff == 0xff && in.brk.Load() {
				return ErrInterrompu
			}
			name, pk, err := propKey(nodes[n].v)
			if err != nil {
				return err
			}
			if poses[pk] {
				continue
			}
			poses[pk] = true
			in.setProp(objKey, name, pk, intResultFromInt64(nodes[n].dist))
		}
		return nil
	}).argRange(3, 4), "NOTECOUTS")

	// CHEMIN depart [ successeurs ] [ but ] : un plus court chemin (en nombre de pas)
	// de depart jusqu'au premier etat qui verifie le but, en liste d'etats depart
	// compris ; la liste vide s'il n'y en a pas
	op(3, func(in *Interp, a []Value) (Value, error) {
		succ, err := templateArg(a[1])
		if err != nil {
			return Value{}, err
		}
		goal, err := templateArg(a[2])
		if err != nil {
			return Value{}, err
		}
		nodes, k, err := in.bfs(a[0], succ, -1, goal)
		if err != nil {
			return Value{}, err
		}
		if k < 0 {
			return ListValue(nil), nil
		}
		return pathTo(nodes, k), nil
	}, "CHEMIN")

	// CHEMINCOUT depart [ successeurs ] [ but ] : le chemin le moins couteux, quand
	// chaque pas a un cout entier positif ou nul : les successeurs rendent des
	// paires [etat cout]. rend [cout chemin], ou la liste vide
	op(3, func(in *Interp, a []Value) (Value, error) {
		succ, err := templateArg(a[1])
		if err != nil {
			return Value{}, err
		}
		goal, err := templateArg(a[2])
		if err != nil {
			return Value{}, err
		}
		return in.cheminCout(a[0], succ, goal, nil)
	}, "CHEMINCOUT")

	// CHEMINESTIME depart [ successeurs ] [ but ] [ estimation ] : comme CHEMINCOUT,
	// mais en cherchant d'abord du cote du but (A*) : l'estimation rend, pour :?, le
	// cout qui reste a peu pres a faire (entier >= 0)
	op(4, func(in *Interp, a []Value) (Value, error) {
		succ, err := templateArg(a[1])
		if err != nil {
			return Value{}, err
		}
		goal, err := templateArg(a[2])
		if err != nil {
			return Value{}, err
		}
		estime, err := templateArg(a[3])
		if err != nil {
			return Value{}, err
		}
		return in.cheminCout(a[0], succ, goal, estime)
	}, "CHEMINESTIME")

	// EXPLORES : nombre d'etats examines par le dernier ACCESSIBLES, CHEMIN,
	// CHEMINCOUT ou CHEMINESTIME
	op(0, func(in *Interp, a []Value) (Value, error) {
		return intResultFromInt64(int64(in.explores)), nil
	}, "EXPLORES")
}
