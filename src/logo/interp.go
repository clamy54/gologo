package logo

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"beroot.com/logo/turtle"
)

// renvoyee par QUITTE pour demander l'arret propre de l'appli (le backend
// graphique l'intercepte)
var ErrQuitter = errors.New("QUITTE")

// l'utilisateur a coupe (touche PAUSE)
var ErrInterrompu = errors.New("INTERROMPU !")

// pile d'appels pleine (recursion). erreur de ressource, pas rattachee a une
// procedure (donc pas de "DANS ...")
var errPlusDePlace = errors.New("PLUS DE PLACE")

// liste ou tableau emboite au-dela de maxDataDepth (meme message que le lecteur)
var errTropProfond = errors.New("IMBRICATION TROP PROFONDE")

// erreur de conversion ; invoke y accroche le nom de la primitive pour faire
// "<PRIMITIVE> N'AIME PAS <objet>"
type badData struct {
	obj string
	val *Value // la valeur refusee, pour l'ecrire dans la langue courante
}

func (e *badData) Error() string { return "N'AIME PAS " + e.obj }

// rattache une erreur a la proc ou elle s'est produite : "<erreur> DANS <proc>".
// pose une seule fois, tout au fond ; au-dessus on la laisse passer
type procErr struct {
	inner error
	proc  string
}

func (e *procErr) Error() string { return e.inner.Error() + " DANS " + e.proc }

// garde la sentinelle interne joignable (errors.Is traverse le "DANS")
func (e *procErr) Unwrap() error { return e.inner }

// l'interpreteur Logo : pilote une tortue et tient les tables des primitives,
// des procedures utilisateur et des variables
type Interp struct {
	Turtle              *turtle.Turtle
	Out                 io.Writer
	rng                 *rand.Rand // RNG de HASARD/PIOCHE ; nil = rand global (auto-seede par run)
	prims               map[string]*primitive
	procs               map[string]*userProc
	defLogs             []*defJournal        // chargements en cours (cf defineFromEditor)
	vars                map[string]Value     // variables globales
	plists              map[string]*propList // listes de proprietes (PLIST/PPROP...), cle = nom en MAJUSCULES
	frames              []map[string]Value   // pile des contextes locaux (appels de procs)
	repStack            []int                // compteurs de boucle REPETE (COMPTEUR/REPCOUNT)
	boucles             int                  // boucles ouvertes depuis la derniere frontiere (cf sansBoucle)
	testResult, testSet bool                 // resultat du dernier TESTE (SIVRAI/SIFAUX)
	brk                 atomic.Bool          // drapeau partage : interruption demandee (PAUSE)
	runDepth            int                  // profondeur de RunString (CHARGE/ED imbriques)
	evalDepth           int                  // imbrication de l'evaluateur (garde anti-debordement)
	editor              Editor               // ouvre l'editeur ED
	edBuf               string               // contenu garde pour un ED sans argument
	help                Helper               // navigateur d'aide AIDE
	keyb                Keyboard             // clavier LISCAR/LL/TOUCHE?
	mouse               Mouse                // souris POSOPT/CONTACT?
	sound               Sound                // son JOUE
	joy                 Joystick             // manettes MANETTE/BOUTON?

	// reglages musicaux (OCTAVE/DUREE/TEMPO/TIMBRE/VOLUME)
	musOctave, musDuree, musTempo, musTimbre, musVolume int
	spriteDefs                                          map[int][]string // formes 16x16 de DEFSPRITE (numero >= turtle.SpriteCount)
	pager                                               Pager            // pagination de la sortie texte (CATALOGUE...)
	lang                                                string           // langue courante : "FR" (defaut) ou "EN"
	langMu                                              sync.Mutex       // protege lang (le worker ecrit, l'UI lit)
	workDir                                             string           // dossier des .GLG (vide => ~/Logo)
	examplesDir                                         string           // dossier des exemples (vide => defaut plateforme) ; commandes ...EX
	fio                                                 *fileIO          // fichiers ouverts + flux lecture/ecriture courants (E/S fichier)
	Quiet                                               bool             // tait le "VOUS VENEZ DE DEFINIR" (utile en batch/comparaison)
	eolCRLF                                             bool             // ecriture fichier en CRLF (FIXEFINLIGNE) ; defaut LF

	// listes qui grandissent par un bout (cf listbuf.go)
	growBufs [nGrowBufs]*growBuf
	growNext int

	memos map[string]map[string]memoEntry // caches de MEMORISE, par nom puis par cle (keyOf)
	// ensembles nommes (AJOUTEENSEMBLE...), par nom ; elements et octets de cles
	// de tous les ensembles
	ensembles              map[string]*ensemble
	ensElements, ensOctets int
	// groupes nommes (REUNIS...), par nom ; meme budget que les ensembles
	groupes map[string]*groupesNommes
	exact   bool // CALCULEXACT : / entre entiers rend une fraction
	// etats examines par la derniere recherche de chemin (EXPLORES)
	explores int
	// demarrage, origine de MILLISECONDES
	debut time.Time
}

// bascule la langue (Ctrl+L dans le navigateur) ; rend les donnees regenerees et
// la traduction de current dans la nouvelle langue (ou "")
type HelpSwitch func(lang, current string) (names []string, details map[string][]string, newCurrent string)

// ouvre le navigateur d'aide plein ecran. names = grille, details = fiches,
// start = "" pour la liste ou un nom canonique, switchLang sur Ctrl+L
type Helper func(names []string, details map[string][]string, start, lang string, switchLang HelpSwitch)

func (i *Interp) SetHelper(h Helper) { i.help = h }

// pagine un texte multi-lignes, facon "| more". nil en headless
type Pager func(title string, lines []string)

func (i *Interp) SetPager(p Pager) { i.pager = p }

// envoie un texte multi-lignes au pager si branche, sinon l'imprime ligne a
// ligne sur Out (headless / tests)
func (i *Interp) showPaged(title string, lines []string) error {
	if i.pager != nil {
		i.pager(title, lines)
		return nil
	}
	for _, l := range lines {
		if err := i.printLine(l); err != nil {
			return err
		}
	}
	return nil
}

// langue courante "FR"/"EN", pour localiser l'UI du backend (cf barre de statut
// de l'editeur). lecture verrouillee : l'UI la consulte de son cote
func (i *Interp) Lang() string {
	i.langMu.Lock()
	defer i.langMu.Unlock()
	return i.lang
}

// change la langue (ecriture verrouillee)
func (i *Interp) setLang(l string) {
	i.langMu.Lock()
	i.lang = l
	i.langMu.Unlock()
}

// SetLang fixe la langue de demarrage ("FR" par defaut, "EN"), pour l'option -e de la CLI.
func (i *Interp) SetLang(l string) { i.setLang(l) }

// ouvre l'editeur plein ecran. valider=false = on a annule (Ctrl+C). nil en headless
type Editor func(initial string) (texte string, valider bool)

func (i *Interp) SetEditor(e Editor) { i.editor = e }

// lit le clavier (LISCAR/LL/TOUCHE?). nil en headless.
// ok==false = Ctrl+C : la primitive renvoie alors ErrInterrompu
type Keyboard interface {
	ReadChar() (r rune, ok bool)
	ReadLine() (line string, ok bool)
	KeyPending() bool
}

func (i *Interp) SetKeyboard(k Keyboard) { i.keyb = k }

// position et etat de la souris pour POSOPT/CONTACT?. MousePos rend les coords
// Logo et si le pointeur est dans le champ ; MouseDown si un bouton est presse
type Mouse interface {
	MousePos() (x, y float64, inField bool)
	MouseDown() bool
}

func (i *Interp) SetMouse(m Mouse) { i.mouse = m }

// joue une note (backend audio) pour JOUE. Tone bloque le temps de la note ;
// freq <= 0 = silence ; timbre 0-255 choisit la forme d'onde, volume 0-100 le niveau.
// nil = pas de son
type Sound interface {
	Tone(freqHz float64, ms int, timbre int, volume int)
}

func (i *Interp) SetSound(s Sound) { i.sound = s }

// manettes emulees au clavier (MANETTE/BOUTON?). JoyDir rend 0-8 (0 = repos,
// 1 = haut, horaire) ; JoyButton si le tir est presse. le clavier fait la manette 0
type Joystick interface {
	JoyDir(n int) int
	JoyButton(n int) bool
}

func (i *Interp) SetJoystick(j Joystick) { i.joy = j }

// Filler / Labeler : trucs que le backend graphique sait faire, cherches sur i.Out.
// REMPLIS peint la zone sous la tortue ; ETIQUETTE ecrit du texte dans le champ.
// absents sans ecran (la primitive ne fait alors rien)
type Filler interface {
	Fill(x, y float64, c turtle.Color)
}
type Labeler interface {
	Label(x, y float64, text string, c turtle.Color)
}

// demande l'arret du programme (Ctrl+C / PAUSE). appelable depuis plusieurs
// taches ; pris en compte aux points de controle de exec. coupe aussi les anims
// en cours, histoire de ne pas laisser des sprites gigoter tout seuls
func (i *Interp) Interrupt() {
	i.brk.Store(true)
	if i.Turtle != nil {
		i.Turtle.StopAllMotion()
	}
}

// une interruption est-elle demandee ? pour les backends qui bloquent longtemps
// (le son d'une note) et doivent s'arreter des le Ctrl+C
func (i *Interp) Interrupted() bool { return i.brk.Load() }

// une primitive native : soit fn (arite fixe), soit special (forme speciale qui
// lit elle-meme ses arguments via le curseur)
type primitive struct {
	name     string
	arity    int  // nb d'arguments hors parentheses
	reporter bool // rend une valeur (operation)
	variadic bool // arite variable entre parentheses
	minArgs  int  // forme ( OP ... ) : nb minimal d'arguments
	maxArgs  int  // forme ( OP ... ) : nb maximal d'arguments (0 = sans limite)
	fn       func(i *Interp, args []Value) (Value, error)
	special  func(e *eval) (Value, error)
	// une liste ou un tableau en 1er argument en est le seul : SOMME [1 2 3]
	listeSeule bool
}

// borne le nombre d'arguments de la forme entre parentheses. sans ca, (TABLEAU) ou
// (HASARD) appelleraient la primitive sans l'argument qu'elle lit d'office
func (p *primitive) argRange(min, max int) *primitive {
	p.minArgs, p.maxArgs = min, max
	return p
}

// une procedure utilisateur (POUR ... FIN)
type userProc struct {
	name   string
	params []string
	body   []Datum
	text   string // source brute (saisie editeur) ; vide => on la reconstruit
}

// signal de controle de flux (STOP / RENDS / LOGO), trimballe comme une erreur
// pour casser l'execution en cours
type ctrl struct {
	kind ctrlKind
	val  Value
}

type ctrlKind int

const (
	ctlStop    ctrlKind = iota // STOP : fin de la procedure (commande)
	ctlOutput                  // RENDS : fin + une valeur (operation)
	ctlLogo                    // LOGO : arret total, retour tout en haut
	ctlSors                    // SORS : fin de la boucle la plus interieure
	ctlSuivant                 // SUIVANT : tour suivant de la boucle la plus interieure
)

func (c *ctrl) Error() string { return "ctrl" }

// signal interne d'appel en position terminale. au lieu d'empiler un appel Go de
// plus, callProc l'attrape et reutilise le contexte courant (trampoline) : la
// recursion terminale ne mange donc pas de pile. ne sort jamais d'un corps de proc
type tailCall struct {
	proc   *userProc
	args   []Value
	output bool // true = RENDS <proc> (on attend une valeur) ; false = appel commande nu (rien ne doit remonter)
}

func (t *tailCall) Error() string { return "tailcall" }

// cree un interpreteur relie a une tortue et a une sortie texte
func New(t *turtle.Turtle, out io.Writer) *Interp {
	i := &Interp{
		Turtle: t,
		Out:    out,
		prims:  map[string]*primitive{},
		procs:  map[string]*userProc{},
		vars:   map[string]Value{},
		plists: map[string]*propList{},
		memos:  map[string]map[string]memoEntry{},
		lang:   "FR",
		// workDir vide => ~/Logo par defaut, resolu paresseusement (voir files.go)
		musOctave: octaveDefaut, musDuree: dureeDefaut, musTempo: tempoDefaut, musTimbre: timbreDefaut, musVolume: volumeDefaut,
	}
	i.ensembles = map[string]*ensemble{}
	i.groupes = map[string]*groupesNommes{}
	i.debut = time.Now()
	i.registerBuiltins()
	i.registerOperations()
	i.registerStrings() // MEMBRE / SOUSCHAINE? / DECOUPE / ROGNE / SUBSTITUE / TRANCHE...
	i.registerArrays()  // TABLEAU / FIXEITEM / COPIETABLEAU / EMPILE / DEFILE...
	i.registerWorkspace()
	i.registerScreenExt()
	i.registerFiles()          // SAUVE / RAMENE / CHARGE / SAUVED / CATALOGUE / DETRUIS
	i.registerFileIO()         // OUVRELECTURE / FIXELECTURE / LISLIGNE / FINFICHIER? ... (flux fichier)
	i.registerPrinter()        // COPIE (copie d'ecran PNG numerotee)
	i.registerPlist()          // DONNEPROP / PROP / EFPROP / LISTEPROP (listes de proprietes)
	i.registerDefine()         // DEFINIS / TEXTE (procedures comme donnees)
	i.registerIODevices()      // clavier / souris / manettes (LISCAR/SOURISPOS/MANETTE...)
	i.registerMusic()          // OCTAVE / DUREE / TEMPO / TIMBRE / JOUE
	i.registerIterators()      // POURCHAQUE / APPLIQUE / FILTRE / REDUIS
	i.registerControl2()       // PIEGE / LANCE / TESTE / SIVRAI / SIFAUX
	i.registerBoucles()        // SORS / SUIVANT
	i.registerIntervalles()    // INTERVALLE / TROUVE
	i.registerPlages()         // REUNIONPLAGES / INTERPLAGES / OTEPLAGES...
	i.registerEnsembles()      // AJOUTEENSEMBLE / DANSENSEMBLE? / ENSEMBLE...
	i.registerCombinaisons()   // PAIRES / PRODUITCARTESIEN
	i.registerTemps()          // MILLISECONDES / CHRONOMETRE / TEXTEDUREE / HEURE / DATE
	i.registerVecteurs()       // VSOMME / VDIFF / VFOIS
	i.registerAlgorithmes()    // DISTANCEEDITION / PREMIERVRAI
	i.registerGraphes()        // COMPOSANTES / TRITOPOLOGIQUE / TOUTESDISTANCES / ARBRECOUVRANT
	i.registerGroupes()        // REUNIS / MEMEGROUPE? / GROUPE / GROUPES / NBGROUPES...
	i.registerFractions()      // FRACTION / CALCULEXACT / VERSFRACTION...
	i.registerSysteme()        // RESOUSSYSTEME
	i.registerHardwareCompat() // peripheriques d'origine en no-op
	i.registerLang()           // FRANCAIS / ENGLISH
	i.registerMultiTurtle()    // FIXETORTUE / TORTUE / NBTORTUES / DEMANDE / DISTORTUE
	i.registerSprites()        // DEFSPRITE (formes 16x16 redefinissables)
	i.registerAnimate()        // ANIME / STOPANIME / CADENCE (animation automatique)
	i.registerCalcul()         // DEVELOPPE / FACTORISE / RESOUS (calcul litteral)
	i.registerData()           // LISFICHIER / ENTIERS (donnees deja decoupees)
	i.registerIntOps()         // PGCD / PPCM / ETBIT / OUBIT / NONBIT / DECALE
	i.registerCollections()    // REGROUPE / FREQUENCES / MEMORISE / VIDEMEMO
	i.registerGrids()          // VOISINS / VOISINAGE / ACCESSIBLES / NOTEDISTANCES / CHEMIN...
	i.registerEnglishAliases() // alias anglais (lus depuis helpData)
	i.registerXLogoAliases()   // alias XLogo (noms longs francophones) ; n'ecrase rien
	i.registerFMSLogoAliases() // alias FMSLogo (noms anglais Windows) ; n'ecrase rien

	return i
}

func (i *Interp) register(p *primitive, names ...string) {
	for _, n := range names {
		i.prims[strings.ToUpper(n)] = p
	}
}

// lit puis execute une source Logo complete
func (i *Interp) RunString(src string) (err error) {
	// seul le programme racine arme la detection d'interruption : un CHARGE/ED imbrique
	// ne doit pas effacer un Ctrl+C demande juste avant
	if i.runDepth == 0 {
		i.brk.Store(false)
	}
	i.runDepth++
	// un texte execute (RAMENE, ED) n'est pas dans la boucle qui l'a lance
	defer i.sansBoucle()()
	// filet de securite : une primitive ne devrait jamais paniquer, mais si ca arrive
	// (entree pathologique...) on transforme la panique en erreur Logo au lieu de tuer
	// toute l'appli. la panique a saute les depilements en cours : on remet les piles
	// a leur hauteur d'entree, a chaque niveau (un CHARGE/ED imbrique qui rattrape la
	// panique rend une erreur ordinaire, le niveau du dessus ne nettoierait rien)
	nFrames, nRep, depth := len(i.frames), len(i.repStack), i.evalDepth
	defer func() {
		i.runDepth--
		if r := recover(); r != nil {
			if len(i.frames) > nFrames {
				i.frames = i.frames[:nFrames]
			}
			if len(i.repStack) > nRep {
				i.repStack = i.repStack[:nRep]
			}
			i.evalDepth = depth
			if i.runDepth == 0 {
				i.testSet = false
			}
			err = fmt.Errorf("ERREUR INTERNE : %v", r)
		}
	}()
	data, err := Read(src)
	if err != nil {
		return err
	}
	err = i.runSeq(data)
	if c, ok := err.(*ctrl); ok {
		// LOGO et RAZ arretent TOUT le programme : dans un texte imbrique (RAMENE,
		// ED) le signal continue de remonter. les autres signaux s'arretent ici
		if c.kind == ctlLogo && i.runDepth > 1 {
			return err
		}
		if c.kind == ctlSors || c.kind == ctlSuivant { // ne devrait pas arriver
			return horsBoucle(c.kind)
		}
		return nil // tout en haut, les signaux de controle sont avales
	}
	return err
}

// plafond d'imbrication de l'evaluateur. les appels de procs sont deja bornes par
// maxCallDepth, mais une liste qui s'execute elle-meme (DONNE "L [ EXEC :L ]
// EXEC :L) recurse en Go sans empiler de contexte : sans ce garde-fou, la pile
// Go finirait par deborder et emporter tout le programme, sans rattrapage possible
const maxEvalDepth = 40000

// descend d'un cran dans l'evaluateur ; erreur PLUS DE PLACE au-dela du plafond
func (i *Interp) enterEval() error {
	if i.evalDepth >= maxEvalDepth {
		return errPlusDePlace
	}
	i.evalDepth++
	return nil
}

// execute une suite d'instructions sans recursion terminale (tout appel de proc
// empile un contexte). cas general : programme, corps de boucle, EXEC...
func (i *Interp) runSeq(data []Datum) error {
	if err := i.enterEval(); err != nil {
		return err
	}
	defer func() { i.evalDepth-- }()
	return (&eval{i: i, data: data}).exec()
}

// comme runSeq mais si tail est vrai, la derniere instruction est terminale (son
// resultat devient celui de la proc englobante). pour le corps des procs et les
// branches terminales de SI, pour que callProc deroule la TCO
func (i *Interp) runSeqTail(data []Datum, tail bool) error {
	if err := i.enterEval(); err != nil {
		return err
	}
	defer func() { i.evalDepth-- }()
	return (&eval{i: i, data: data, tailOK: tail}).exec()
}

// deroule les instructions du curseur jusqu'au bout
func (e *eval) exec() error {
	for e.pos < len(e.data) {
		if e.i.brk.Load() { // point de controle d'interruption (PAUSE)
			return ErrInterrompu
		}
		if err := e.statement(); err != nil {
			return err
		}
	}
	return nil
}

// variables : on cherche dans les contextes locaux, puis dans les globales

func (i *Interp) lookupVar(name string) (Value, bool) {
	name = strings.ToUpper(name)
	for k := len(i.frames) - 1; k >= 0; k-- {
		if v, ok := i.frames[k][name]; ok {
			return v, true
		}
	}
	v, ok := i.vars[name]
	return v, ok
}

func (i *Interp) setVar(name string, v Value) {
	name = strings.ToUpper(name)
	for k := len(i.frames) - 1; k >= 0; k-- {
		if _, ok := i.frames[k][name]; ok {
			i.frames[k][name] = v
			return
		}
	}
	i.vars[name] = v // cree ou met a jour une globale
}

// DONNE [noms] valeurs : chaque valeur dans la variable de meme rang. les noms
// sont tous verifies avant la premiere affectation
func (i *Interp) setVars(names, vals Value) error {
	items, ok := seqValues(vals)
	if !ok {
		return nAimePas(vals)
	}
	if len(items) != len(names.List) {
		return fmt.Errorf("DONNE VEUT AUTANT DE NOMS QUE DE VALEURS")
	}
	keys := make([]string, len(names.List))
	for k, d := range names.List {
		v, err := datumToValue(d)
		if err != nil {
			return err
		}
		if keys[k], err = toWord(v); err != nil || keys[k] == "" {
			return nAimePas(names)
		}
	}
	for k, name := range keys {
		i.setVar(name, items[k])
	}
	return nil
}

// le backend sait-il remettre l'affichage dans l'etat de demarrage ? (cherche sur
// i.Out ; absent sans ecran)
type displayResetter interface {
	ResetScreen()
}

// RAZ : remet l'interpreteur et l'affichage a neuf. procedures et variables
// effacees, parametres par defaut, ecran reinitialise. les piles (contextes locaux,
// compteurs de REPETE) ne sont PAS videes ici : des boucles et des procedures sont
// peut-etre encore en cours et les depileront en sortant (RAZ rend la main tout en
// haut, cf la primitive)
func (i *Interp) resetAll() {
	if err := i.closeAllFiles(); err != nil { // referme les fichiers ouverts
		fmt.Fprintln(i.Out, "fermeture fichiers:", err)
	}
	i.eolCRLF = false // FIXEFINLIGNE revient a son defaut LF
	i.procs = map[string]*userProc{}
	i.vars = map[string]Value{}
	i.plists = map[string]*propList{}
	i.memos = map[string]map[string]memoEntry{}
	i.ensembles = map[string]*ensemble{}
	i.groupes = map[string]*groupesNommes{}
	i.ensElements, i.ensOctets = 0, 0
	i.explores = 0
	i.exact = false
	i.dropBufs()
	i.spriteDefs = nil // RAZ efface aussi les sprites definis (VE les conserve)
	i.testSet, i.testResult = false, false
	i.edBuf = ""
	i.musOctave, i.musDuree, i.musTempo, i.musTimbre, i.musVolume = octaveDefaut, dureeDefaut, tempoDefaut, timbreDefaut, volumeDefaut
	i.setLang("FR")
	i.Turtle.Reset()                       // tortue recentree + graphique efface + fond bleu
	i.Turtle.SetFPS(turtle.AnimDefaultFPS) // VE garde la cadence, RAZ revient a celle du demarrage
	if r, ok := i.Out.(displayResetter); ok {
		r.ResetScreen() // texte (banniere), champ cache, couleurs par defaut
	}
	// RAZ repasse en mode texte : Reset() a "active" la tortue mais l'ecran est
	// masque. on remet le drapeau a faux pour que la prochaine primitive graphique
	// (MT, AV...) rouvre bien le champ
	i.Turtle.ResetGraphicsShown()
}

// LOCAL : cree une variable locale dans le contexte courant (la proc en cours).
// tout en haut, ca cree une globale
func (i *Interp) declareLocal(name string) {
	name = strings.ToUpper(name)
	if n := len(i.frames); n > 0 {
		i.frames[n-1][name] = WordValue("")
	} else {
		i.vars[name] = WordValue("")
	}
}

// curseur d'evaluation sur un flux de Datum
type eval struct {
	i        *Interp
	data     []Datum
	pos      int
	group    bool // groupe ( ... ) : la tete peut avoir une arite variable
	tailOK   bool // la derniere instruction de la suite est en position terminale
	headTail bool // la tete courante est candidate a la TCO (lu par les formes speciales)
}

func (e *eval) atEnd() bool { return e.pos >= len(e.data) }

func (e *eval) next() Datum {
	d := e.data[e.pos]
	e.pos++
	return d
}

// execute une instruction : un symbole (commande) + ses arguments. une operation
// laissee seule (qui rend une valeur) declenche "QUE FAIRE DE"
func (e *eval) statement() error {
	d := e.data[e.pos]
	// un groupe tape seul, ex (AV 50 TD 90), est execute. group=true pour que la
	// tete variadique marche, ex (ECRIS a b c) ; sans effet sinon
	if d.Kind == DGroup && startsWithCommand(e.i, d.List) {
		e.pos++
		_, err := e.i.evalCode(d.List, true)
		return err
	}
	if d.Kind != DSymbol {
		return fmt.Errorf("QUE FAIRE DE %s", d.String())
	}
	e.pos++
	// la tete est candidate a la TCO si la suite l'autorise ; invoke0 confirmera
	// (seulement si plus rien ne suit l'appel)
	v, err := e.invoke(d.Text, e.tailOK)
	if err != nil {
		return err
	}
	if v.HasValue() {
		return fmt.Errorf("QUE FAIRE DE %s", v.String())
	}
	return nil
}

// appelle une primitive ou une proc ; colle le nom sur un badData pour faire
// "<PRIMITIVE> N'AIME PAS <objet>"
func (e *eval) invoke(name string, tail bool) (Value, error) {
	up := strings.ToUpper(name)
	v, err := e.invoke0(up, tail)
	if err != nil {
		var bd *badData
		if errors.As(err, &bd) {
			obj := bd.obj
			if bd.val != nil && e.i.Lang() == "EN" {
				obj = apercuLangue(*bd.val, true)
			}
			return Value{}, avecFormes(up, fmt.Errorf("%s N'AIME PAS %s", up, obj))
		}
		if erreurDeDonnees(up, err) {
			return Value{}, avecFormes(up, err)
		}
	}
	return v, err
}

// appelle une primitive ou une proc nommee (up deja en majuscules). tail = cet
// appel pourrait etre terminal : si la cible est une proc utilisateur et que rien
// ne suit ses arguments, on renvoie un tailCall (deroule par callProc) plutot que
// d'empiler un appel
func (e *eval) invoke0(up string, tail bool) (Value, error) {
	// le drapeau "groupe" ne vaut que pour cet appel (la tete) ; les arguments
	// suivants se lisent en nombre fixe
	group := e.group
	e.group = false
	if p := e.i.prims[up]; p != nil {
		if p.special != nil {
			e.headTail = tail // lu par formeSi / formeRends
			return p.special(e)
		}
		if p.variadic && group { // arite variable ( OP a b c ... )
			args, err := e.readAllArgs(up)
			if err != nil {
				return Value{}, err
			}
			if len(args) < p.minArgs {
				return Value{}, fmt.Errorf("PAS ASSEZ DE DONNEES POUR %s", up)
			}
			if p.maxArgs > 0 && len(args) > p.maxArgs {
				return Value{}, fmt.Errorf("TROP DE DONNEES POUR %s", up)
			}
			return p.fn(e.i, args)
		}
		if p.listeSeule && p.arity > 1 {
			first, err := e.readArgs(up, 1)
			if err != nil {
				return Value{}, err
			}
			if k := first[0].Kind; k == KList || k == KArray {
				return p.fn(e.i, first)
			}
			rest, err := e.readArgs(up, p.arity-1)
			if err != nil {
				return Value{}, err
			}
			return p.fn(e.i, append(first, rest...))
		}
		args, err := e.readArgs(up, p.arity)
		if err != nil {
			return Value{}, err
		}
		return p.fn(e.i, args)
	}
	if proc := e.i.procs[up]; proc != nil {
		args, err := e.readArgs(up, len(proc.params))
		if err != nil {
			return Value{}, err
		}
		// position terminale : tete d'instruction et plus rien apres les arguments
		if tail && e.atEnd() {
			return Value{}, &tailCall{proc: proc, args: args}
		}
		return e.i.callProc(proc, args)
	}
	return Value{}, fmt.Errorf("COMMENT FAIRE %s", up)
}

// lit tous les arguments restants : ( OP a b c ... ) gobe tout le contenu du groupe
func (e *eval) readAllArgs(name string) ([]Value, error) {
	var args []Value
	for !e.atEnd() {
		v, err := e.expr(0)
		if err != nil {
			return nil, err
		}
		if !v.HasValue() {
			return nil, fmt.Errorf("PAS ASSEZ DE DONNEES POUR %s", name)
		}
		args = append(args, v)
	}
	return args, nil
}

// lit n arguments, chacun une expression qui rend un objet Logo
func (e *eval) readArgs(name string, n int) ([]Value, error) {
	args := make([]Value, n)
	for k := 0; k < n; k++ {
		if e.atEnd() {
			return nil, fmt.Errorf("PAS ASSEZ DE DONNEES POUR %s", name)
		}
		v, err := e.expr(0)
		if err != nil {
			return nil, err
		}
		if !v.HasValue() {
			return nil, fmt.Errorf("PAS ASSEZ DE DONNEES POUR %s", name)
		}
		args[k] = v
	}
	return args, nil
}

// plafond de recursion des procedures. au-dela on rend "PLUS DE PLACE", plutot
// que de laisser Go faire deborder la pile et mourir sans un mot
const maxCallDepth = 5000

// execute une proc utilisateur, parametres ranges en variables locales.
// trampoline : un appel terminal (tailCall) ne reempile pas d'appel Go ; on
// remplace proc/args et on reboucle sur place. la TCO tourne donc a pile constante
//
// la portee des variables est dynamique : la procedure appelee voit les variables
// locales de celle qui l'appelle. un appel terminal ne doit donc pas faire
// disparaitre le contexte qu'il quitte. ses liaisons que l'appelee ne redefinit pas
// sont versees dans un contexte "heritage" unique, garde juste sous le contexte
// courant : la recherche d'une variable donne le meme resultat que si tous les
// contextes de la chaine etaient restes empiles, et la pile ne grossit pas (au
// plus une entree par nom de variable distinct)
func (i *Interp) callProc(proc *userProc, args []Value) (Value, error) {
	defer i.sansBoucle()() // SORS ne traverse pas un appel de procedure
	// le trampoline aplatit la chaine d'appels terminaux ; on retient le dernier
	// appel "commande" et le dernier "RENDS" pour rejouer, sur la valeur finale, le
	// controle de type qu'aurait fait l'execution sans TCO :
	//   - une commande terminale ne doit PAS remonter de valeur (QUE FAIRE DE)
	//   - un RENDS <proc> terminal DOIT en remonter une (PAS ASSEZ DE DONNEES)
	var needNone, needValue bool
	var noneCaller, valueCaller string
	base := len(i.frames)          // hauteur de pile a l'entree, retablie en sortant
	var inherited map[string]Value // liaisons des appelants terminaux (nil tant qu'inutile)
	for {
		if len(i.frames) >= maxCallDepth {
			i.frames = i.frames[:base]
			return Value{}, errPlusDePlace
		}
		frame := make(map[string]Value, len(proc.params))
		for k, p := range proc.params {
			frame[p] = args[k]
		}
		i.frames = append(i.frames, frame)
		err := i.runSeqTail(proc.body, true)

		if tc, ok := err.(*tailCall); ok {
			// proc vient de faire un appel terminal : on note ce qu'il exige de la
			// valeur finale, puis on reboucle sur la cible (arguments deja evalues
			// dans le contexte qu'on quitte)
			if tc.output {
				needValue, valueCaller = true, proc.name
			} else {
				needNone, noneCaller = true, proc.name
			}
			// ce que la cible ne redefinit pas reste visible d'elle : heritage. un
			// nom qu'elle prend en parametre serait masque de toute facon
			for name, v := range frame {
				if !hasParam(tc.proc, name) {
					if inherited == nil {
						inherited = map[string]Value{}
					}
					inherited[name] = v
				}
			}
			i.frames = i.frames[:base]
			if inherited != nil {
				i.frames = append(i.frames, inherited)
			}
			proc, args = tc.proc, tc.args
			continue
		}
		i.frames = i.frames[:base]
		v, ferr := i.finishProc(proc, err)
		if ferr != nil {
			return v, ferr
		}
		if v.HasValue() && needNone {
			return Value{}, &procErr{inner: fmt.Errorf("QUE FAIRE DE %s", v.String()), proc: noneCaller}
		}
		if !v.HasValue() && needValue {
			return Value{}, &procErr{inner: fmt.Errorf("PAS ASSEZ DE DONNEES POUR RENDS"), proc: valueCaller}
		}
		return v, nil
	}
}

// name est-il un parametre de proc ? (liste courte : un parcours suffit)
func hasParam(proc *userProc, name string) bool {
	for _, p := range proc.params {
		if p == name {
			return true
		}
	}
	return false
}

// traduit le resultat d'un corps de proc (signal de controle ou erreur) en valeur
// de retour pour callProc
func (i *Interp) finishProc(proc *userProc, err error) (Value, error) {
	if c, ok := err.(*ctrl); ok {
		switch c.kind {
		case ctlStop:
			return None, nil
		case ctlOutput:
			return c.val, nil
		case ctlLogo:
			return None, c // on laisse remonter jusqu'en haut
		case ctlSors, ctlSuivant: // ne devrait pas arriver (cf sansBoucle)
			return Value{}, &procErr{inner: horsBoucle(c.kind), proc: proc.name}
		}
	}
	if err != nil {
		// rattache l'erreur a cette proc ("... DANS nom"), sauf interruption, QUITTE
		// ou erreur deja rattachee plus bas (on garde la proc la plus interne)
		if errors.Is(err, ErrInterrompu) || errors.Is(err, ErrQuitter) || errors.Is(err, errPlusDePlace) {
			return Value{}, err
		}
		// un LANCE traverse les procedures tel quel jusqu'a son PIEGE : emballe dans
		// un "DANS nom", le piege de meme etiquette ne le reconnaitrait plus
		if _, ok := err.(*throwSignal); ok {
			return Value{}, err
		}
		if _, ok := err.(*procErr); ok {
			return Value{}, err
		}
		return Value{}, &procErr{inner: err, proc: proc.name}
	}
	return None, nil
}

// priorite d'un operateur infixe (0 = pas un operateur)
func precedence(op string) int {
	switch op {
	case "=", "<", ">", "<=", ">=", "<>":
		return 1
	case "+", "-":
		return 2
	case "*", "/":
		return 3
	}
	return 0
}

// evalue une expression a operateurs infixes (du moins au plus prioritaire)
func (e *eval) expr(minPrec int) (Value, error) {
	left, err := e.primary()
	if err != nil {
		return Value{}, err
	}
	return e.exprFrom(left, minPrec)
}

// continue une expression infixe a partir d'un terme de gauche deja evalue. ca
// laisse RENDS reperer un appel terminal avant d'enchainer un eventuel operateur,
// sans reevaluer le terme
func (e *eval) exprFrom(left Value, minPrec int) (Value, error) {
	for !e.atEnd() {
		d := e.data[e.pos]
		if d.Kind != DOp || d.Unary {
			break // un '-' unaire n'est jamais un operateur binaire ici
		}
		prec := precedence(d.Text)
		if prec == 0 || prec < minPrec {
			break
		}
		e.pos++
		right, err := e.expr(prec + 1)
		if err != nil {
			return Value{}, err
		}
		left, err = applyOpMode(d.Text, left, right, e.i.exact)
		if err != nil {
			var bd *badData // l'operateur, pas la primitive qui l'entoure
			if errors.As(err, &bd) {
				obj := bd.obj
				if bd.val != nil && e.i.Lang() == "EN" {
					obj = apercuLangue(*bd.val, true)
				}
				return Value{}, fmt.Errorf("%s N'AIME PAS %s", d.Text, obj)
			}
			return Value{}, err
		}
	}
	return left, nil
}

// evalue un terme : valeur directe, variable, liste, parenthese, moins unaire, ou
// appel d'operation. chaque terme compte dans la profondeur de l'evaluateur : une
// chaine d'operations prefixes (MOINS MOINS MOINS ... 1) ou de signes recurse ici
// sans passer par runSeq, et finirait par faire deborder la pile Go
func (e *eval) primary() (Value, error) {
	in := e.i
	if in.evalDepth >= maxEvalDepth {
		return Value{}, errPlusDePlace
	}
	in.evalDepth++
	v, err := e.primary0()
	in.evalDepth--
	return v, err
}

func (e *eval) primary0() (Value, error) {
	if e.atEnd() {
		return Value{}, fmt.Errorf("OBJET MANQUANT")
	}
	d := e.next()
	switch d.Kind {
	case DNumber:
		if d.Big != nil {
			return IntValue(d.Big), nil
		}
		if d.Rat != nil {
			return Value{Kind: KRat, Rat: d.Rat}, nil
		}
		return NumberValue(d.Num), nil
	case DWord:
		return WordValue(d.Text), nil
	case DBool:
		return BoolValue(d.Text == "VRAI"), nil
	case DVarRef:
		v, ok := e.i.lookupVar(d.Text)
		if !ok {
			return Value{}, fmt.Errorf("PAS DE CHOSE DONNEE A %s", strings.ToUpper(d.Text))
		}
		return v, nil
	case DList:
		return ListValue(d.List), nil
	case DArray:
		// tableau litteral { ... } : construit une valeur tableau (fraiche)
		return datumToValue(d)
	case DGroup:
		// (prim-commande ...) en position de valeur : traite comme une liste ;
		// sinon on evalue et on rend la valeur
		if startsWithPrimCommand(e.i, d.List) {
			return ListValue(d.List), nil
		}
		return e.i.evalGroupValue(d.List)
	case DOp:
		if d.Text == "-" { // moins unaire
			v, err := e.primary()
			if err != nil {
				return Value{}, err
			}
			if b, ok := asIntOperand(v); ok { // -:A reste exact si A est entier
				return intResult(new(big.Int).Neg(b)), nil
			}
			if estFraction(v) {
				r, _ := asRatOperand(v)
				return ratResult(new(big.Rat).Neg(r)), nil
			}
			n, err := toNumber(v)
			if err != nil {
				return Value{}, err
			}
			return NumberValue(-n), nil
		}
		return Value{}, fmt.Errorf("OPERATEUR INATTENDU %s", d.Text)
	case DSymbol:
		// appel en position de valeur : le resultat va etre reutilise (operateur,
		// argument...), donc jamais terminal ici (RENDS gere son cas a part)
		return e.invoke(d.Text, false)
	}
	return Value{}, fmt.Errorf("OBJET INATTENDU")
}

// name designe-t-il une operation (qui rend une valeur) ? les procs utilisateur
// comptent comme des commandes par defaut
func (i *Interp) isOperationName(name string) bool {
	if p := i.prims[strings.ToUpper(name)]; p != nil {
		return p.reporter
	}
	return false
}

// startsWithPrimCommand : data[0] est une primitive-commande (pas une operation).
// startsWithCommand juste apres : commande, primitive ou proc utilisateur
func startsWithPrimCommand(i *Interp, data []Datum) bool {
	if len(data) == 0 {
		return false
	}
	d := data[0]
	if d.Kind != DSymbol {
		return false
	}
	p := i.prims[strings.ToUpper(d.Text)]
	return p != nil && !p.reporter
}

func startsWithCommand(i *Interp, data []Datum) bool {
	if len(data) == 0 {
		return false
	}
	d := data[0]
	if d.Kind != DSymbol {
		return false // nombre, mot, :var, liste, operateur => expression
	}
	return !i.isOperationName(d.Text)
}

// evalue ( ... ) en position de valeur : la tete recoit tous les arguments, les
// eventuelles commandes qui suivent sont executees. jamais traite comme une liste
func (i *Interp) evalGroupValue(data []Datum) (Value, error) {
	if len(data) == 0 {
		return None, nil
	}
	ev := &eval{i: i, data: data, group: true}
	v, err := ev.expr(0)
	if err != nil {
		return Value{}, err
	}
	for !ev.atEnd() { // eventuelles commandes apres l'operation
		if err := ev.statement(); err != nil {
			return Value{}, err
		}
	}
	return v, nil
}

// execute data : si ca commence par une operation ou une valeur, on evalue et on
// rend le resultat ; sinon on execute une suite d'instructions et on rend None
// evalCodeValeur : comme evalCode, mais la derniere instruction peut etre une
// operation quelconque, proc utilisateur comprise (EXECRESULTAT, CHRONOMETRE).
// une valeur suivie d'autres instructions reste une erreur
func (i *Interp) evalCodeValeur(data []Datum) (Value, error) {
	if len(data) == 0 {
		return None, nil
	}
	if err := i.enterEval(); err != nil {
		return Value{}, err
	}
	defer func() { i.evalDepth-- }()
	ev := &eval{i: i, data: data}
	v := None
	for !ev.atEnd() {
		if i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		if v.HasValue() {
			return Value{}, fmt.Errorf("QUE FAIRE DE %s", v.String())
		}
		d := data[ev.pos]
		if startsWithPrimCommand(i, data[ev.pos:]) || d.Kind == DGroup && startsWithPrimCommand(i, d.List) {
			if err := ev.statement(); err != nil {
				return Value{}, err
			}
			continue
		}
		var err error
		if v, err = ev.expr(0); err != nil {
			return Value{}, err
		}
	}
	return v, nil
}

func (i *Interp) evalCode(data []Datum, group bool) (Value, error) {
	if len(data) == 0 {
		return None, nil
	}
	if err := i.enterEval(); err != nil {
		return Value{}, err
	}
	defer func() { i.evalDepth-- }()
	ev := &eval{i: i, data: data, group: group}
	if startsWithCommand(i, data) {
		for !ev.atEnd() {
			if i.brk.Load() { // meme point de controle que exec()
				return Value{}, ErrInterrompu
			}
			if err := ev.statement(); err != nil {
				return Value{}, err
			}
		}
		return None, nil
	}
	v, err := ev.expr(0)
	if err != nil {
		return Value{}, err
	}
	for !ev.atEnd() { // eventuelles commandes apres l'operation
		if i.brk.Load() {
			return Value{}, ErrInterrompu
		}
		if err := ev.statement(); err != nil {
			return Value{}, err
		}
	}
	return v, nil
}
