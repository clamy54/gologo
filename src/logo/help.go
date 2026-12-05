package logo

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"beroot.com/logo/turtle"
)

// decrit une primitive pour AIDE, bilingue. cle helpData = nom FR,
// `en` = nom EN, *Aliases = noms courts de chaque langue
type helpEntry struct {
	en         string   // nom canonique anglais
	frAliases  []string // alias francais (ex. AV)
	enAliases  []string // alias anglais (ex. FD)
	params     string   // parametres (en FR, traduits a l'affichage EN)
	kind       string   // C = commande, O = operation, P = predicat
	descFr     string
	descEn     string
	exemples   []string // exemples d'utilisation (commandes FR ; traduites en EN a l'affichage)
	exemplesEn []string // exemples EN explicites quand la traduction auto ne convient pas (ex. JOUE)
	palette    bool     // affiche la legende des couleurs 0-15 (commandes de couleur)
}

// noms des 16 couleurs de la palette (memes codes que le tableau `palette` du
// backend de rendu). affiches dans l'aide des commandes de couleur
var paletteFr = [16]string{
	"noir", "rouge", "vert", "jaune", "bleu", "magenta", "cyan", "blanc",
	"gris", "rouge clair", "vert clair", "jaune clair", "bleu clair", "magenta clair", "cyan clair", "orange",
}
var paletteEn = [16]string{
	"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
	"gray", "light red", "light green", "light yellow", "light blue", "light magenta", "light cyan", "orange",
}

// la legende de la palette pour l'aide (4 couleurs par ligne)
func paletteLines(lang string) []string {
	names, title := paletteFr, "Palette des couleurs (codes 0-15) :"
	if lang == "EN" {
		names, title = paletteEn, "Color palette (codes 0-15):"
	}
	out := []string{"", title}
	for i := 0; i < 16; i += 4 {
		row := ""
		for j := i; j < i+4; j++ {
			row += fmt.Sprintf("%2d %-14s", j, names[j])
		}
		out = append(out, "  "+strings.TrimRight(row, " "))
	}
	return out
}

// aide bilingue des primitives (FR d'origine, noms EN derives).
// un test (help_test.go) verifie que ces entrees collent pile aux primitives
var helpData = map[string]helpEntry{
	// tortue : deplacements
	"AVANCE":       {en: "FORWARD", frAliases: []string{"AV"}, enAliases: []string{"FD"}, params: "n", kind: "C", exemples: []string{"AV 100"}, descFr: "Avance la tortue de n pas (max 32767). La 1re décimale est prise en compte.", descEn: "Moves the turtle forward n steps (max 32767). The first decimal is kept."},
	"RECULE":       {en: "BACK", frAliases: []string{"RE"}, enAliases: []string{"BK"}, params: "n", kind: "C", exemples: []string{"RE 50"}, descFr: "Recule la tortue de n pas.", descEn: "Moves the turtle back n steps."},
	"TOURNEDROITE": {en: "RIGHT", frAliases: []string{"TD"}, enAliases: []string{"RT"}, params: "n", kind: "C", exemples: []string{"TD 90"}, descFr: "Tourne à droite (sens horaire) de n degrés. n entre -360 et 360.", descEn: "Turns right (clockwise) by n degrees. n between -360 and 360."},
	"TOURNEGAUCHE": {en: "LEFT", frAliases: []string{"TG"}, enAliases: []string{"LT"}, params: "n", kind: "C", exemples: []string{"TG 45"}, descFr: "Tourne à gauche de n degrés. n entre -360 et 360.", descEn: "Turns left by n degrees. n between -360 and 360."},
	"POS":          {en: "POS", params: "", kind: "O", exemples: []string{"ECRIS POS"}, descFr: "Retourne la position courante [x y].", descEn: "Outputs the current position [x y]."},
	"FPOS":         {en: "SETPOS", params: "liste", kind: "C", exemples: []string{"FPOS [ 50 80 ]"}, descFr: "Déplace la tortue par une suite de points (nombre pair de coordonnées). Ne change pas le cap ; trace si le crayon est baissé.", descEn: "Moves the turtle through a list of points (even number of coordinates). Keeps the heading; draws if the pen is down."},
	"CAP":          {en: "HEADING", params: "", kind: "O", exemples: []string{"ECRIS CAP"}, descFr: "Retourne le cap courant, entre 0 et 359.9 (boussole, Nord = 0 = haut).", descEn: "Outputs the current heading, 0 to 359.9 (compass, North = 0 = up)."},
	"FCAP":         {en: "SETHEADING", enAliases: []string{"SETH"}, params: "n", kind: "C", exemples: []string{"FCAP 90"}, descFr: "Fixe le cap absolu (boussole). n entre -360 et 360.", descEn: "Sets the absolute heading (compass). n between -360 and 360."},
	"VERSCAP":      {en: "TOWARDS", params: "[x y]", kind: "O", exemples: []string{"FCAP VERSCAP [ 100 0 ]"}, descFr: "Retourne le cap (0-360) à prendre pour viser le point [x y] depuis la position de la tortue.", descEn: "Outputs the heading (0-360) to face the point [x y] from the turtle's position."},
	"FXY":          {en: "SETXY", params: "x y", kind: "C", exemples: []string{"FXY 100 50"}, descFr: "Déplace la tortue au point (x, y). Ne change pas le cap ; trace si le crayon est baissé.", descEn: "Moves the turtle to the point (x, y). Keeps the heading; draws if the pen is down."},
	"XCOR":         {en: "XCOR", params: "", kind: "O", exemples: []string{"ECRIS XCOR"}, descFr: "Retourne l'abscisse x de la tortue.", descEn: "Outputs the turtle's x coordinate."},
	"YCOR":         {en: "YCOR", params: "", kind: "O", exemples: []string{"ECRIS YCOR"}, descFr: "Retourne l'ordonnée y de la tortue.", descEn: "Outputs the turtle's y coordinate."},
	"DISTANCE":     {en: "DISTANCE", params: "[x y]", kind: "O", exemples: []string{"ECRIS DISTANCE [ 30 40 ]"}, descFr: "Retourne la distance entre la tortue et le point [x y].", descEn: "Outputs the distance from the turtle to the point [x y]."},
	"CERCLE":       {en: "CIRCLE", params: "r", kind: "C", exemples: []string{"CERCLE 50"}, descFr: "Trace un cercle de rayon r centré sur la tortue : la tortue reste à sa place (au centre), cap inchangé.", descEn: "Draws a circle of radius r centred on the turtle: the turtle stays in place (at the centre), heading unchanged."},
	"ARC":          {en: "ARC", params: "r cap1 cap2", kind: "C", exemples: []string{"ARC 50 0 90"}, descFr: "Trace un arc de cercle de rayon r centré sur la tortue, compris entre les caps boussole cap1 et cap2 (0 = haut, sens horaire). La tortue ne bouge pas.", descEn: "Draws an arc of radius r centred on the turtle, between compass headings cap1 and cap2 (0 = up, clockwise). The turtle does not move."},
	"ORIGINE":      {en: "HOME", params: "", kind: "C", exemples: []string{"ORIGINE"}, descFr: "Ramène la tortue au centre, cap 0, sans changer le crayon.", descEn: "Sends the turtle back to the center, heading 0, without changing the pen."},

	// tortue : le champ
	"CF":         {en: "BACKGROUND", enAliases: []string{"BG"}, params: "", kind: "O", palette: true, exemples: []string{"ECRIS CF"}, descFr: "Retourne le code couleur du fond graphique.", descEn: "Outputs the graphics background color code."},
	"FCFG":       {en: "SETBACKGROUND", enAliases: []string{"SETBG"}, params: "n ou liste", kind: "C", palette: true, exemples: []string{"FCFG 2", "FCFG [ 30 30 60 ]"}, descFr: "Fixe la couleur du fond graphique : code palette 0-15, ou [ rouge vert bleu ] (3 valeurs 0-255).", descEn: "Sets the graphics background color: palette code 0-15, or [ red green blue ] (3 values 0-255)."},
	"FCB":        {en: "SETBORDER", params: "n ou liste", kind: "C", palette: true, exemples: []string{"FCB 7", "FCB [ 80 80 80 ]"}, descFr: "Fixe la couleur du bord de l'écran graphique : code 0-15, ou [ rouge vert bleu ] (0-255).", descEn: "Sets the graphics screen border color: code 0-15, or [ red green blue ] (0-255)."},
	"ECH":        {en: "SCALE", params: "", kind: "O", exemples: []string{"ECRIS ECH"}, descFr: "Retourne les échelles [horizontale verticale] en pourcentage.", descEn: "Outputs the [horizontal vertical] scales, in percent."},
	"FECH":       {en: "SETSCALE", params: "liste", kind: "C", exemples: []string{"FECH [ 50 100 ]"}, descFr: "Fixe les échelles horizontale et verticale (2 nombres de 0 a 200, en %). Étire le tracé de la tortue.", descEn: "Sets the horizontal and vertical scales (2 numbers 0 to 200, in %). Stretches the turtle's drawing."},
	"CT":         {en: "HIDETURTLE", enAliases: []string{"HT"}, params: "", kind: "C", exemples: []string{"CT"}, descFr: "Cache la tortue (le tracé est plus rapide).", descEn: "Hides the turtle (drawing is faster)."},
	"MT":         {en: "SHOWTURTLE", enAliases: []string{"ST"}, params: "", kind: "C", exemples: []string{"MT"}, descFr: "Montre la tortue.", descEn: "Shows the turtle."},
	"VISIBLE?":   {en: "SHOWN?", enAliases: []string{"SHOWNP"}, params: "", kind: "P", exemples: []string{"ECRIS VISIBLE?"}, descFr: "Retourne VRAI si la tortue est visible.", descEn: "Outputs TRUE if the turtle is shown."},
	"SPRITE":     {en: "SPRITE", params: "n", kind: "C", exemples: []string{"SPRITE 1"}, descFr: "Choisit la forme de la tortue active : 0 = triangle (défaut), 1 = tortue détaillée, 2 = voiture, 3 à 255 = formes définies avec DEFSPRITE. Chaque tortue garde sa propre forme.", descEn: "Selects the active turtle's shape: 0 = triangle (default), 1 = detailed turtle, 2 = car, 3 to 255 = shapes defined with DEFSPRITE. Each turtle keeps its own shape."},
	"COLLISION?": {en: "COLLIDE?", enAliases: []string{"COLLIDEP"}, params: "liste", kind: "P", exemples: []string{"ECRIS COLLISION? [ 0 1 ]"}, descFr: "Retourne VRAI si les deux tortues de la liste [ a b ] existent, sont visibles et se chevauchent (boîtes englobantes ajustées à la taille de chaque sprite). Sinon FAUX.", descEn: "Outputs TRUE if the two turtles in the list [ a b ] exist, are visible and overlap (bounding boxes matching each sprite's size). Otherwise FALSE."},
	"DEFSPRITE":  {en: "DEFSPRITE", params: "n liste", kind: "C", exemples: []string{"DEFSPRITE 3 [ .XXXX. XXXXXX XXXXXX .XXXX. ]"}, descFr: "Définit la forme 16×16 numéro n (de 3 à 255), ensuite sélectionnable par SPRITE n. La liste donne jusqu'à 16 lignes de 16 caractères : « . » = vide, tout autre caractère (« X » par exemple) = plein. La forme est dessinée dans la couleur du crayon et pivote avec le cap. Conservée par VE, effacée par RAZ.", descEn: "Defines the 16×16 shape number n (3 to 255), then selectable with SPRITE n. The list gives up to 16 rows of 16 characters: '.' = empty, any other character ('X' for instance) = filled. The shape is drawn in the pen color and rotates with the heading. Kept by CLEARSCREEN, cleared by RESET."},
	"ANIME":      {en: "ANIMATE", params: "id x y vitesse mode", kind: "C", exemples: []string{"ANIME 0 200 100 5 \"PINGPONG"}, descFr: "Déplace automatiquement la tortue id vers le point (x,y), de `vitesse` pas Logo à chaque image, en parallèle du programme. mode est un mot : \"UNEFOIS (va à la cible puis s'arrête), \"BOUCLE (revient au départ et recommence), \"PINGPONG (aller-retour continu). La cadence se règle avec CADENCE. Une commande manuelle (AV, FXY...) sur la tortue arrête son animation.", descEn: "Automatically moves turtle id toward point (x,y), by `speed` Logo steps per frame, in parallel with the program. mode is a word: \"ONCE (go to target then stop), \"LOOP (jump back to start and repeat), \"PINGPONG (continuous back and forth). Frame rate is set with CADENCE. A manual command (FD, SETXY...) on the turtle stops its animation."},
	"STOPANIME":  {en: "STOPANIMATE", params: "id", kind: "C", exemples: []string{"STOPANIME 1", "( STOPANIME )"}, descFr: "Arrête l'animation (ANIME) de la tortue id. Entre parenthèses et sans argument, (STOPANIME) arrête toutes les animations. Ctrl+C arrête aussi les animations.", descEn: "Stops the animation (ANIMATE) of turtle id. In parentheses with no argument, (STOPANIMATE) stops all animations. Ctrl+C also stops animations."},
	"CADENCE":    {en: "SETFPS", params: "n", kind: "C", exemples: []string{"CADENCE 60"}, descFr: "Fixe la cadence du moteur d'animation à n images par seconde (1 à 240, défaut 30). La vitesse d'un ANIME (pas par image) est indépendante de la cadence.", descEn: "Sets the animation engine's frame rate to n frames per second (1 to 240, default 30). An ANIMATE's speed (steps per frame) is independent of the frame rate."},
	"VE":         {en: "CLEARSCREEN", frAliases: []string{"INIT"}, enAliases: []string{"CS", "CLS"}, params: "", kind: "C", exemples: []string{"VE"}, descFr: "Vide l'écran : réinitialise le graphique et l'état de la tortue (centre, cap 0, crayon cyan baissé, fond bleu, champ CLOS) et ne garde qu'une seule tortue, la n°0. INIT est un alias (nom XLogo).", descEn: "Clears the screen: resets the graphics and the turtle state (center, heading 0, pen down cyan, blue background, FENCE field) and keeps a single turtle, number 0. INIT is an alias (XLogo name)."},
	"NETTOIE":    {en: "CLEAN", params: "", kind: "C", exemples: []string{"NETTOIE"}, descFr: "Efface le champ sans changer l'état de la tortue ni du crayon.", descEn: "Clears the field without changing the turtle or pen state."},
	"CLOS":       {en: "FENCE", params: "", kind: "C", exemples: []string{"CLOS"}, descFr: "Champ borné : la tortue refuse de sortir de l'écran (mode par défaut).", descEn: "Bounded field: the turtle refuses to leave the screen (default mode)."},
	"ENR":        {en: "WRAP", params: "", kind: "C", exemples: []string{"ENR"}, descFr: "Champ enroulé : la tortue réapparaît au bord opposé (tore).", descEn: "Wrapped field: the turtle reappears on the opposite edge (torus)."},
	"FEN":        {en: "WINDOW", params: "", kind: "C", exemples: []string{"FEN"}, descFr: "Champ fenêtre : l'espace est étendu au-delà de l'écran visible.", descEn: "Window field: space extends beyond the visible screen."},
	"POINT":      {en: "DOT", params: "liste", kind: "C", exemples: []string{"POINT [ 0 0 50 50 ]"}, descFr: "Allume une suite de points (couleur du crayon) sans bouger la tortue.", descEn: "Lights a list of points (pen color) without moving the turtle."},

	// tortue : plusieurs tortues
	"FIXETORTUE": {en: "SETTURTLE", params: "n", kind: "C", exemples: []string{"FIXETORTUE 1"}, descFr: "Choisit la tortue active n (créée si besoin, numéros de 0 à 1023). Les commandes suivantes (AV, TD, FCC...) agissent sur elle. Le fond, l'échelle et le mode de champ restent communs à toutes les tortues.", descEn: "Selects the active turtle n (created if needed, numbers 0 to 1023). Subsequent commands (FD, RT, SETPC...) act on it. Background, scale and field mode stay shared by all turtles."},
	"TORTUE":     {en: "TURTLE", params: "", kind: "O", exemples: []string{"ECRIS TORTUE"}, descFr: "Retourne le numéro de la tortue active.", descEn: "Outputs the active turtle number."},
	"NBTORTUES":  {en: "TURTLES", params: "", kind: "O", exemples: []string{"ECRIS NBTORTUES"}, descFr: "Retourne le nombre de tortues existantes.", descEn: "Outputs the number of existing turtles."},
	"DEMANDE":    {en: "ASK", params: "n liste", kind: "C", exemples: []string{"DEMANDE 1 [ AV 50 ]", "DEMANDE [ 0 1 ] [ TD 90 ]"}, descFr: "Exécute liste sur la tortue n (ou sur chaque tortue d'une liste de numéros) puis revient à la tortue active précédente.", descEn: "Runs list on turtle n (or on each turtle of a list of numbers) then returns to the previously active turtle."},
	"DISTORTUE":  {en: "CLEARTURTLES", params: "", kind: "C", exemples: []string{"DISTORTUE"}, descFr: "Supprime toutes les tortues sauf la première (n°0) et la sélectionne.", descEn: "Removes all turtles except the first one (#0) and selects it."},

	// tortue : le crayon
	"BC":               {en: "PENDOWN", enAliases: []string{"PD"}, params: "", kind: "C", exemples: []string{"BC"}, descFr: "Baisse le crayon : la tortue trace en se déplaçant.", descEn: "Pen down: the turtle draws as it moves."},
	"LC":               {en: "PENUP", enAliases: []string{"PU"}, params: "", kind: "C", exemples: []string{"LC"}, descFr: "Lève le crayon : la tortue ne trace plus.", descEn: "Pen up: the turtle no longer draws."},
	"BC?":              {en: "PENDOWN?", enAliases: []string{"PENDOWNP"}, params: "", kind: "P", exemples: []string{"ECRIS BC?"}, descFr: "Retourne VRAI si le crayon est baissé.", descEn: "Outputs TRUE if the pen is down."},
	"CC":               {en: "PENCOLOR", enAliases: []string{"PC"}, params: "", kind: "O", palette: true, exemples: []string{"ECRIS CC"}, descFr: "Retourne le code couleur du crayon.", descEn: "Outputs the pen color code."},
	"FCC":              {en: "SETPENCOLOR", enAliases: []string{"SETPC"}, params: "n ou liste", kind: "C", palette: true, exemples: []string{"FCC 1", "FCC [ 255 128 0 ]"}, descFr: "Fixe la couleur du crayon : soit un code palette 0-15 (un code négatif gomme), soit [ rouge vert bleu ] avec 3 valeurs 0-255 pour une couleur libre.", descEn: "Sets the pen color: either a palette code 0-15 (a negative code erases), or [ red green blue ] with 3 values 0-255 for a free color."},
	"FIXETAILLECRAYON": {en: "SETPENSIZE", params: "n", kind: "C", exemples: []string{"FIXETAILLECRAYON 4"}, descFr: "Fixe l'épaisseur du trait en pixels (minimum 1 ; défaut 2).", descEn: "Sets the pen width in pixels (minimum 1; default 2)."},
	"REMPLIS":          {en: "FILL", params: "", kind: "C", exemples: []string{"REMPLIS"}, descFr: "Remplit la zone fermée qui contient la tortue. Couleur : celle fixée par FCR (couleur de remplissage) si elle l'a été, sinon la couleur du crayon.", descEn: "Fills the enclosed area that contains the turtle. Color: the one set by SETFLOODCOLOR if any, otherwise the pen color."},
	"FCR":              {en: "SETFLOODCOLOR", enAliases: []string{"SETFC"}, params: "n ou liste", kind: "C", palette: true, exemples: []string{"FCR 1", "FCR [ 255 128 0 ]"}, descFr: "Fixe la couleur de remplissage utilisée par REMPLIS, distincte de la couleur du crayon : code palette 0-15, ou [ rouge vert bleu ] (3 valeurs 0-255). Tant qu'elle n'est pas fixée, REMPLIS prend la couleur du crayon. (Compat FMSLogo : FILL se base sur cette couleur.)", descEn: "Sets the flood color used by FILL, separate from the pen color: palette code 0-15, or [ red green blue ] (3 values 0-255). Until it is set, FILL uses the pen color. (FMSLogo compatibility: FILL is based on this color.)"},
	"CR":               {en: "FLOODCOLOR", params: "", kind: "O", palette: true, exemples: []string{"ECRIS CR"}, descFr: "Retourne le code de la couleur de remplissage (FCR). Si elle n'a pas été fixée, retourne la couleur du crayon (couleur effective de REMPLIS).", descEn: "Outputs the flood color code (SETFLOODCOLOR). If it has not been set, outputs the pen color (the effective FILL color)."},
	"ETIQUETTE":        {en: "LABEL", params: "obj", kind: "C", exemples: []string{"ETIQUETTE \"BONJOUR"}, descFr: "Écrit obj dans le champ graphique, à la position de la tortue (couleur du crayon).", descEn: "Writes obj in the graphics field at the turtle's position (pen color)."},

	// mots et listes : examiner
	"EGAL?":   {en: "EQUAL?", enAliases: []string{"EQUALP"}, params: "obj1 obj2", kind: "P", exemples: []string{"ECRIS EGAL? 2 2", "ECRIS 3 = 3", "ECRIS \"A <> \"B", "ECRIS ( MINUSCULE \"A ) <> \"A"}, descFr: "Retourne VRAI si obj1 et obj2 sont égaux. Opérateurs infixes : = (égal) et <> (différent, le contraire de =). Mots, nombres et listes se comparent ; les nombres par leur valeur (7 = 7.0 rend VRAI). La comparaison de mots ignore la casse (EGAL? \"a \"A rend VRAI, \"a <> \"A rend FAUX) ; quand la casse compte, comparer les codes : EGAL? ASCII :c1 ASCII :c2.", descEn: "Outputs TRUE if obj1 and obj2 are equal. Infix operators: = (equal) and <> (not equal, the opposite of =). Words, numbers and lists can be compared; numbers by value (7 = 7.0 is TRUE). Word comparison ignores letter case (EQUAL? \"a \"A is TRUE, \"a <> \"A is FALSE); when case matters, compare codes: EQUAL? ASCII :c1 ASCII :c2."},
	"VIDE?":   {en: "EMPTY?", enAliases: []string{"EMPTYP"}, params: "obj", kind: "P", exemples: []string{"ECRIS VIDE? [ ]"}, descFr: "Retourne VRAI si obj est le mot vide ou la liste vide.", descEn: "Outputs TRUE if obj is the empty word or empty list."},
	"LISTE?":  {en: "LIST?", enAliases: []string{"LISTP"}, params: "obj", kind: "P", exemples: []string{"ECRIS LISTE? [ A B ]"}, descFr: "Retourne VRAI si obj est une liste.", descEn: "Outputs TRUE if obj is a list."},
	"MOT?":    {en: "WORD?", enAliases: []string{"WORDP"}, params: "obj", kind: "P", exemples: []string{"ECRIS MOT? \"BONJOUR"}, descFr: "Retourne VRAI si obj est un mot.", descEn: "Outputs TRUE if obj is a word."},
	"MEMBRE?": {en: "MEMBER?", enAliases: []string{"MEMBERP"}, params: "obj liste", kind: "P", exemples: []string{"ECRIS MEMBRE? \"A [ A B C ]"}, descFr: "Retourne VRAI si obj est un membre de liste.", descEn: "Outputs TRUE if obj is a member of list."},
	"NOMBRE?": {en: "NUMBER?", enAliases: []string{"NUMBERP"}, params: "obj", kind: "P", exemples: []string{"ECRIS NOMBRE? 42"}, descFr: "Retourne VRAI si obj est un nombre.", descEn: "Outputs TRUE if obj is a number."},
	"ASCII":   {en: "ASCII", params: "mot", kind: "O", exemples: []string{"ECRIS ASCII \"A"}, descFr: "Retourne le code ASCII du 1er caractère de mot (mot vide -> 0).", descEn: "Outputs the ASCII code of the first character of word (empty word -> 0)."},
	"CAR":     {en: "CHAR", params: "n", kind: "O", exemples: []string{"ECRIS CAR 65"}, descFr: "Retourne le caractère de code n (modulo 256 ; 0 -> mot vide).", descEn: "Outputs the character of code n (modulo 256; 0 -> empty word)."},
	"COMPTE":  {en: "COUNT", params: "chose", kind: "O", exemples: []string{"ECRIS COMPTE [ A B C ]"}, descFr: "Retourne le nombre de membres d'une liste, de caractères d'un mot, ou de cases d'un tableau.", descEn: "Outputs the number of members of a list, characters of a word, or cells of an array."},

	// mots et listes : demonter
	"PREM":   {en: "FIRST", frAliases: []string{"PREMIER"}, params: "obj", kind: "O", exemples: []string{"ECRIS PREM [ A B C ]"}, descFr: "Retourne le 1er membre d'une liste (ou le 1er caractère d'un mot).", descEn: "Outputs the first member of a list (or first character of a word)."},
	"SP":     {en: "BUTFIRST", frAliases: []string{"SAUFPREMIER"}, enAliases: []string{"BF"}, params: "obj", kind: "O", exemples: []string{"ECRIS SP [ A B C ]"}, descFr: "Retourne obj sauf son premier élément.", descEn: "Outputs obj without its first element."},
	"DER":    {en: "LAST", frAliases: []string{"DERNIER"}, params: "obj", kind: "O", exemples: []string{"ECRIS DER [ A B C ]"}, descFr: "Retourne le dernier membre d'une liste (ou le dernier caractère d'un mot).", descEn: "Outputs the last member of a list (or last character of a word)."},
	"SD":     {en: "BUTLAST", frAliases: []string{"SAUFDERNIER"}, enAliases: []string{"BL"}, params: "obj", kind: "O", exemples: []string{"ECRIS SD [ A B C ]"}, descFr: "Retourne obj sauf son dernier élément.", descEn: "Outputs obj without its last element."},
	"ITEM":   {en: "ITEM", params: "n chose", kind: "O", exemples: []string{"ECRIS ITEM 2 [ A B C ]", "ECRIS ITEM 2 \"CHAT"}, descFr: "Retourne le n-ième membre d'une liste, le n-ième caractère d'un mot, ou la case n d'un tableau (n entier ; pour un tableau on tient compte de l'origine).", descEn: "Outputs the nth member of a list, the nth character of a word, or cell n of an array (n integer; for an array the origin is taken into account)."},
	"PIOCHE": {en: "PICK", params: "liste ou mot", kind: "O", exemples: []string{"ECRIS PIOCHE [ PILE FACE ]"}, descFr: "Retourne un membre d'une liste (ou un caractère d'un mot) tiré au hasard. (Compat FMSLogo.)", descEn: "Outputs a randomly chosen member of a list (or character of a word). (FMSLogo compatibility.)"},

	// mots et listes : construire
	"MOT":       {en: "WORD", params: "mot1 mot2", kind: "O", exemples: []string{"ECRIS MOT \"BON \"JOUR"}, descFr: "Concatène mot1 et mot2 en un seul mot.", descEn: "Concatenates word1 and word2 into a single word."},
	"PHRASE":    {en: "SENTENCE", frAliases: []string{"PH"}, enAliases: []string{"SE"}, params: "obj1 obj2", kind: "O", exemples: []string{"ECRIS PHRASE \"A \"B"}, descFr: "Construit une liste à partir de obj1 et obj2 (aplatit les listes).", descEn: "Builds a list from obj1 and obj2 (flattens lists)."},
	"MAJUSCULE": {en: "UPPERCASE", params: "mot", kind: "O", exemples: []string{"ECRIS MAJUSCULE CAR 97"}, descFr: "Retourne le mot tout en majuscules. Utile pour les mots lus dans un fichier, qui peuvent contenir des minuscules (au clavier, tout se tape en majuscules) : dans l'exemple, CAR 97 est la lettre a minuscule.", descEn: "Outputs the word in upper case. Handy for words read from a file, which may contain lower case letters (on the keyboard, everything is typed in upper case): in the example, CHAR 97 is the lower case letter a."},
	"MINUSCULE": {en: "LOWERCASE", params: "mot", kind: "O", exemples: []string{"ECRIS MINUSCULE \"BONJOUR"}, descFr: "Retourne le mot tout en minuscules.", descEn: "Outputs the word in lower case."},
	"DEVELOPPE": {en: "EXPAND", params: "expr", kind: "O", exemples: []string{"ECRIS DEVELOPPE [ (3X+5Y)(3X-5Y) ]", "ECRIS DEVELOPPE [ (X+2)^2 ]"}, descFr: "Développe et réduit une expression littérale (à variables), donnée entre crochets. La multiplication peut rester implicite (3x, 2(x+1)) et la casse est libre. La division par une expression simplifie la fraction quand elle tombe juste, sinon elle donne le quotient et le reste (ex. (x^2+1)/(x-1) rend x + 1 + 2/(x-1)). À une variable, on peut aussi additionner et simplifier des fractions. Exemple : DEVELOPPE [ (3x+5y)(3x-5y) ] rend 9x^2 - 25y^2. Extension gologo.", descEn: "Expands and simplifies a literal expression (with variables), given between brackets. Multiplication may stay implicit (3x, 2(x+1)) and case is ignored. Division by an expression simplifies the fraction when it comes out even, otherwise it gives the quotient and remainder (e.g. (x^2+1)/(x-1) gives x + 1 + 2/(x-1)). With a single variable you can also add and simplify fractions. Example: EXPAND [ (3x+5y)(3x-5y) ] outputs 9x^2 - 25y^2. gologo extension."},
	"FACTORISE": {en: "FACTOR", params: "expr", kind: "O", exemples: []string{"ECRIS FACTORISE [ 9X^2 - 25Y^2 ]", "ECRIS FACTORISE [ X^2 + 4X + 4 ]"}, descFr: "Factorise une expression entre crochets : facteur commun et identités remarquables (a^2-b^2, a^2±2ab+b^2) ; à une variable, factorisation par toutes les racines rationnelles, quel que soit le degré. Exemples : FACTORISE [ 9x^2 - 25y^2 ] rend (3x + 5y)(3x - 5y), FACTORISE [ x^3 - 6x^2 + 11x - 6 ] rend (x - 1)(x - 2)(x - 3). Ce qui ne se factorise pas avec ces règles est rendu tel quel. Extension gologo.", descEn: "Factors an expression given between brackets: common factor and remarkable identities (a^2-b^2, a^2±2ab+b^2); with a single variable, factoring by all rational roots, whatever the degree. Examples: FACTOR [ 9x^2 - 25y^2 ] outputs (3x + 5y)(3x - 5y), FACTOR [ x^3 - 6x^2 + 11x - 6 ] outputs (x - 1)(x - 2)(x - 3). What does not factor with these rules is returned unchanged. gologo extension."},
	"RESOUS":    {en: "SOLVE", frAliases: []string{"RESOUDS"}, params: "equation", kind: "O", exemples: []string{"ECRIS RESOUS [ 2X + 3 = 7 ]", "ECRIS RESOUS [ X^2 - 5X + 6 = 0 ]"}, descFr: "Résout une équation à une inconnue, du premier ou du second degré, donnée entre crochets avec un signe =. Rend la ou les solutions (ou \"pas de solution reelle\"). Exemple : RESOUS [ x^2 - 5x + 6 = 0 ] rend x = 2 ou x = 3. Extension gologo.", descEn: "Solves a one-unknown equation, of the first or second degree, given between brackets with an = sign. Outputs the solution(s) (or \"no real solution\"). Example: SOLVE [ x^2 - 5x + 6 = 0 ] outputs x = 2 or x = 3. gologo extension."},
	"EVALUE":    {en: "EVALUATE", params: "expr valeurs", kind: "O", exemples: []string{"ECRIS EVALUE [ X^2 + 1 ] [ X 3 ]", "ECRIS EVALUE [ X^2 + Y ] [ X 2 Y 5 ]"}, descFr: "Remplace les variables par des valeurs dans une expression (entre crochets). Les valeurs se donnent en couples variable/nombre, eux aussi entre crochets. L'évaluation peut être partielle (les variables non données restent). Exemple : EVALUE [ x^2 + 1 ] [ x 3 ] rend 10. Extension gologo.", descEn: "Replaces variables with values in an expression (between brackets). The values are given as variable/number pairs, also between brackets. Evaluation may be partial (unset variables remain). Example: EVALUATE [ x^2 + 1 ] [ x 3 ] outputs 10. gologo extension."},
	"LISTE":     {en: "LIST", params: "obj1 obj2", kind: "O", exemples: []string{"ECRIS LISTE \"A \"B"}, descFr: "Construit la liste [obj1 obj2].", descEn: "Builds the list [obj1 obj2]."},
	"MP":        {en: "FPUT", frAliases: []string{"METSPREMIER"}, params: "obj liste", kind: "O", exemples: []string{"ECRIS MP \"A [ B C ]"}, descFr: "Ajoute obj en tête de liste.", descEn: "Adds obj at the front of list."},
	"MD":        {en: "LPUT", frAliases: []string{"METSDERNIER"}, params: "obj liste", kind: "O", exemples: []string{"ECRIS MD \"C [ A B ]"}, descFr: "Ajoute obj en queue de liste.", descEn: "Adds obj at the end of list."},

	// chaines : recherche, decoupe, nettoyage (v2.0)
	"MEMBRE":       {en: "MEMBER", params: "chose1 chose2", kind: "O", exemples: []string{"ECRIS MEMBRE \"C \"ABCDE", "ECRIS MEMBRE \"B [ A B C ]"}, descFr: "Retourne la portion de chose2 (mot ou liste) depuis la première occurrence de chose1 jusqu'à la fin, ou le vide si chose1 est absent. Sur un mot, chose1 est un seul caractère.", descEn: "Outputs the portion of thing2 (word or list) from the first occurrence of thing1 to the end, or empty if thing1 is absent. On a word, thing1 is a single character."},
	"SOUSCHAINE?":  {en: "SUBSTRING?", enAliases: []string{"SUBSTRINGP"}, params: "chose1 chose2", kind: "P", exemples: []string{"ECRIS SOUSCHAINE? \"BC \"ABC"}, descFr: "Retourne VRAI si chose1 est une sous-chaîne du mot chose2 (casse ignorée). FAUX si l'un des deux est une liste.", descEn: "Outputs TRUE if thing1 is a substring of the word thing2 (case-insensitive). FALSE if either one is a list."},
	"AVANT?":       {en: "BEFORE?", enAliases: []string{"BEFOREP"}, params: "mot1 mot2", kind: "P", exemples: []string{"ECRIS AVANT? \"ABC \"ABD"}, descFr: "Retourne VRAI si mot1 vient avant mot2 dans l'ordre alphabétique (casse ignorée).", descEn: "Outputs TRUE if word1 comes before word2 in alphabetical order (case-insensitive)."},
	"DECOUPE":      {en: "SPLIT", params: "mot separateur", kind: "O", exemples: []string{"MONTRE DECOUPE \"1-2-3 \"-", "MONTRE DECOUPE \"A::B::C \"::", "MONTRE DECOUPE \"R48 [ 2 ]", "MONTRE DECOUPE \"2025-12-01 [ 5 6 8 9 ]", "OUVREECRITURE \"PHRASE.TXT FIXEECRITURE \"PHRASE.TXT ECRIS [ LE CHAT DORT AU SOLEIL ] FIXEECRITURE [ ] FERME \"PHRASE.TXT", "DONNE \"LIGNE PREM LISFICHIER \"PHRASE.TXT \"LIGNES MONTRE ( DECOUPE :LIGNE )", "DONNE \"LIGNE PREM LISFICHIER \"PHRASE.TXT \"LIGNES POURCHAQUE ( DECOUPE :LIGNE ) [ ECRIS :? ]"}, exemplesEn: []string{"SHOW SPLIT \"1-2-3 \"-", "SHOW SPLIT \"A::B::C \"::", "SHOW SPLIT \"R48 [ 2 ]", "SHOW SPLIT \"2025-12-01 [ 5 6 8 9 ]", "OPENWRITE \"SENTENCE.TXT SETWRITE \"SENTENCE.TXT PRINT [ THE CAT SLEEPS IN THE SUN ] SETWRITE [ ] CLOSE \"SENTENCE.TXT", "MAKE \"LINE FIRST READFILE \"SENTENCE.TXT \"LINES SHOW ( SPLIT :LINE )", "MAKE \"LINE FIRST READFILE \"SENTENCE.TXT \"LINES FOREACH ( SPLIT :LINE ) [ PRINT :? ]"}, descFr: "Découpe mot en morceaux et retourne la liste des morceaux. Trois façons de couper. DECOUPE mot separateur coupe à chaque separateur, un caractère ou une chaîne entière (les morceaux vides sont gardés). (DECOUPE mot), entre parenthèses et sans separateur, coupe aux espaces : on obtient les mots d'une ligne, plusieurs espaces de suite comptant pour un seul. DECOUPE mot [ positions ] coupe juste avant chaque position donnée : DECOUPE \"R48 [ 2 ] coupe avant le 2e caractère et donne [ R 48 ], pratique quand chaque information a une place fixe dans la ligne. Le résultat est une liste : on la parcourt avec POURCHAQUE, comme dans le dernier exemple, qui lit une phrase dans un fichier (créé par l'exemple précédent) et écrit ses mots un par ligne. Extension gologo.", descEn: "Splits word into pieces and outputs the list of the pieces. Three ways to split. SPLIT word separator splits at each separator, a character or a whole string (empty pieces are kept). (SPLIT word), in parentheses and without a separator, splits at spaces: you get the words of a line, several spaces in a row counting as one. SPLIT word [ positions ] splits right before each given position: SPLIT \"R48 [ 2 ] splits before the 2nd character and gives [ R 48 ], handy when each piece of information has a fixed place in the line. The result is a list: you go through it with FOREACH, as in the last example, which reads a sentence from a file (created by the previous example) and prints its words one per line. gologo extension."},
	"ENTIERS":      {en: "INTEGERS", params: "texte", kind: "O", exemples: []string{"MONTRE ENTIERS \"X=3,Y=-4", "MONTRE ENTIERS \"12-34"}, descFr: "Retourne la liste des entiers écrits dans texte (un mot ou une liste), dans l'ordre. Un - collé devant les chiffres est un signe, sauf juste après une lettre ou un chiffre : 12-34 donne 12 et 34. Les très grands entiers restent exacts. Extension gologo.", descEn: "Outputs the list of the integers written in texte (a word or a list), in order. A - stuck before the digits is a sign, except right after a letter or a digit: 12-34 gives 12 and 34. Very large integers stay exact. gologo extension."},
	"ROGNE":        {en: "TRIM", params: "mot", kind: "O", exemples: []string{"ECRIS ROGNE \"BONJOUR"}, descFr: "Retourne mot sans les blancs (espaces, tabulations) de début et de fin. Utile sur une ligne lue au clavier. Extension gologo.", descEn: "Outputs word without leading and trailing blanks (spaces, tabs). Useful on a line read from input. gologo extension."},
	"ROGNEDEBUT":   {en: "LTRIM", params: "mot", kind: "O", exemples: []string{"ECRIS ROGNEDEBUT \"BONJOUR"}, descFr: "Retourne mot sans les blancs de début. Extension gologo.", descEn: "Outputs word without leading blanks. gologo extension."},
	"ROGNEFIN":     {en: "RTRIM", params: "mot", kind: "O", exemples: []string{"ECRIS ROGNEFIN \"BONJOUR"}, descFr: "Retourne mot sans les blancs de fin. Extension gologo.", descEn: "Outputs word without trailing blanks. gologo extension."},
	"SUBSTITUE":    {en: "SUBSTITUTE", params: "ancien nouveau chaine", kind: "O", exemples: []string{"ECRIS SUBSTITUE \"AN \"IN \"BANANE", "ECRIS ( SUBSTITUE \"A \"O \"ANANAS 1 )"}, descFr: "Retourne chaine où toutes les occurrences de la sous-chaîne ancien sont remplacées par nouveau. Entre parenthèses, (SUBSTITUE ancien nouveau chaine n) en remplace au plus n. ancien vide est une erreur. Extension gologo.", descEn: "Outputs string with every occurrence of the substring old replaced by new. In parentheses, (SUBSTITUTE old new string n) replaces at most n. An empty old is an error. gologo extension."},
	"OTETOUT":      {en: "REMOVE", params: "chose elements", kind: "O", exemples: []string{"ECRIS OTETOUT \"A [ A B A C ]"}, descFr: "Retourne elements (liste ou mot) privé de tous les membres égaux à chose. Sur un mot, chose est un seul caractère.", descEn: "Outputs elements (list or word) without all members equal to thing. On a word, thing is a single character."},
	"SANSDOUBLONS": {en: "REMDUP", params: "elements", kind: "O", exemples: []string{"ECRIS SANSDOUBLONS [ A B C C B ]"}, descFr: "Retourne une copie de elements sans doublons : si un membre apparaît plusieurs fois, on garde celui le plus à droite.", descEn: "Outputs a copy of elements with duplicates removed: if a member appears several times, the rightmost one is kept."},
	"TRANCHE":      {en: "SLICE", params: "sequence debut fin", kind: "O", exemples: []string{"ECRIS TRANCHE \"BONJOUR 2 4", "ECRIS ( TRANCHE \"BONJOUR 4 )", "ECRIS TRANCHE [ A B C D ] 2 3", "ECRIS ( TRANCHE \"ABCDEFG 2 7 3 )", "MONTRE ( TRANCHE [ 1 2 3 4 5 6 ] 1 6 2 )", "ECRIS ( TRANCHE \"BONJOUR 7 1 -1 )"}, descFr: "Retourne la sous-séquence de debut à fin inclus (indices à partir de 1, comme ITEM) ; le type suit l'entrée (mot, liste ou tableau). (TRANCHE sequence debut) va jusqu'au bout. Entre parenthèses, un quatrième nombre donne le pas : ( TRANCHE \"ABCDEFG 2 7 3 ) prend les caractères 2 et 5, soit BE. Un pas négatif va à rebours, de debut jusqu'à fin : ( TRANCHE \"BONJOUR 7 1 -1 ) donne RUOJNOB. Si fin est avant debut dans le sens du pas, le résultat est vide ; un pas de 0 est une erreur. Bornes hors limites ramenées proprement : seules les positions qui existent sont prises. Extension gologo.", descEn: "Outputs the subsequence from start to end inclusive (1-based, like ITEM); the type follows the input (word, list or array). (SLICE sequence start) goes to the end. In parentheses, a fourth number gives the step: ( SLICE \"ABCDEFG 2 7 3 ) takes the characters 2 and 5, that is BE. A negative step goes backwards, from start down to end: ( SLICE \"HELLO 5 1 -1 ) gives OLLEH. If end is before start in the direction of the step, the result is empty; a step of 0 is an error. Out-of-range bounds are clamped: only the positions that exist are taken. gologo extension."},
	"REMPLACE":     {en: "REPLACE", params: "sequence n arg", kind: "O", exemples: []string{"ECRIS REMPLACE [ A B C ] 2 8", "ECRIS REMPLACE \"CHAT 1 \"R"}, descFr: "Retourne sequence (mot ou liste) où l'élément n° n est remplacé par arg (n à partir de 1). Version non destructive (rend une nouvelle valeur). Repris de XLogo.", descEn: "Outputs sequence (word or list) with item number n replaced by arg (1-based). Non-destructive (outputs a new value). From XLogo."},
	"AJOUTE":       {en: "INSERTITEM", params: "sequence n arg", kind: "O", exemples: []string{"ECRIS AJOUTE [ A B C ] 2 8", "ECRIS AJOUTE \"CAT 2 \"H"}, descFr: "Retourne sequence (mot ou liste) avec arg inséré en position n (n de 1 à longueur+1). Repris de XLogo.", descEn: "Outputs sequence (word or list) with arg inserted at position n (n from 1 to length+1). From XLogo."},
	"OTE":          {en: "DELETE", params: "sequence debut longueur", kind: "O", exemples: []string{"ECRIS OTE \"BONJOUR 2 3", "ECRIS OTE [ A B C D ] 2 2"}, descFr: "Retourne sequence (mot ou liste) privée de longueur éléments à partir de debut (indices à partir de 1). Retire par position (≠ OTETOUT qui retire par valeur). Extension gologo.", descEn: "Outputs sequence (word or list) without length elements starting at start (1-based). Removes by position (unlike REMOVE, which removes by value). gologo extension."},
	"POSITION":     {en: "POSITION", params: "chose chaine", kind: "O", exemples: []string{"ECRIS POSITION \"N \"BONJOUR", "ECRIS POSITION \"B [ A B C ]"}, descFr: "Retourne le rang (à partir de 1) de la première occurrence de chose dans chaine, ou 0 si absent. Dans un mot, chose peut être une sous-chaîne ; dans une liste, un élément. Casse ignorée. Extension gologo.", descEn: "Outputs the rank (1-based) of the first occurrence of thing in chaine, or 0 if absent. In a word, thing can be a substring; in a list, an element. Case-insensitive. gologo extension."},

	// tableaux (acces direct, mutables, passes par reference) - v2.0
	"TABLEAU":          {en: "ARRAY", params: "taille", kind: "O", exemples: []string{"MONTRE TABLEAU 3", "DONNE \"T ( TABLEAU 3 0 )"}, descFr: "Retourne un tableau de taille cases, chacune initialisée à la liste vide (et non 0 : pensez à initialiser les cases avant de vous en servir comme compteurs ou drapeaux). (TABLEAU taille origine) fixe l'indice de la 1re case (1 par défaut). Un tableau est mutable et partagé par référence. Repris de FMSLogo.", descEn: "Outputs an array of size cells, each initially the empty list (not 0: initialise the cells before using them as counters or flags). (ARRAY size origin) sets the first cell's index (1 by default). An array is mutable and shared by reference. From FMSLogo."},
	"TABLEAUMD":        {en: "MDARRAY", params: "listetailles", kind: "O", exemples: []string{"MONTRE TABLEAUMD [ 2 2 ]"}, descFr: "Retourne un tableau multi-dimensionnel : une dimension par taille de la liste (tailles positives). (TABLEAUMD listetailles origine) fixe l'origine. Repris de FMSLogo.", descEn: "Outputs a multi-dimensional array: one dimension per size in the list (positive sizes). (MDARRAY sizelist origin) sets the origin. From FMSLogo."},
	"LISTEVERSTABLEAU": {en: "LISTTOARRAY", params: "liste", kind: "O", exemples: []string{"MONTRE LISTEVERSTABLEAU [ 1 2 3 ]"}, descFr: "Retourne un tableau ayant les mêmes éléments que liste. (LISTEVERSTABLEAU liste origine) fixe l'origine. Repris de FMSLogo.", descEn: "Outputs an array with the same elements as the list. (LISTTOARRAY list origin) sets the origin. From FMSLogo."},
	"TABLEAUVERSLISTE": {en: "ARRAYTOLIST", params: "tableau", kind: "O", exemples: []string{"MONTRE TABLEAUVERSLISTE LISTEVERSTABLEAU [ 1 2 3 ]"}, descFr: "Retourne la liste des cases du tableau (1re case en tête, quelle que soit l'origine). Pratique pour traiter un tableau avec APPLIQUE/FILTRE. Repris de FMSLogo.", descEn: "Outputs the list of the array's cells (first cell first, whatever the origin). Handy to process an array with MAP/FILTER. From FMSLogo."},
	"ITEMMD":           {en: "MDITEM", params: "listeindices tableaumd", kind: "O", exemples: []string{"ECRIS ITEMMD [ 1 ] LISTEVERSTABLEAU [ 7 8 9 ]"}, descFr: "Retourne la case d'un tableau multi-dimensionnel, repérée par une liste d'indices. Repris de FMSLogo.", descEn: "Outputs the cell of a multi-dimensional array, selected by a list of indices. From FMSLogo."},
	"FIXEITEM":         {en: "SETITEM", params: "indice tableau valeur", kind: "C", exemples: []string{"DONNE \"T TABLEAU 3 FIXEITEM 2 :T 9 ECRIS ITEM 2 :T"}, descFr: "Remplace la case indice du tableau par valeur (modifie le tableau en place). Refuse de créer un cycle (valeur ne doit pas contenir le tableau modifié). Repris de FMSLogo.", descEn: "Replaces cell index of the array with value (mutates the array in place). Refuses to create a cycle (value must not contain the array). From FMSLogo."},
	"FIXEITEMMD":       {en: "MDSETITEM", params: "listeindices tableaumd valeur", kind: "C", exemples: []string{"DONNE \"T TABLEAUMD [ 2 2 ] FIXEITEMMD [ 1 2 ] :T 5 ECRIS ITEMMD [ 1 2 ] :T"}, descFr: "Remplace une case d'un tableau multi-dimensionnel (repérée par une liste d'indices) par valeur. Refuse les cycles. Repris de FMSLogo.", descEn: "Replaces a cell of a multi-dimensional array (selected by a list of indices) with value. Refuses cycles. From FMSLogo."},
	"TABLEAU?":         {en: "ARRAY?", enAliases: []string{"ARRAYP"}, params: "chose", kind: "P", exemples: []string{"ECRIS TABLEAU? TABLEAU 3"}, descFr: "Retourne VRAI si chose est un tableau.", descEn: "Outputs TRUE if thing is an array."},
	"COPIETABLEAU":     {en: "COPYARRAY", params: "tableau", kind: "O", exemples: []string{"DONNE \"T TABLEAU 3 DONNE \"C COPIETABLEAU :T ECRIS TABLEAU? :C"}, descFr: "Retourne une copie PROFONDE du tableau (récursive sur les sous-tableaux, partage préservé), pour modifier la copie sans toucher l'original. Extension gologo.", descEn: "Outputs a DEEP copy of the array (recursive on sub-arrays, sharing preserved), so the copy can be modified without touching the original. gologo extension."},

	// piles et files (sur une variable-liste) - v2.0
	"EMPILE": {en: "PUSH", params: "nomvar valeur", kind: "C", exemples: []string{"DONNE \"P [ ] EMPILE \"P 1 EMPILE \"P 2 MONTRE :P"}, descFr: "Ajoute valeur en tête de la liste nommée nomvar (pile). À dépiler avec DEPILE. Repris de FMSLogo.", descEn: "Adds value to the front of the list named nomvar (stack). Pop it with POP. From FMSLogo."},
	"DEPILE": {en: "POP", params: "nomvar", kind: "O", exemples: []string{"DONNE \"P [ ] EMPILE \"P 1 EMPILE \"P 2 ECRIS DEPILE \"P"}, descFr: "Retire et retourne l'élément de tête de la liste nommée nomvar (pile, dernier entré premier sorti). Repris de FMSLogo.", descEn: "Removes and outputs the front element of the list named nomvar (stack, last in first out). From FMSLogo."},
	"ENFILE": {en: "QUEUE", params: "nomvar valeur", kind: "C", exemples: []string{"DONNE \"F [ ] ENFILE \"F 1 ENFILE \"F 2 MONTRE :F"}, descFr: "Ajoute valeur en fin de la liste nommée nomvar (file). À défiler avec DEFILE. Repris de FMSLogo.", descEn: "Adds value to the back of the list named nomvar (queue). Dequeue it with DEQUEUE. From FMSLogo."},
	"DEFILE": {en: "DEQUEUE", params: "nomvar", kind: "O", exemples: []string{"DONNE \"F [ ] ENFILE \"F 1 ENFILE \"F 2 ECRIS DEFILE \"F"}, descFr: "Retire et retourne le plus ancien élément (en tête) de la liste nommée nomvar (file, premier entré premier sorti). Repris de FMSLogo.", descEn: "Removes and outputs the oldest element (at the front) of the list named nomvar (queue, first in first out). From FMSLogo."},

	// valeurs logiques
	"ET":   {en: "AND", params: "pred1 pred2", kind: "P", exemples: []string{"ECRIS ET VRAI FAUX", "ECRIS ( ET VRAI VRAI VRAI )"}, descFr: "ET logique : VRAI si les deux prédicats sont VRAI. Entre parenthèses, accepte plusieurs prédicats : (ET a b c).", descEn: "Logical AND: TRUE if both predicates are TRUE. In parentheses, accepts several: (AND a b c)."},
	"OU":   {en: "OR", params: "pred1 pred2", kind: "P", exemples: []string{"ECRIS OU VRAI FAUX", "ECRIS ( OU FAUX FAUX VRAI )"}, descFr: "OU logique : VRAI si au moins un prédicat est VRAI. Entre parenthèses : (OU a b c).", descEn: "Logical OR: TRUE if at least one predicate is TRUE. In parentheses: (OR a b c)."},
	"NON":  {en: "NOT", params: "pred", kind: "P", exemples: []string{"ECRIS NON VRAI"}, descFr: "Négation logique.", descEn: "Logical negation."},
	"VRAI": {en: "TRUE", params: "", kind: "O", exemples: []string{"ECRIS VRAI"}, descFr: "Retourne le mot VRAI.", descEn: "Outputs the word TRUE."},
	"FAUX": {en: "FALSE", params: "", kind: "O", exemples: []string{"ECRIS FAUX"}, descFr: "Retourne le mot FAUX.", descEn: "Outputs the word FALSE."},

	// procedures
	"POUR":  {en: "TO", params: "mot :d1 :d2 ...", kind: "C", exemples: []string{"POUR CARRE REPETE 4 [ AV 50 TD 90 ] FIN"}, descFr: "Définit une procédure nommée mot, avec d'éventuels paramètres. Terminer par FIN.", descEn: "Defines a procedure named word, with optional parameters. End with END."},
	"FIN":   {en: "END", params: "", kind: "C", exemples: []string{"POUR CARRE AV 50 FIN"}, descFr: "Termine une définition de procédure (POUR ... FIN).", descEn: "Ends a procedure definition (TO ... END)."},
	"PROC?": {en: "PROCEDURE?", enAliases: []string{"PROCEDUREP"}, params: "mot", kind: "P", exemples: []string{"ECRIS PROC? \"CARRE"}, descFr: "Retourne VRAI si mot est le nom d'une procédure utilisateur.", descEn: "Outputs TRUE if word is the name of a user procedure."},
	"PRIM?": {en: "PRIMITIVE?", enAliases: []string{"PRIMITIVEP"}, params: "mot", kind: "P", exemples: []string{"ECRIS PRIM? \"AVANCE"}, descFr: "Retourne VRAI si mot est le nom d'une primitive.", descEn: "Outputs TRUE if word is the name of a primitive."},
	"ED":    {en: "EDIT", params: "[ mot ... ]", kind: "C", exemples: []string{"ED \"CARRE"}, descFr: "Ouvre l'éditeur plein écran (et arrête les animations en cours). ED seul rouvre le contenu ; ED \"NOM ou ED [ A B ] édite des procédures ; ED [ ] part d'un éditeur vide. Ctrl+S sauve, Ctrl+X quitte sans sauver.", descEn: "Opens the full-screen editor (and stops any running animations). EDIT alone reopens the buffer; EDIT \"NAME or EDIT [ A B ] edits procedures; EDIT [ ] starts empty. Ctrl+S saves, Ctrl+X quits without saving."},

	// controle d'execution
	"SI":           {en: "IF", params: "pred liste", kind: "C", exemples: []string{"SI 2 > 1 [ ECRIS \"OUI ]", "SI :N = 0 [ ECRIS \"ZERO ]"}, descFr: "Conditionnelle : exécute liste si pred est VRAI, sinon ne fait rien. Pour un cas « sinon », voir SISINON.", descEn: "Conditional: runs list if pred is TRUE, otherwise does nothing. For an else branch, see IFELSE."},
	"SISINON":      {en: "IFELSE", params: "pred liste1 liste2", kind: "C", exemples: []string{"SISINON :N = 0 [ ECRIS \"ZERO ] [ ECRIS \"AUTRE ]"}, descFr: "Conditionnelle à deux branches : exécute liste1 si pred est VRAI, sinon exécute liste2.", descEn: "Two-branch conditional: runs list1 if pred is TRUE, otherwise runs list2."},
	"REPETE":       {en: "REPEAT", params: "n liste", kind: "C", exemples: []string{"REPETE 4 [ AV 50 TD 90 ]", "REPETE 36 [ AV 20 TD 10 ]"}, descFr: "Répète l'exécution de liste n fois (n entre 0 et 65535).", descEn: "Runs list n times (n between 0 and 65535)."},
	"COMPTEUR":     {en: "REPCOUNT", params: "", kind: "O", exemples: []string{"REPETE 3 [ ECRIS COMPTEUR ]"}, descFr: "Retourne le numéro de l'itération en cours de REPETE (1 à n), ou -1 hors d'une boucle.", descEn: "Outputs the current iteration number of REPEAT (1 to n), or -1 outside a loop."},
	"STOP":         {en: "STOP", params: "", kind: "C", exemples: []string{"SI :N = 0 [ STOP ]"}, descFr: "Termine immédiatement la procédure courante, même au milieu d'une boucle. Pour quitter seulement la boucle et continuer après elle, voir SORS.", descEn: "Immediately ends the current procedure, even in the middle of a loop. To leave only the loop and go on after it, see BREAK."},
	"SORS":         {en: "BREAK", params: "", kind: "C", exemples: []string{"REPETE 10 [ SI COMPTEUR = 4 [ SORS ] TAPE COMPTEUR ] ECRIS \"FIN", "POURCHAQUE [ 3 8 12 20 ] [ SI :? > 5 [ ECRIS :? SORS ] ]", "TANTQUE [ VRAI ] [ SORS ] ECRIS \"OK"}, descFr: "Quitte tout de suite la boucle la plus intérieure (REPETE, REPETEPOUR, TANTQUE ou POURCHAQUE) : le programme continue après elle. Pratique pour arrêter une recherche dès qu'on a trouvé, comme dans le deuxième exemple qui écrit le premier nombre plus grand que 5. Dans des boucles imbriquées, seule la boucle qui contient SORS s'arrête. SORS ne quitte pas la procédure (voir STOP et RENDS pour cela) et ne traverse pas un appel de procédure : dans une procédure appelée depuis une boucle, il ne sert que dans les boucles de cette procédure. Les gabarits d'APPLIQUE, FILTRE, REDUIS, TRIE ou CHEMIN ne sont pas des boucles. Ailleurs, SORS donne l'erreur SORS NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE. Extension gologo.", descEn: "Leaves the innermost loop at once (REPEAT, FOR, WHILE or FOREACH): the program goes on after it. Handy to stop a search as soon as something is found, as in the second example which prints the first number greater than 5. In nested loops, only the loop that contains BREAK stops. BREAK does not leave the procedure (see STOP and OUTPUT for that) and does not cross a procedure call: in a procedure called from a loop, it only works in the loops of that procedure. The templates of MAP, FILTER, REDUCE, SORT or PATH are not loops. Elsewhere, BREAK gives the error BREAK CAN ONLY BE USED IN A LOOP. gologo extension."},
	"SUIVANT":      {en: "CONTINUE", params: "", kind: "C", exemples: []string{"REPETEPOUR [ I 1 5 ] [ SI :I = 3 [ SUIVANT ] TAPE :I ] ECRIS []", "POURCHAQUE [ 4 -2 7 -1 ] [ SI :? < 0 [ SUIVANT ] ECRIS :? ]"}, descFr: "Passe tout de suite au tour suivant de la boucle la plus intérieure, sans faire la fin du tour en cours. Dans REPETEPOUR, la variable avance de son pas ; dans TANTQUE, la condition est de nouveau testée ; dans REPETE et POURCHAQUE, on passe au tour ou à l'élément suivant. Le second exemple saute les nombres négatifs. Mêmes règles que SORS : seulement dans une boucle, sans traverser un appel de procédure ni un gabarit ; ailleurs, erreur SUIVANT NE PEUT ETRE UTILISE QUE DANS UNE BOUCLE. Extension gologo.", descEn: "Goes at once to the next round of the innermost loop, skipping the end of the current round. In FOR, the variable moves on by its step; in WHILE, the condition is tested again; in REPEAT and FOREACH, the next round or member comes. The second example skips the negative numbers. Same rules as BREAK: only in a loop, without crossing a procedure call or a template; elsewhere, error CONTINUE CAN ONLY BE USED IN A LOOP. gologo extension."},
	"RENDS":        {en: "OUTPUT", frAliases: []string{"RETOURNE", "RET"}, enAliases: []string{"OP"}, params: "obj", kind: "C", exemples: []string{"RENDS :N * 2"}, descFr: "Termine la procédure courante en retournant obj (en fait une opération). Alias : RETOURNE, RET.", descEn: "Ends the current procedure, outputting obj (makes it an operation)."},
	"LOGO":         {en: "TOPLEVEL", frAliases: []string{"STOPTOUT"}, enAliases: []string{"STOPALL"}, params: "", kind: "C", exemples: []string{"LOGO"}, descFr: "Arrêt total : retour au niveau supérieur.", descEn: "Full stop: return to top level."},
	"RAZ":          {en: "RESET", params: "", kind: "C", exemples: []string{"RAZ"}, descFr: "Après confirmation (O/N), remet tout à zéro comme au démarrage : efface procédures et variables, réinitialise la tortue et l'écran.", descEn: "After confirmation (Y/N), resets everything to the startup state: erases procedures and variables, resets the turtle and the screen."},
	"EXEC":         {en: "RUN", params: "liste", kind: "C", exemples: []string{"EXEC [ AV 50 ]"}, descFr: "Exécute liste ; retourne son résultat si c'est une opération. Brique des structures de contrôle.", descEn: "Runs list; outputs its result if it is an operation. Building block for control structures."},
	"DEFINIS":      {en: "DEFINE", frAliases: []string{"DEF"}, params: "nom texte", kind: "C", exemples: []string{"DEFINIS \"CARRE [ [ ] [ REPETE 4 [ AV 50 TD 90 ] ] ]", "DEFINIS \"POLY [ NB LG ] [ REPETE :NB [ AV :LG TD 360 / :NB ] ]"}, descFr: "Définit la procédure nom à partir de données (procédures vues comme données, façon Logo étendu). Deux formes acceptées : imbriquée façon UCBLogo, DEFINIS \"nom [ [paramètres] [corps] ] ; ou à 3 arguments façon XLogo, DEFINIS \"nom [paramètres] [corps]. Inverse de TEXTE.", descEn: "Defines procedure name from data (procedures as data, advanced Logo style). Two accepted forms: UCBLogo-style nested, DEFINE \"name [ [inputs] [body] ] ; or XLogo-style 3-argument, DEFINE \"name [inputs] [body]. Inverse of TEXT."},
	"TEXTE":        {en: "TEXT", params: "nom", kind: "O", exemples: []string{"POUR CARRE REPETE 4 [ AV 50 TD 90 ] FIN MONTRE TEXTE \"CARRE"}, descFr: "Rend la définition de la procédure nom sous forme de liste [ [paramètres] [corps] ]. Inverse de DEFINIS.", descEn: "Outputs the definition of procedure name as a list [ [inputs] [body] ]. Inverse of DEFINE."},
	"DONNEPROP":    {en: "PPROP", params: "obj prop valeur", kind: "C", exemples: []string{"DONNEPROP \"TINTIN \"AGE 17"}, descFr: "Donne à l'objet obj la propriété prop = valeur (listes de propriétés, façon Logo étendu). Remplace si la propriété existe déjà. prop peut aussi être une liste, par exemple des coordonnées [ 3 4 ] : l'objet sert alors de dictionnaire. Rapide même avec des milliers de propriétés.", descEn: "Gives object obj the property prop = value (property lists, advanced Logo style). Replaces it if the property already exists. prop can also be a list, for example coordinates [ 3 4 ]: the object then works as a dictionary. Fast even with thousands of properties."},
	"PROP":         {en: "GPROP", params: "obj prop", kind: "O", exemples: []string{"DONNEPROP \"TINTIN \"AGE 17 ECRIS PROP \"TINTIN \"AGE"}, descFr: "Rend la valeur de la propriété prop de l'objet obj, ou la liste vide [ ] si elle n'existe pas. prop peut être un mot ou une liste (cf DONNEPROP).", descEn: "Outputs the value of property prop of object obj, or the empty list [ ] if it does not exist. prop can be a word or a list (see PPROP)."},
	"EFPROP":       {en: "REMPROP", params: "obj prop", kind: "C", exemples: []string{"EFPROP \"TINTIN \"AGE"}, descFr: "Efface la propriété prop de l'objet obj.", descEn: "Removes property prop from object obj."},
	"LISTEPROP":    {en: "PLIST", params: "obj", kind: "O", exemples: []string{"DONNEPROP \"TINTIN \"AGE 17 MONTRE LISTEPROP \"TINTIN"}, descFr: "Rend la liste des propriétés de obj : [ prop1 valeur1 prop2 valeur2 ... ], ou [ ] si obj n'a aucune propriété.", descEn: "Outputs the property list of obj: [ prop1 value1 prop2 value2 ... ], or [ ] if obj has no property."},
	"ACTUALISE":    {en: "UPDATEPROP", params: "obj prop defaut [expr]", kind: "C", exemples: []string{"ACTUALISE \"COMPTES \"ROUGE 0 [ :? + 1 ] ACTUALISE \"COMPTES \"ROUGE 0 [ :? + 1 ] ECRIS PROP \"COMPTES \"ROUGE"}, descFr: "Recalcule la propriété prop de l'objet obj à partir de sa valeur actuelle, lue dans :? ; si elle n'existe pas encore, :? vaut defaut. Idéal pour compter : ACTUALISE \"VUS :MOT 0 [ :? + 1 ] ajoute 1 au compteur de ce mot. Si le calcul échoue, la propriété ne change pas. Extension gologo.", descEn: "Recomputes property prop of object obj from its current value, read in :?; if it does not exist yet, :? is defaut. Ideal for counting: UPDATEPROP \"SEEN :WORD 0 [ :? + 1 ] adds 1 to the counter of that word. If the computation fails, the property does not change. gologo extension."},
	"EXECRESULTAT": {en: "RUNRESULT", params: "liste", kind: "O", exemples: []string{"MONTRE EXECRESULTAT [ SOMME 2 3 ]", "MONTRE EXECRESULTAT [ AV 50 ]"}, descFr: "Exécute liste comme EXEC, mais emballe le résultat : rend [valeur] si c'était une opération, [ ] (liste vide) si c'était une commande. Permet de tester si quelque chose a été rendu.", descEn: "Runs list like RUN, but wraps the result: outputs [value] if it was an operation, [ ] (empty list) if it was a command. Lets you test whether anything was output."},
	"ATTENDS":      {en: "WAIT", params: "n", kind: "C", exemples: []string{"ATTENDS 30"}, descFr: "Fait une pause de n soixantièmes de seconde (ATTENDS 60 = 1 seconde). Interruptible par Ctrl+C.", descEn: "Pauses for n sixtieths of a second (WAIT 60 = 1 second). Interruptible with Ctrl+C."},

	// les noms
	"DONNE": {en: "MAKE", frAliases: []string{"FIXE"}, params: "mot obj", kind: "C", exemples: []string{"DONNE \"AGE 10", "DONNE \"NOM [ JEAN DUPONT ]", "DONNE [ X Y ] [ 3 4 ] ECRIS :X + :Y", "DONNE [ SENS CRANS ] DECOUPE \"R48 [ 2 ] ECRIS :SENS ECRIS :CRANS"}, exemplesEn: []string{"MAKE \"AGE 10", "MAKE \"NAME [ JOHN SMITH ]", "MAKE [ X Y ] [ 3 4 ] PRINT :X + :Y", "MAKE [ DIR STEPS ] SPLIT \"R48 [ 2 ] PRINT :DIR PRINT :STEPS"}, descFr: "Donne le nom mot à l'objet obj (variable). On récupère sa valeur avec :mot ou CHOSE. Avec une liste de noms, DONNE [ nom1 nom2 ... ] liste remplit plusieurs variables d'un coup : chaque élément de la liste (ou du tableau) va dans la variable de même rang. DONNE [ X Y ] [ 3 4 ] donne 3 à X et 4 à Y ; DONNE [ SENS CRANS ] DECOUPE \"R48 [ 2 ] range R dans SENS et 48 dans CRANS. Il faut autant de noms que d'éléments.", descEn: "Gives the name word to object obj (variable). Read its value with :word or THING. With a list of names, MAKE [ name1 name2 ... ] list fills several variables at once: each member of the list (or array) goes into the variable of the same rank. MAKE [ X Y ] [ 3 4 ] gives 3 to X and 4 to Y; MAKE [ DIR STEPS ] SPLIT \"R48 [ 2 ] puts R in DIR and 48 in STEPS. There must be as many names as members."},
	"LOCAL": {en: "LOCAL", params: "mot ou liste", kind: "C", exemples: []string{"LOCAL \"COMPTE", "LOCAL [ X Y ]"}, descFr: "Déclare une ou plusieurs variables locales à la procédure en cours : DONNE n'affecte alors que la copie locale, pas la variable globale du même nom.", descEn: "Declares one or more variables local to the current procedure: MAKE then only affects the local copy, not the global of the same name."},
	"CHOSE": {en: "THING", params: "mot", kind: "O", exemples: []string{"DONNE \"AGE 10 ECRIS CHOSE \"AGE"}, descFr: "Retourne la chose (valeur) désignée par mot. :mot est l'abréviation de CHOSE \"mot.", descEn: "Outputs the thing (value) named by word. :word is short for THING \"word."},
	"NOM?":  {en: "NAME?", enAliases: []string{"NAMEP"}, params: "mot", kind: "P", exemples: []string{"ECRIS NOM? \"AGE"}, descFr: "Retourne VRAI si mot désigne une chose (variable définie).", descEn: "Outputs TRUE if word names a thing (defined variable)."},

	// arithmetique
	"SOMME":  {en: "SUM", params: "n1 n2", kind: "O", exemples: []string{"ECRIS SOMME 3 4", "ECRIS ( SOMME 1 2 3 4 )", "ECRIS SOMME [ 10 20 30 ]", "DONNE \"NOTES [ 12 15 9 ] ECRIS ( SOMME :NOTES ) / COMPTE :NOTES"}, descFr: "Somme n1 + n2. Opérateur infixe : +. Entre parenthèses, additionne autant de nombres qu'on veut : ( SOMME 1 2 3 4 ). Avec une liste ou un tableau de nombres, rend la somme de ses éléments : SOMME [ 10 20 30 ] rend 60, et la liste vide donne 0. Une liste en premier argument est le seul argument : pas besoin de parenthèses. Pour calculer avec le résultat, comme dans le dernier exemple qui fait une moyenne, mettez SOMME entre parenthèses.", descEn: "Sum n1 + n2. Infix operator: +. In parentheses, adds as many numbers as you like: ( SUM 1 2 3 4 ). With a list or an array of numbers, outputs the sum of its members: SUM [ 10 20 30 ] outputs 60, and the empty list gives 0. A list as first input is the only input: no parentheses needed. To compute with the result, as in the last example which makes an average, put SUM in parentheses."},
	"DIFF":   {en: "DIFFERENCE", frAliases: []string{"DIF"}, params: "n1 n2", kind: "O", exemples: []string{"ECRIS DIFF 10 4"}, descFr: "Différence n1 - n2. Opérateur infixe : -.", descEn: "Difference n1 - n2. Infix operator: -."},
	"PROD":   {en: "PRODUCT", frAliases: []string{"PRODUIT"}, params: "n1 n2", kind: "O", exemples: []string{"ECRIS PROD 6 7", "ECRIS ( PROD 2 3 4 )", "ECRIS PRODUIT [ 2 3 4 ]"}, descFr: "Produit n1 * n2. Opérateur infixe : *. Entre parenthèses, multiplie autant de nombres qu'on veut : ( PROD 2 3 4 ). Avec une liste ou un tableau de nombres, rend le produit de ses éléments : PRODUIT [ 2 3 4 ] rend 24, et la liste vide donne 1. Une liste en premier argument est le seul argument : pas besoin de parenthèses.", descEn: "Product n1 * n2. Infix operator: *. In parentheses, multiplies as many numbers as you like: ( PRODUCT 2 3 4 ). With a list or an array of numbers, outputs the product of its members: PRODUCT [ 2 3 4 ] outputs 24, and the empty list gives 1. A list as first input is the only input: no parentheses needed."},
	"DIV":    {en: "QUOTIENT", frAliases: []string{"DIVISE"}, params: "n1 n2", kind: "O", exemples: []string{"ECRIS DIV 20 4"}, descFr: "Quotient n1 / n2 (n2 different de 0). Opérateur infixe : /.", descEn: "Quotient n1 / n2 (n2 not 0). Infix operator: /."},
	"QUOT":   {en: "INTQUOTIENT", params: "n1 n2", kind: "O", exemples: []string{"ECRIS QUOT 17 5"}, descFr: "Quotient entier de n1 par n2 (n2 different de 0).", descEn: "Integer quotient of n1 by n2 (n2 not 0)."},
	"RESTE":  {en: "REMAINDER", params: "n1 n2", kind: "O", exemples: []string{"ECRIS RESTE 17 5"}, descFr: "Reste de la division entière de n1 par n2 (n2 different de 0).", descEn: "Remainder of the integer division of n1 by n2 (n2 not 0)."},
	"MODULO": {en: "MODULO", params: "n1 n2", kind: "O", exemples: []string{"ECRIS MODULO -17 5"}, descFr: "Reste de la division de n1 par n2, du signe de n2 (différent de RESTE pour les négatifs).", descEn: "Remainder of n1 divided by n2, with the sign of n2 (differs from REMAINDER for negatives)."},
	"PLP?":   {en: "LESS?", enAliases: []string{"LESSP"}, params: "n1 n2", kind: "P", exemples: []string{"ECRIS PLP? 3 5", "ECRIS 3 < 3", "ECRIS 3 <= 3"}, descFr: "Retourne VRAI si n1 < n2. Opérateurs infixes : < (strictement plus petit) et <= (plus petit ou égal) : écrire :I <= :N plutôt que :I < :N + 1. Ils comparent des nombres ; pour ranger des mots, voir AVANT?.", descEn: "Outputs TRUE if n1 < n2. Infix operators: < (strictly less) and <= (less or equal): write :I <= :N rather than :I < :N + 1. They compare numbers; to order words, see BEFORE?."},
	"PLG?":   {en: "GREATER?", enAliases: []string{"GREATERP"}, params: "n1 n2", kind: "P", exemples: []string{"ECRIS PLG? 5 3", "ECRIS 4 > 5", "ECRIS 4 >= 5"}, descFr: "Retourne VRAI si n1 > n2. Opérateurs infixes : > (strictement plus grand) et >= (plus grand ou égal). Ils comparent des nombres ; pour ranger des mots, voir AVANT?.", descEn: "Outputs TRUE if n1 > n2. Infix operators: > (strictly greater) and >= (greater or equal). They compare numbers; to order words, see BEFORE?."},
	"ENT":    {en: "INT", params: "n", kind: "O", exemples: []string{"ECRIS ENT 3.7"}, descFr: "Partie entière de n (arrondi vers le bas : ENT -1.5 = -2).", descEn: "Integer part of n (rounded down: INT -1.5 = -2)."},
	"HASARD": {en: "RANDOM", params: "n", kind: "O", exemples: []string{"ECRIS HASARD 6", "ECRIS ( HASARD 1 6 )"}, descFr: "Retourne un entier aléatoire entre 0 et n-1 (n >= 1). Entre parenthèses, (HASARD debut fin) tire entre debut et fin inclus.", descEn: "Outputs a random integer between 0 and n-1 (n >= 1). In parentheses, (RANDOM start end) picks between start and end inclusive."},
	"SIN":    {en: "SIN", frAliases: []string{"SINUS"}, params: "n", kind: "O", exemples: []string{"ECRIS SIN 30"}, descFr: "Sinus de n (n en degrés).", descEn: "Sine of n (n in degrees)."},
	"COS":    {en: "COS", frAliases: []string{"COSINUS"}, params: "n", kind: "O", exemples: []string{"ECRIS COS 60"}, descFr: "Cosinus de n (n en degrés).", descEn: "Cosine of n (n in degrees)."},
	"RC":     {en: "SQRT", frAliases: []string{"RACINE", "RAC"}, params: "n", kind: "O", exemples: []string{"ECRIS RC 16"}, descFr: "Racine carrée de n (n >= 0).", descEn: "Square root of n (n >= 0)."},
	"VALABS": {en: "ABS", params: "n", kind: "O", exemples: []string{"ECRIS VALABS -7"}, descFr: "Valeur absolue de n.", descEn: "Absolute value of n."},
	"ARCTAN": {en: "ARCTAN", frAliases: []string{"ATAN"}, params: "n", kind: "O", exemples: []string{"ECRIS ARCTAN 1"}, descFr: "Arc tangente de n, en degrés.", descEn: "Arctangent of n, in degrees."},
	"EXP":    {en: "EXP", params: "n", kind: "O", exemples: []string{"ECRIS EXP 1"}, descFr: "Exponentielle : e à la puissance n.", descEn: "Exponential: e to the power n."},
	"LN":     {en: "LN", params: "n", kind: "O", exemples: []string{"ECRIS LN 1"}, descFr: "Logarithme naturel de n (n > 0).", descEn: "Natural logarithm of n (n > 0)."},
	"LOG10":  {en: "LOG10", params: "n", kind: "O", exemples: []string{"ECRIS LOG10 100"}, descFr: "Logarithme en base 10 de n (n > 0).", descEn: "Base-10 logarithm of n (n > 0)."},

	// sortie texte
	"ECRIS":  {en: "PRINT", frAliases: []string{"EC"}, enAliases: []string{"PR"}, params: "obj", kind: "C", exemples: []string{"ECRIS 5 + 7", "ECRIS [ BONJOUR LE MONDE ]", "( ECRIS \"VALEUR 42 )"}, descFr: "Écrit obj dans la zone de texte, puis passe à la ligne. Entre parenthèses, écrit plusieurs objets séparés par une espace : (ECRIS a b c).", descEn: "Prints obj in the text area, then starts a new line. In parentheses, prints several objects separated by a space: (PRINT a b c)."},
	"TAPE":   {en: "TYPE", params: "obj", kind: "C", exemples: []string{"TAPE \"BONJOUR", "( TAPE \"A \"B )"}, descFr: "Écrit obj sans passer à la ligne. Entre parenthèses : (TAPE a b c).", descEn: "Prints obj without a new line. In parentheses: (TYPE a b c)."},
	"MONTRE": {en: "SHOW", params: "obj", kind: "C", exemples: []string{"MONTRE [ A B C ]"}, descFr: "Comme ECRIS, mais garde les crochets autour des listes : MONTRE [ A B ] affiche [A B]. Variable entre parenthèses.", descEn: "Like PRINT, but keeps the brackets around lists: SHOW [ A B ] prints [A B]. Variadic in parentheses."},
	"VT":     {en: "CLEARTEXT", params: "", kind: "C", exemples: []string{"VT"}, descFr: "Vide la zone de texte.", descEn: "Clears the text area."},
	"FCT":    {en: "SETTEXTCOLOR", params: "n ou liste", kind: "C", palette: true, exemples: []string{"FCT 3", "FCT [ 255 200 0 ]"}, descFr: "Fixe la couleur du texte : code 0-15, ou [ rouge vert bleu ] (0-255).", descEn: "Sets the text color: code 0-15, or [ red green blue ] (0-255)."},
	"FCFT":   {en: "SETTEXTBACKGROUND", params: "n ou liste", kind: "C", palette: true, exemples: []string{"FCFT 4", "FCFT [ 20 20 20 ]"}, descFr: "Fixe la couleur de fond du texte : code 0-15, ou [ rouge vert bleu ] (0-255).", descEn: "Sets the text background color: code 0-15, or [ red green blue ] (0-255)."},
	"FCURS":  {en: "SETCURSOR", params: "[col lig]", kind: "C", exemples: []string{"FCURS [ 10 5 ]", "VT FCURS [ 0 24 ] TAPE \"BAS"}, descFr: "Place le curseur texte : colonne col (0-79) et ligne lig (0-24). Le prochain ECRIS/TAPE écrit à cet endroit.", descEn: "Places the text cursor: column col (0-79), line lig (0-24). The next PRINT/TYPE writes there."},
	"ME":     {en: "SETTEXTLINES", params: "n", kind: "C", exemples: []string{"ME 25", "ME 5"}, descFr: "Fixe le nombre de lignes de texte visibles (1-25). ME 25 = plein texte (cache le graphique) ; n < 25 = écran mixte (graphique + n lignes de texte).", descEn: "Sets the number of visible text lines (1-25). SETTEXTLINES 25 = full text (hides graphics); n < 25 = mixed screen (graphics + n text lines)."},

	// clavier
	"LISCAR":  {en: "READCHAR", params: "", kind: "O", exemples: []string{"DONNE \"C LISCAR"}, descFr: "Attend une frappe au clavier et retourne le caractère tapé (un mot d'un caractère). Entrée -> retour-chariot.", descEn: "Waits for a keystroke and outputs the typed character (a one-character word). Enter -> carriage return."},
	"LL":      {en: "READLIST", enAliases: []string{"RL"}, params: "", kind: "O", exemples: []string{"DONNE \"L LL"}, descFr: "Attend une ligne au clavier (jusqu'à Entrée) et la retourne sous forme de liste de mots.", descEn: "Waits for a line of input (until Enter) and outputs it as a list of words."},
	"LISMOT":  {en: "READWORD", enAliases: []string{"RW"}, params: "", kind: "O", exemples: []string{"DONNE \"L LISMOT"}, descFr: "Attend une ligne au clavier (jusqu'à Entrée) et la retourne comme un seul mot.", descEn: "Waits for a line of input (until Enter) and outputs it as a single word."},
	"TOUCHE?": {en: "KEY?", enAliases: []string{"KEYP"}, params: "", kind: "P", exemples: []string{"SI TOUCHE? [ ECRIS \"OUI ]"}, descFr: "Retourne VRAI si une touche est disponible au clavier, sans attendre (pour LISCAR).", descEn: "Outputs TRUE if a key is available, without waiting (for READCHAR)."},

	// souris
	"SOURISPOS":     {en: "MOUSEPOS", frAliases: []string{"POSOPT"}, params: "", kind: "O", exemples: []string{"ECRIS SOURISPOS"}, descFr: "Retourne la position de la souris [x y] si le pointeur est dans le champ, sinon la liste vide. (Alias POSOPT : crayon optique d'origine.)", descEn: "Outputs the mouse position [x y] if the pointer is in the field, otherwise the empty list."},
	"SOURISPRESSEE": {en: "MOUSEDOWN?", frAliases: []string{"CONTACT?", "CONTACT"}, params: "", kind: "P", exemples: []string{"SI SOURISPRESSEE [ ECRIS \"CLIC ]"}, descFr: "Retourne VRAI si un bouton de la souris est enfoncé. (Alias CONTACT? : crayon optique d'origine.)", descEn: "Outputs TRUE if a mouse button is pressed."},

	// manettes (emulees au clavier)
	"MANETTE": {en: "JOYSTICK", params: "n", kind: "O", exemples: []string{"SI ( MANETTE 0 ) = 1 [ AV 10 ]"}, descFr: "Retourne la direction de la manette n (0-8) : 0 = repos, 1 = haut, puis dans le sens horaire (3 = droite, 5 = bas, 7 = gauche, et les diagonales). Émulée au clavier par les flèches (manette 0).", descEn: "Outputs the direction of joystick n (0-8): 0 = centered, 1 = up, then clockwise (3 = right, 5 = down, 7 = left, plus diagonals). Emulated with the arrow keys (joystick 0)."},
	"BOUTON?": {en: "BUTTON?", enAliases: []string{"BUTTONP"}, params: "n", kind: "P", exemples: []string{"SI BOUTON? 0 [ ECRIS \"FEU ]"}, descFr: "Retourne VRAI si le bouton de tir de la manette n est enfoncé. Émulé au clavier par la barre d'espace (manette 0).", descEn: "Outputs TRUE if joystick n's fire button is pressed. Emulated with the space bar (joystick 0)."},

	// musique
	"JOUE":   {en: "PLAY", params: "note ou liste", kind: "C", exemples: []string{"JOUE \"DO", "JOUE [ DO RE MI FA SOL LA SI ]", "JOUE [ DO RE# MI ]"}, exemplesEn: []string{"PLAY \"DO", "PLAY [ DO RE MI FA SOL LA SI ]", "PLAY [ DO RE# MI ]"}, descFr: "Joue une note seule ou une liste de notes jouées l'une après l'autre. Notes : DO RE MI FA SO(L) LA SI, et PA pour un silence. Dièse : # (ou <#), bémol : b (ou <b) ; ex. FA# ou MIb. Chaque note utilise OCTAVE/DUREE/TEMPO/TIMBRE en cours. Interruptible par Ctrl+C.", descEn: "Plays a single note or a list of notes one after another. Notes: DO RE MI FA SO(L) LA SI, and PA for a rest. Sharp: # (or <#), flat: b (or <b); e.g. FA# or MIb. Each note uses the current OCTAVE/DURATION/TEMPO/TIMBRE. Interruptible with Ctrl+C."},
	"OCTAVE": {en: "OCTAVE", params: "n", kind: "C", exemples: []string{"OCTAVE 4"}, descFr: "Fixe l'octave des notes jouées par JOUE (1 à 5, défaut 4).", descEn: "Sets the octave of notes played by PLAY (1 to 5, default 4)."},
	"DUREE":  {en: "DURATION", params: "n", kind: "C", exemples: []string{"DUREE 24"}, descFr: "Fixe la durée des notes (1 à 96, défaut 24).", descEn: "Sets the note length (1 to 96, default 24)."},
	"TEMPO":  {en: "TEMPO", params: "n", kind: "C", exemples: []string{"TEMPO 5"}, descFr: "Fixe le tempo (1 à 255, défaut 5) : plus grand = plus rapide.", descEn: "Sets the tempo (1 to 255, default 5): higher = faster."},
	"TIMBRE": {en: "TIMBRE", params: "n", kind: "C", exemples: []string{"TIMBRE 0", "TIMBRE 200"}, descFr: "Fixe le timbre, c'est-à-dire la forme du son (0-63 carré, 64-127 dent de scie, 128-191 triangle, 192-255 sinus).", descEn: "Sets the timbre, i.e. the sound shape (0-63 square, 64-127 sawtooth, 128-191 triangle, 192-255 sine)."},
	"VOLUME": {en: "VOLUME", params: "n", kind: "C", exemples: []string{"VOLUME 100", "VOLUME 30"}, descFr: "Fixe le volume des notes jouées par JOUE (0 muet à 100 à fond, défaut 100).", descEn: "Sets the volume of notes played by PLAY (0 silent to 100 full, default 100)."},

	// espace de travail
	"CONTENU": {en: "CONTENTS", params: "", kind: "O", exemples: []string{"ECRIS CONTENU"}, descFr: "Retourne la liste de tous les mots connus (procédures et noms).", descEn: "Outputs the list of all known words (procedures and names)."},
	"IM":      {en: "PO", params: "mot", kind: "C", exemples: []string{"IM \"CARRE"}, descFr: "Imprime la définition de la procédure nommée mot.", descEn: "Prints out the definition of the procedure named word."},
	"IMTS":    {en: "POTS", params: "", kind: "C", exemples: []string{"IMTS"}, descFr: "Imprime les titres (ligne POUR) de toutes les procédures.", descEn: "Prints out the titles (TO line) of all procedures."},
	"IMNS":    {en: "PONS", params: "", kind: "C", exemples: []string{"IMNS"}, descFr: "Imprime tous les noms et leurs choses, sous forme DONNE.", descEn: "Prints out all names and their things, as MAKE statements."},
	"IMTOUT":  {en: "POALL", params: "", kind: "C", exemples: []string{"IMTOUT"}, descFr: "Imprime toutes les procédures (définitions complètes) puis tous les noms.", descEn: "Prints out all procedures (full definitions) then all names."},
	"EFP":     {en: "ERASE", enAliases: []string{"ER"}, params: "mot", kind: "C", exemples: []string{"EFP \"CARRE"}, descFr: "Efface la procédure nommée mot.", descEn: "Erases the procedure named word."},
	"EFN":     {en: "ERNAME", enAliases: []string{"ERN"}, params: "mot", kind: "C", exemples: []string{"EFN \"AGE"}, descFr: "Efface le nom (variable) mot.", descEn: "Erases the name (variable) word."},
	".EFT":    {en: "ERALL", params: "", kind: "C", exemples: []string{".EFT"}, descFr: "Efface tout l'espace de travail : toutes les procédures et tous les noms.", descEn: "Erases the whole workspace: all procedures and all names."},
	"PLACE":   {en: "NODES", params: "", kind: "O", exemples: []string{"ECRIS PLACE"}, descFr: "Retourne le nombre de cellules mémoire disponibles.", descEn: "Outputs the number of free memory cells."},
	"RECYCLE": {en: "RECYCLE", params: "", kind: "C", exemples: []string{"RECYCLE"}, descFr: "Récupère la mémoire inutilisée (sans effet : Go gère la mémoire).", descEn: "Reclaims unused memory (no effect: Go manages memory)."},

	// extensions
	"PUISSANCE":  {en: "POWER", params: "n1 n2", kind: "O", exemples: []string{"ECRIS PUISSANCE 2 10"}, descFr: "Retourne n1 élevé à la puissance n2.", descEn: "Outputs n1 raised to the power n2."},
	"ARRONDI":    {en: "ROUND", params: "n", kind: "O", exemples: []string{"ECRIS ARRONDI 3.6"}, descFr: "Retourne l'entier le plus proche de n.", descEn: "Outputs the nearest integer to n."},
	"TRONQUE":    {en: "TRUNCATE", params: "n", kind: "O", exemples: []string{"ECRIS TRONQUE 3.9"}, descFr: "Retourne la partie entière de n (troncature vers zéro).", descEn: "Outputs the integer part of n (truncated toward zero)."},
	"MOINS":      {en: "MINUS", params: "n", kind: "O", exemples: []string{"ECRIS MOINS 5"}, descFr: "Retourne l'opposé de n (-n).", descEn: "Outputs the negation of n (-n)."},
	"TANGENTE":   {en: "TAN", frAliases: []string{"TAN"}, params: "n", kind: "O", exemples: []string{"ECRIS TAN 45"}, descFr: "Tangente de n (n en degrés).", descEn: "Tangent of n (n in degrees)."},
	"INVERSE":    {en: "REVERSE", params: "obj", kind: "O", exemples: []string{"ECRIS INVERSE [ A B C ]"}, descFr: "Retourne la liste (ou le mot) avec ses éléments en ordre inverse.", descEn: "Outputs the list (or word) with its elements in reverse order."},
	"TRIE":       {en: "SORT", params: "liste", kind: "O", exemples: []string{"ECRIS TRIE [ 10 2 33 4 ]", "ECRIS TRIE [ POMME CERISE BANANE ]", "DONNE \"L [ 3 1 2 ] DONNE \"M TRIE :L MONTRE ( LISTE :L :M )", "DONNE \"T { 3 1 2 } DONNE \"C TRIE :T MONTRE ( LISTE :T :C )", "ECRIS INVERSE TRIE [ 10 2 33 4 ]", "ECRIS ( TRIE [ 10 2 33 4 ] [ 0 - :? ] )", "ECRIS ( TRIE [ POMME KIWI ANANAS ] [ COMPTE :? ] )", "MONTRE ( TRIE [ [ LEA 15 ] [ TOM 9 ] [ ZOE 12 ] ] [ DER :? ] )", "MONTRE ( TRIE [ [ LEA 15 ] [ TOM 9 ] [ ZOE 12 ] ] [ 0 - DER :? ] )", "MONTRE ( TRIE [ [ LEA 12 ] [ TOM 15 ] [ ANA 12 ] ] [ LISTE ( 0 - DER :? ) PREM :? ] )", "MONTRE ( TRIE FREQUENCES [ A B A C A B ] [ 0 - DER :? ] )"}, descFr: "Retourne une copie triée de liste, du plus petit au plus grand : d'abord les nombres, par valeur (2 avant 10), puis les mots, par ordre alphabétique (les lettres accentuées, comme É, passent après Z). La liste de départ ne change pas. Pour afficher le résultat, ECRIS TRIE :L suffit ; pour le garder, rangez-le dans une variable : DONNE \"L TRIE :L. TRIE accepte aussi un tableau : DONNE \"C TRIE :T crée un autre tableau, trié, et laisse T intact, alors que ORDONNE :T trie le tableau T lui-même. Pour trier selon un autre critère, on ajoute une clé entre crochets et on entoure le tout de parenthèses : (TRIE :L [ COMPTE :? ]). Les parenthèses sont obligatoires : sans elles, TRIE ne lit que la liste et la clé reste en trop (QUE FAIRE DE...). Dans la clé, :? représente tour à tour chaque élément entier. Si l'élément est [ LEA 15 ], DER :? vaut 15 : avec [ DER :? ], TRIE compare donc les notes, mais retourne les paires complètes. Les éléments sont rangés selon leur clé, de la plus petite à la plus grande. Clés utiles : [ 0 - :? ] range des nombres du plus grand au plus petit (on trie leurs opposés), comme INVERSE TRIE ; [ COMPTE :? ] range des mots du plus court au plus long ; [ DER :? ] range des paires [ NOM NOTE ] selon la note, et [ 0 - DER :? ] de la plus grande note à la plus petite ; [ PREM :? ] les range par nom ; [ LISTE ( 0 - DER :? ) PREM :? ] trie par note décroissante, puis par nom à note égale. Le dernier exemple classe les paires [ ÉLÉMENT NOMBRE ] de FREQUENCES, du plus fréquent au moins fréquent. À égalité de clé, les éléments gardent leur ordre de départ.", descEn: "Outputs a sorted copy of list, from smallest to largest: numbers first, by value (2 before 10), then words, in alphabetical order (accented letters, such as É, come after Z). The original list does not change. To display the result, PRINT SORT :L is enough; to keep it, store it in a variable: MAKE \"L SORT :L. SORT also accepts an array: MAKE \"C SORT :T creates another array, sorted, and leaves T untouched, whereas SORTARRAY :T sorts the array T itself. To sort by another criterion, add a key in brackets and put parentheses around the whole: (SORT :L [ COUNT :? ]). The parentheses are required: without them, SORT only reads the list and the key is left over (YOU DON'T SAY WHAT TO DO WITH...). In the key, :? stands for each whole member in turn. If the member is [ LEA 15 ], LAST :? is 15: with [ LAST :? ], SORT compares the marks, but outputs the whole pairs. Members are put in order of their key, from smallest to largest. Useful keys: [ 0 - :? ] puts numbers from largest to smallest (their opposites are sorted), like REVERSE SORT; [ COUNT :? ] puts words from shortest to longest; [ LAST :? ] puts pairs [ NAME MARK ] in order of the mark, and [ 0 - LAST :? ] from the highest mark to the lowest; [ FIRST :? ] puts them in order of the name; [ LIST ( 0 - LAST :? ) FIRST :? ] sorts by decreasing mark, then by name for equal marks. The last example ranks the [ MEMBER COUNT ] pairs of FREQUENCIES, from the most frequent to the least frequent. On equal keys, members keep their original order."},
	"ORDONNE":    {en: "SORTARRAY", params: "tableau", kind: "C", exemples: []string{"DONNE \"T { 5 2 8 } ORDONNE :T MONTRE :T", "DONNE \"T { 5 2 8 } ORDONNE :T ECRIS ITEM 1 :T", "DONNE \"T { 5 2 8 } ( ORDONNE :T [ 0 - :? ] ) MONTRE :T", "DONNE \"T { 3 1 2 } DONNE \"C TRIE :T MONTRE ( LISTE :T :C )", "DONNE \"T LISTEVERSTABLEAU [ POMME KIWI ANANAS ] ( ORDONNE :T [ COMPTE :? ] ) MONTRE :T", "DONNE \"T { [ LEA 15 ] [ TOM 9 ] [ ZOE 12 ] } ( ORDONNE :T [ DER :? ] ) ECRIS ITEM 1 :T"}, descFr: "Trie un tableau sur place : ses cases sont rangées du plus petit au plus grand (les nombres par valeur, puis les mots par ordre alphabétique, les lettres accentuées passant après Z), et c'est le tableau lui-même qui change. ORDONNE est une commande : elle ne retourne rien. On écrit donc simplement ORDONNE :T, puis on regarde le tableau avec MONTRE ou ITEM ; DONNE \"X ORDONNE :T est une erreur (PAS ASSEZ DE DONNEES POUR DONNE), puisque rien n'est retourné. Pour un tableau, on a le choix : ORDONNE :T trie le tableau T lui-même, alors que DONNE \"C TRIE :T crée un autre tableau, trié, et laisse T intact (quatrième exemple). Si deux variables désignent le même tableau (après DONNE \"U :T), ORDONNE :T change aussi ce que montre :U. Une liste se change en tableau avec LISTEVERSTABLEAU. Sur de très grandes quantités, ORDONNE est plus rapide que TRIE. Comme pour TRIE, on peut ajouter une clé, entre parenthèses : (ORDONNE :T [ COMPTE :? ]). Dans la clé, :? représente tour à tour chaque case : [ 0 - :? ] range du plus grand au plus petit, [ COMPTE :? ] des mots par longueur, [ DER :? ] des paires selon leur second élément. À égalité de clé, les cases gardent leur ordre de départ.", descEn: "Sorts an array in place: its slots are put from smallest to largest (numbers by value, then words in alphabetical order, accented letters coming after Z), and the array itself changes. SORTARRAY is a command: it outputs nothing. So you simply write SORTARRAY :T, then look at the array with SHOW or ITEM; MAKE \"X SORTARRAY :T is an error (NOT ENOUGH INPUTS TO MAKE), since nothing is output. For an array, you can choose: SORTARRAY :T sorts the array T itself, whereas MAKE \"C SORT :T creates another array, sorted, and leaves T untouched (fourth example). If two variables refer to the same array (after MAKE \"U :T), SORTARRAY :T also changes what :U shows. A list becomes an array with LISTTOARRAY. On very large amounts of data, SORTARRAY is faster than SORT. As for SORT, you can add a key, in parentheses: (SORTARRAY :T [ COUNT :? ]). In the key, :? stands for each slot in turn: [ 0 - :? ] puts largest to smallest, [ COUNT :? ] words by length, [ LAST :? ] pairs by their second member. On equal keys, slots keep their original order."},
	"MAXIMUM":    {en: "MAXIMUM", frAliases: []string{"MAX"}, enAliases: []string{"MAX"}, params: "liste", kind: "O", exemples: []string{"ECRIS MAXIMUM [ 3 9 2 ]", "ECRIS ( MAXIMUM [ POMME KIWI ANANAS ] [ COMPTE :? ] )"}, descFr: "Retourne le plus grand élément de la liste (ou du tableau), dans l'ordre de TRIE. (MAXIMUM liste [clé]) retourne l'élément dont la clé est la plus grande (:? = l'élément) ; à égalité, le premier. Extension gologo.", descEn: "Outputs the largest member of the list (or array), in SORT order. (MAXIMUM list [key]) outputs the member whose key is the largest (:? = the member); on a tie, the first one. gologo extension."},
	"MINIMUM":    {en: "MINIMUM", frAliases: []string{"MIN"}, enAliases: []string{"MIN"}, params: "liste", kind: "O", exemples: []string{"ECRIS MINIMUM [ 3 9 2 ]", "ECRIS ( MINIMUM [ POMME KIWI ANANAS ] [ COMPTE :? ] )"}, descFr: "Retourne le plus petit élément de la liste (ou du tableau), dans l'ordre de TRIE. (MINIMUM liste [clé]) retourne l'élément dont la clé est la plus petite (:? = l'élément) ; à égalité, le premier. Extension gologo.", descEn: "Outputs the smallest member of the list (or array), in SORT order. (MINIMUM list [key]) outputs the member whose key is the smallest (:? = the member); on a tie, the first one. gologo extension."},
	"PI":         {en: "PI", params: "", kind: "O", exemples: []string{"ECRIS PI"}, descFr: "Retourne la constante pi (3.14159...).", descEn: "Outputs the constant pi (3.14159...)."},
	"OUEX":       {en: "XOR", params: "n1 n2", kind: "O", exemples: []string{"ECRIS OUEX 6 3"}, descFr: "Ou exclusif bit à bit de deux entiers positifs (OUEX 6 3 = 5).", descEn: "Bitwise exclusive-or of two non-negative integers (XOR 6 3 = 5)."},
	"ETBIT":      {en: "BITAND", params: "n1 n2", kind: "O", exemples: []string{"ECRIS ETBIT 12 10"}, descFr: "Et bit à bit de deux entiers. Un bit est un chiffre 0 ou 1 de l'écriture binaire (BINAIRE) ; ETBIT garde un 1 seulement là où les deux nombres en ont un : ETBIT 12 10 = 8, car 1100 et 1010 donnent 1000. (ETBIT n1 n2 n3 ...) pour plus de deux nombres. Un négatif s'écrit en complément à deux. Entiers exacts, même très grands. Extension gologo.", descEn: "Bitwise and of two integers. A bit is a 0 or 1 digit of the binary writing (BIN); BITAND keeps a 1 only where both numbers have one: BITAND 12 10 = 8, because 1100 and 1010 give 1000. (BITAND n1 n2 n3 ...) for more than two numbers. A negative number is in two's complement. Exact integers, even very large ones. gologo extension."},
	"OUBIT":      {en: "BITOR", params: "n1 n2", kind: "O", exemples: []string{"ECRIS OUBIT 12 10"}, descFr: "Ou bit à bit de deux entiers (OUBIT 12 10 = 14 : 1100 ou 1010 donnent 1110). (OUBIT n1 n2 n3 ...) pour plus de deux nombres. Entiers exacts, même très grands. Extension gologo.", descEn: "Bitwise or of two integers (BITOR 12 10 = 14: 1100 or 1010 give 1110). (BITOR n1 n2 n3 ...) for more than two numbers. Exact integers, even very large ones. gologo extension."},
	"NONBIT":     {en: "BITNOT", params: "n", kind: "O", exemples: []string{"ECRIS NONBIT 5"}, descFr: "Inverse tous les bits de l'entier n. Pour les nombres négatifs, GoLogo suit la convention du complément à deux ; retenez simplement que le résultat vaut - n - 1 (NONBIT 5 = -6). Extension gologo.", descEn: "Flips all the bits of the integer n. For negative numbers, GoLogo follows the two's complement convention; just remember that the result is - n - 1 (BITNOT 5 = -6). gologo extension."},
	"DECALE":     {en: "ASHIFT", params: "n rangs", kind: "O", exemples: []string{"ECRIS DECALE 1 10", "ECRIS DECALE 20 -2"}, descFr: "Décale les bits de l'entier n de rangs positions vers la gauche (n multiplié par 2 puissance rangs), ou vers la droite si rangs est négatif : si rangs vaut -k, n est divisé par 2 puissance k, en arrondissant vers le bas. Extension gologo.", descEn: "Shifts the bits of the integer n by rangs positions to the left (n times 2 to the power rangs), or to the right if rangs is negative: if rangs is -k, n is divided by 2 to the power k, rounding down. gologo extension."},
	"PGCD":       {en: "GCD", params: "n1 n2", kind: "O", exemples: []string{"ECRIS PGCD 12 18", "ECRIS ( PGCD [ 12 18 8 ] )"}, descFr: "Retourne le plus grand commun diviseur de deux entiers : le plus grand entier qui les divise tous les deux sans reste (toujours positif ou nul). (PGCD n1 n2 n3 ...) ou (PGCD liste) pour plus de deux nombres. Entiers exacts, même très grands. Extension gologo.", descEn: "Outputs the greatest common divisor of two integers: the largest integer that divides both without remainder (never negative). (GCD n1 n2 n3 ...) or (GCD list) for more than two numbers. Exact integers, even very large ones. gologo extension."},
	"PPCM":       {en: "LCM", params: "n1 n2", kind: "O", exemples: []string{"ECRIS PPCM 4 6", "ECRIS ( PPCM [ 4 6 10 ] )"}, descFr: "Retourne le plus petit commun multiple de deux entiers (0 si l'un vaut 0). (PPCM n1 n2 n3 ...) ou (PPCM liste) pour plus de deux nombres : par exemple le moment où plusieurs cycles de longueurs différentes se retrouvent tous au départ. Extension gologo.", descEn: "Outputs the least common multiple of two integers (0 if one of them is 0). (LCM n1 n2 n3 ...) or (LCM list) for more than two numbers: for example the moment when several cycles of different lengths are all back at the start. gologo extension."},
	"VERSBASE":   {en: "TOBASE", params: "n base", kind: "O", exemples: []string{"ECRIS VERSBASE 255 16", "ECRIS VERSBASE 255 8", "ECRIS ( VERSBASE 5 2 8 )"}, descFr: "Écrit l'entier n dans la base donnée (2 à 36), en majuscules : VERSBASE 255 16 donne FF. Avec une troisième donnée, entre parenthèses, (VERSBASE n base largeur) écrit au moins largeur chiffres en complétant par des zéros à gauche : (VERSBASE 5 2 8) donne 00000101. Un nombre plus long n'est jamais coupé ; le signe d'un nombre négatif ne compte pas dans la largeur. Pour relire le mot, voir DEPUISBASE ; pour les cas courants, HEXA, OCTAL et BINAIRE.", descEn: "Writes the integer n in the given base (2 to 36), in upper case: TOBASE 255 16 gives FF. With a third input, in parentheses, (TOBASE n base width) writes at least width digits, padding with zeros on the left: (TOBASE 5 2 8) gives 00000101. A longer number is never cut; the sign of a negative number does not count in the width. To read the word back, see FROMBASE; for the common cases, HEX, OCT and BIN."},
	"DEPUISBASE": {en: "FROMBASE", params: "mot base", kind: "O", exemples: []string{"ECRIS DEPUISBASE \"FF 16", "ECRIS DEPUISBASE \"777 8", "ECRIS DEPUISBASE \"00000101 2"}, descFr: "Lit le mot comme un nombre écrit dans la base donnée (2 à 36) et retourne sa valeur : DEPUISBASE \"FF 16 donne 255. Majuscules et minuscules sont acceptées, les zéros à gauche ignorés. Pour passer d'une base à une autre, combinez : HEXA DEPUISBASE \"11111111 2 donne FF.", descEn: "Reads the word as a number written in the given base (2 to 36) and outputs its value: FROMBASE \"FF 16 gives 255. Upper and lower case are accepted, leading zeros ignored. To go from one base to another, combine: HEX FROMBASE \"11111111 2 gives FF."},
	"HEXA":       {en: "HEX", params: "n", kind: "O", exemples: []string{"ECRIS HEXA 255", "ECRIS ( HEXA 10 2 )"}, descFr: "Montre l'entier n en hexadécimal (base 16, chiffres 0 à 9 puis A à F). Raccourci de VERSBASE n 16. (HEXA n largeur) écrit au moins largeur chiffres, avec des zéros à gauche : (HEXA 10 2) donne 0A. Pour revenir en décimal : DEPUISBASE \"FF 16.", descEn: "Shows the integer n in hexadecimal (base 16, digits 0 to 9 then A to F). Shorthand for TOBASE n 16. (HEX n width) writes at least width digits, with zeros on the left: (HEX 10 2) gives 0A. To go back to decimal: FROMBASE \"FF 16."},
	"OCTAL":      {en: "OCT", params: "n", kind: "O", exemples: []string{"ECRIS OCTAL 8", "ECRIS OCTAL 493", "ECRIS ( OCTAL 7 3 )"}, descFr: "Montre l'entier n en octal (base 8, chiffres 0 à 7). Raccourci de VERSBASE n 8. (OCTAL n largeur) écrit au moins largeur chiffres, avec des zéros à gauche : (OCTAL 7 3) donne 007. Pour revenir en décimal : DEPUISBASE \"755 8. Extension gologo.", descEn: "Shows the integer n in octal (base 8, digits 0 to 7). Shorthand for TOBASE n 8. (OCT n width) writes at least width digits, with zeros on the left: (OCT 7 3) gives 007. To go back to decimal: FROMBASE \"755 8. gologo extension."},
	"BINAIRE":    {en: "BIN", params: "n", kind: "O", exemples: []string{"ECRIS BINAIRE 10", "ECRIS ( BINAIRE 5 8 )"}, descFr: "Montre l'entier n en binaire (base 2, chiffres 0 et 1). Raccourci de VERSBASE n 2. (BINAIRE n largeur) écrit au moins largeur chiffres, avec des zéros à gauche : (BINAIRE 5 8) donne 00000101, un octet. Pour revenir en décimal : DEPUISBASE \"101 2.", descEn: "Shows the integer n in binary (base 2, digits 0 and 1). Shorthand for TOBASE n 2. (BIN n width) writes at least width digits, with zeros on the left: (BIN 5 8) gives 00000101, a byte. To go back to decimal: FROMBASE \"101 2."},
	"TANTQUE":    {en: "WHILE", params: "[cond] [instr]", kind: "C", exemples: []string{"TANTQUE [ :N > 0 ] [ AV 10 DONNE \"N :N - 1 ]"}, descFr: "Exécute instr tant que l'évaluation de cond rend VRAI (boucle while).", descEn: "Runs instr while cond evaluates to TRUE (while loop)."},
	"REPETEPOUR": {en: "FOR", params: "[var debut fin pas] [instr]", kind: "C", exemples: []string{"REPETEPOUR [ I 1 4 ] [ AV 50 TD 90 ]"}, descFr: "Boucle pour : var va de debut a fin (par pas, defaut 1) ; instr execute a chaque tour.", descEn: "For loop: var goes from start to end (by step, default 1); runs instr each time."},
	"SCENE":      {en: "SCENE", params: "[instr]", kind: "C", exemples: []string{"SCENE [ NETTOIE CARRE ]"}, exemplesEn: []string{"SCENE [ CLEAN SQUARE ]"}, descFr: "Dessine instr dans un tampon caché puis l'affiche d'un seul coup (double tampon). Évite le clignotement des animations qui font NETTOIE puis redessinent à chaque image. À utiliser autour du dessin d'une image dans une boucle.", descEn: "Draws instr in a hidden buffer, then shows it all at once (double buffering). Prevents flicker in animations that CLEAN then redraw every frame. Use it around the drawing of one frame inside a loop."},
	"LIS":        {en: "READ", params: "titre mot", kind: "C", exemples: []string{"LIS [ QUEL AGE AS-TU ] \"AGE"}, exemplesEn: []string{"READ [ HOW OLD ARE YOU ] \"AGE"}, descFr: "Affiche titre (une question) puis lit une saisie au clavier et la range dans la variable mot : un mot si on tape un seul mot, une liste si on en tape plusieurs. (Façon XLogo, ici en mode texte.)", descEn: "Displays title (a question) then reads keyboard input and stores it in variable word: a word for a single word, a list for several. (XLogo style, here in text mode.)"},
	"POURCHAQUE": {en: "FOREACH", params: "liste [instr]", kind: "C", exemples: []string{"POURCHAQUE [ 1 2 3 ] [ ECRIS :? ]", "DONNE \"MOT \"ABC POURCHAQUE :MOT [ ECRIS :? ]", "POURCHAQUE \"I [ 1 2 3 ] [ ECRIS :I ]"}, exemplesEn: []string{"FOREACH [ 1 2 3 ] [ PRINT :? ]", "MAKE \"WORD \"ABC FOREACH :WORD [ PRINT :? ]", "FOREACH \"I [ 1 2 3 ] [ PRINT :I ]"}, descFr: "Exécute instr pour chaque élément d'une liste, chaque case d'un tableau (par exemple les lignes d'une grille) ou chaque caractère d'un mot. Deux formes. La forme courte POURCHAQUE liste [instr] met l'élément courant dans :?. Sa liste peut être écrite telle quelle ou venir d'une variable ou d'une expression, et ce peut aussi être un mot : POURCHAQUE :MOT [ ECRIS :? ] écrit les lettres du mot, une par ligne, et POURCHAQUE LISFICHIER \"TEXTE.TXT \"TEXTE [ ... ] parcourt le texte d'un fichier caractère par caractère. La forme XLogo POURCHAQUE \"var liste-ou-mot [instr] donne un nom à l'élément courant (:var) : c'est le guillemet \" devant le premier mot qui l'annonce. Un mot entre guillemets suivi d'une seule liste reste la forme courte : POURCHAQUE \"ABC [ ECRIS :? ] écrit A, B et C.", descEn: "Runs instr for each member of a list, each cell of an array (for example the rows of a grid) or each character of a word. Two forms. The short form FOREACH list [instr] puts the current item in :?. Its list can be written as is or come from a variable or an expression, and it can also be a word: FOREACH :WORD [ PRINT :? ] prints the letters of the word, one per line, and FOREACH READFILE \"TEXT.TXT \"TEXT [ ... ] walks through the text of a file character by character. The XLogo form FOREACH \"var list-or-word [instr] gives a name to the current item (:var): the quote \" before the first word announces it. A quoted word followed by a single list stays the short form: FOREACH \"ABC [ PRINT :? ] prints A, B and C."},
	"APPLIQUE":   {en: "MAP", params: "liste [expr]", kind: "O", exemples: []string{"ECRIS APPLIQUE [ 1 2 3 ] [ :? * :? ]"}, descFr: "Retourne la liste des résultats du gabarit appliqué à chaque élément (:? = élément).", descEn: "Outputs the list of the template's results applied to each member (:? = member)."},
	"FILTRE":     {en: "FILTER", params: "liste [pred]", kind: "O", exemples: []string{"ECRIS FILTRE [ 1 2 3 4 ] [ :? > 2 ]"}, descFr: "Retourne les éléments de liste pour lesquels le prédicat (:?) est VRAI.", descEn: "Outputs the members of list for which the predicate (:?) is TRUE."},
	"TROUVE":     {en: "FIND", params: "liste [condition]", kind: "O", exemples: []string{"ECRIS TROUVE [ 3 8 12 ] [ :? > 5 ]", "MONTRE TROUVE [ 1 2 ] [ :? > 5 ]", "ECRIS TROUVE INTERVALLE 1 100 [ ( :? * :? ) > 50 ]", "ECRIS TROUVE [ POMME KIWI ANANAS ] [ ( COMPTE :? ) = 4 ]"}, descFr: "Retourne le premier élément de la liste (ou du tableau) pour lequel la condition entre crochets est VRAI ; dans la condition, :? est l'élément. Si aucun ne convient, retourne la liste vide [ ]. TROUVE s'arrête au premier élément trouvé : les suivants ne sont pas examinés, ce qui compte quand la condition est longue à calculer. Avec INTERVALLE, il cherche le plus petit nombre qui convient, comme dans le troisième exemple : le plus petit entier dont le carré dépasse 50. Pour garder tous les éléments qui conviennent, voir FILTRE. Extension gologo.", descEn: "Outputs the first member of the list (or array) for which the condition in brackets is TRUE; in the condition, :? is the member. If none fits, outputs the empty list [ ]. FIND stops at the first member found: the next ones are not looked at, which matters when the condition takes long to compute. With RANGE, it looks for the smallest number that fits, as in the third example: the smallest integer whose square is over 50. To keep all the members that fit, see FILTER. gologo extension."},
	"INTERVALLE": {en: "RANGE", params: "debut fin", kind: "O", exemples: []string{"MONTRE INTERVALLE 1 5", "MONTRE ( INTERVALLE 0 10 5 )", "MONTRE ( INTERVALLE 5 1 -1 )", "ECRIS SOMME INTERVALLE 1 100"}, descFr: "Retourne la liste des entiers de debut à fin, compris : INTERVALLE 1 5 donne [ 1 2 3 4 5 ]. Entre parenthèses, un troisième nombre donne le pas : ( INTERVALLE 0 10 5 ) donne [ 0 5 10 ], et un pas négatif compte à rebours. Si fin est avant debut dans le sens du pas, la liste est vide ; un pas de 0 est une erreur. Pratique avec POURCHAQUE, APPLIQUE, FILTRE, SOMME ou TROUVE. La liste est construite en entier, avec un million d'éléments au plus : au-delà, REPETEPOUR parcourt les mêmes nombres sans construire de liste. Extension gologo.", descEn: "Outputs the list of the integers from debut to fin, both included: RANGE 1 5 gives [ 1 2 3 4 5 ]. In parentheses, a third number gives the step: ( RANGE 0 10 5 ) gives [ 0 5 10 ], and a negative step counts down. If fin is before debut in the direction of the step, the list is empty; a step of 0 is an error. Handy with FOREACH, MAP, FILTER, SUM or FIND. The whole list is built, with at most one million members: beyond that, FOR goes through the same numbers without building a list. gologo extension."},
	"PAIRES":     {en: "PAIRS", params: "liste", kind: "O", exemples: []string{"MONTRE PAIRES [ 1 2 3 ]", "MONTRE PAIRES [ A ]", "ECRIS COMPTE PAIRES INTERVALLE 1 10", "ECRIS COMPTE FILTRE PAIRES [ 1 5 3 7 ] [ ( SOMME :? ) = 8 ]"}, descFr: "Retourne la liste de toutes les paires [ a b ] d'éléments pris à deux positions différentes de la liste, a venant avant b : PAIRES [ 1 2 3 ] donne [ [ 1 2 ] [ 1 3 ] [ 2 3 ] ]. Une liste de n éléments donne n × (n - 1) / 2 paires ; une liste vide ou d'un seul élément donne la liste vide. Deux éléments égaux forment quand même une paire : PAIRES [ 1 1 ] donne [ [ 1 1 ] ]. Accepte aussi un tableau. Pratique pour comparer chaque élément à tous les autres sans écrire deux boucles imbriquées, comme dans le dernier exemple, qui compte les paires dont la somme vaut 8. Un million de paires au plus, soit environ 1400 éléments. Extension gologo.", descEn: "Outputs the list of all the pairs [ a b ] of members taken at two different positions of the list, a coming before b: PAIRS [ 1 2 3 ] gives [ [ 1 2 ] [ 1 3 ] [ 2 3 ] ]. A list of n members gives n × (n - 1) / 2 pairs; an empty list or a list of one member gives the empty list. Two equal members still make a pair: PAIRS [ 1 1 ] gives [ [ 1 1 ] ]. Also accepts an array. Handy to compare each member with all the others without writing two nested loops, as in the last example, which counts the pairs whose sum is 8. At most one million pairs, about 1400 members. gologo extension."},
	"REDUIS":     {en: "REDUCE", params: "liste [expr]", kind: "O", exemples: []string{"ECRIS REDUIS [ 1 2 3 4 ] [ :?1 + :?2 ]"}, descFr: "Replie la liste en une valeur : :?1 = accumulateur, :?2 = élément courant.", descEn: "Folds the list into one value: :?1 = accumulator, :?2 = current member."},

	// regrouper, compter, memoriser
	"REGROUPE":   {en: "GROUPBY", params: "liste [clé]", kind: "O", exemples: []string{"MONTRE REGROUPE [ POMME KIWI ANANAS FIGUE ] [ COMPTE :? ]"}, descFr: "Range les éléments de la liste par clé (:? = l'élément) et retourne les groupes [ [ clé1 [ éléments... ] ] [ clé2 [ ... ] ] ... ], dans l'ordre où chaque clé apparaît. Deux clés du même groupe sont toujours égales pour EGAL? : majuscules et minuscules confondues, nombres par leur valeur (7 et 7.0 pareils, mais pas le mot \"007). Un booléen reste à part des mots VRAI et TRUE, et un tableau donné seul ne vaut que lui-même. Extension gologo.", descEn: "Groups the members of the list that have the same key (:? = the member) and outputs the groups [ [ key1 [ members... ] ] [ key2 [ ... ] ] ... ], in the order each key appears. Two keys of the same group are always equal for EQUALP: upper and lower case alike, numbers by value (7 and 7.0 alike, but not the word \"007). A boolean stays apart from the words TRUE and VRAI, and an array given alone only equals itself. gologo extension."},
	"FREQUENCES": {en: "FREQUENCIES", params: "liste", kind: "O", exemples: []string{"MONTRE FREQUENCES [ A B A C A ]", "MONTRE FREQUENCES \"BANANE"}, descFr: "Compte combien de fois chaque élément apparaît dans la liste (ou le tableau) et retourne [ [ élément nombre ] ... ], dans l'ordre d'apparition. Sur un mot, compte ses caractères. Majuscules et minuscules sont confondues, comme pour EGAL?. Extension gologo.", descEn: "Counts how many times each member appears in the list (or array) and outputs [ [ member count ] ... ], in order of appearance. On a word, counts its characters. Upper and lower case are the same, as for EQUALP. gologo extension."},
	"MEMORISE":   {en: "MEMOIZE", params: "nom clé [expr]", kind: "O", exemples: []string{"ECRIS MEMORISE \"CARRES 12 [ 12 * 12 ]", "REPETE 3 [ DONNE \"X MEMORISE \"C 1 [ COMPTEUR ] ] ECRIS :X"}, descFr: "Un cache est une réserve de résultats déjà calculés. MEMORISE retourne la valeur déjà calculée pour clé dans le cache nommé nom ; sinon il calcule l'expression, la garde dans le cache et la retourne : MEMORISE \"CARRES 12 [ 12 * 12 ] calcule et garde 144, puis le même appel reprend 144 sans recalculer. Dans une procédure récursive, chaque cas n'est alors calculé qu'une fois : POUR FIB :N SI :N < 2 [ RENDS :N ] RENDS MEMORISE \"FIB :N [ ( FIB :N - 1 ) + ( FIB :N - 2 ) ] FIN calcule FIB 90 instantanément. Pour utiliser les valeurs de deux variables comme clé, construisez la liste avec ( LISTE :X :Y ) : dans [ :X :Y ], ce sont les noms :X et :Y qui seraient gardés, pas leurs valeurs. Une erreur n'est pas gardée. Vider le cache avec VIDEMEMO avant de traiter d'autres données. Extension gologo.", descEn: "A cache is a store of results already computed. MEMOIZE outputs the value already computed for key in the cache named nom; otherwise it computes the expression, keeps it in the cache and outputs it: MEMOIZE \"SQUARES 12 [ 12 * 12 ] computes and keeps 144, then the same call takes back 144 without computing again. In a recursive procedure, each case is then computed only once: TO FIB :N IF :N < 2 [ OUTPUT :N ] OUTPUT MEMOIZE \"FIB :N [ ( FIB :N - 1 ) + ( FIB :N - 2 ) ] END computes FIB 90 instantly. To use the values of two variables as a key, build the list with ( LIST :X :Y ): in [ :X :Y ], the names :X and :Y would be kept, not their values. An error is not kept. Empty the cache with CLEARMEMO before working on other data. gologo extension."},
	"VIDEMEMO":   {en: "CLEARMEMO", params: "nom", kind: "C", exemples: []string{"VIDEMEMO \"FIB"}, descFr: "Vide le cache nommé nom de MEMORISE : les valeurs seront recalculées. RAZ vide tous les caches. Extension gologo.", descEn: "Empties the MEMOIZE cache named nom: the values will be computed again. RESET empties every cache. gologo extension."},

	// combinaisons, ensembles nommes, recherche estimee, temps
	"MILLISECONDES":    {en: "MILLISECONDS", params: "", kind: "O", exemples: []string{"DONNE \"T0 MILLISECONDES", "REPETE 360 [ AV 1 TD 1 ] DONNE \"DUREE MILLISECONDES - :T0"}, exemplesEn: []string{"MAKE \"T0 MILLISECONDS", "REPEAT 360 [ FD 1 RT 1 ] MAKE \"TIME.TAKEN MILLISECONDS - :T0"}, descFr: "Retourne le nombre de millisecondes (millièmes de seconde) écoulées depuis le démarrage de GoLogo. Seule la différence entre deux lectures a un sens : on note MILLISECONDES dans une variable avant un morceau de programme, et MILLISECONDES - :T0 après donne sa durée, comme dans les exemples. ECRIS TEXTEDUREE MILLISECONDES - :T0 l'affiche en minutes, secondes et millisecondes. Cette horloge ne fait qu'avancer : elle ne saute pas au changement d'heure ni à minuit. Pour l'heure du jour, voir HEURE. Extension gologo.", descEn: "Outputs the number of milliseconds (thousandths of a second) since GoLogo started. Only the difference between two readings makes sense: you store MILLISECONDS in a variable before a piece of program, and MILLISECONDS - :T0 after it gives its duration, as in the examples. PRINT DURATIONTEXT MILLISECONDS - :T0 shows it in minutes, seconds and milliseconds. This clock only moves forward: it does not jump when the clock changes or at midnight. For the time of day, see TIME. gologo extension."},
	"CHRONOMETRE":      {en: "STOPWATCH", params: "liste", kind: "O", exemples: []string{"DONNE \"D CHRONOMETRE [ REPETE 360 [ AV 1 TD 1 ] ]"}, exemplesEn: []string{"MAKE \"D STOPWATCH [ REPEAT 360 [ FD 1 RT 1 ] ]"}, descFr: "Exécute la liste d'instructions et retourne sa durée en millisecondes. Si la liste rend une valeur, par exemple CHRONOMETRE [ CHEMINCOUT ... ], elle est oubliée : seule la durée compte. Pratique pour comparer deux façons de faire le même calcul : ECRIS CHRONOMETRE [ ... ] pour chacune. Une erreur ou un STOP dans la liste passe comme avec EXEC, sans durée. La durée dépend de l'ordinateur et de ce qu'il fait en même temps : mesurez plusieurs fois avant de conclure. Extension gologo.", descEn: "Runs the list of instructions and outputs how long it took, in milliseconds. If the list outputs a value, for example STOPWATCH [ CHEAPESTPATH ... ], it is forgotten: only the duration counts. Handy to compare two ways of doing the same computation: PRINT STOPWATCH [ ... ] for each. An error or a STOP in the list goes through as with RUN, without a duration. The duration depends on the computer and on what else it is doing: measure several times before concluding. gologo extension."},
	"TEXTEDUREE":       {en: "DURATIONTEXT", params: "ms", kind: "O", exemples: []string{"ECRIS TEXTEDUREE 83456", "ECRIS TEXTEDUREE 3723004", "MONTRE TEXTEDUREE 42"}, exemplesEn: []string{"PRINT DURATIONTEXT 83456", "PRINT DURATIONTEXT 3723004", "SHOW DURATIONTEXT 42"}, descFr: "Retourne la durée ms (en millisecondes) en heures, minutes, secondes et millisecondes, sous forme de liste : TEXTEDUREE 83456 donne [ 1 MIN 23 S 456 MS ]. La liste commence à la plus grande unité utile. Les millièmes en trop d'un nombre décimal sont ignorés ; une durée négative est une erreur. Pour un mot comme 00:01:23.456, voir DUREEHMS. Pour faire le calcul soi-même : QUOT :MS 60000 donne les minutes, QUOT RESTE :MS 60000 1000 les secondes, RESTE :MS 1000 les millisecondes. Extension gologo.", descEn: "Outputs the duration ms (in milliseconds) in hours, minutes, seconds and milliseconds, as a list: DURATIONTEXT 83456 gives [ 1 MIN 23 S 456 MS ]. The list starts at the largest useful unit. The extra fraction of a decimal number is ignored; a negative duration is an error. For a word like 00:01:23.456, see DURATIONHMS. To do the computation yourself: INTQUOTIENT :MS 60000 gives the minutes, INTQUOTIENT REMAINDER :MS 60000 1000 the seconds, REMAINDER :MS 1000 the milliseconds. gologo extension."},
	"DUREEHMS":         {en: "DURATIONHMS", params: "ms", kind: "O", exemples: []string{"ECRIS DUREEHMS 83456", "ECRIS DUREEHMS 3723004", "ECRIS DUREEHMS 108000000"}, exemplesEn: []string{"PRINT DURATIONHMS 83456", "PRINT DURATIONHMS 3723004", "PRINT DURATIONHMS 108000000"}, descFr: "Retourne la durée ms (en millisecondes) sous forme d'un mot heures:minutes:secondes.millièmes, comme sur un chronomètre : DUREEHMS 83456 donne 00:01:23.456. Les heures ont au moins deux chiffres et continuent après 24 : huit heures donnent 08:00:00.000, trente heures 30:00:00.000. Les millièmes en trop d'un nombre décimal sont ignorés ; une durée négative est une erreur. Typiquement : ECRIS DUREEHMS MILLISECONDES - :T0. Pour une liste dont on peut prendre les morceaux, voir TEXTEDUREE. Extension gologo.", descEn: "Outputs the duration ms (in milliseconds) as a word hours:minutes:seconds.thousandths, as on a stopwatch: DURATIONHMS 83456 gives 00:01:23.456. Hours have at least two digits and keep counting after 24: eight hours give 08:00:00.000, thirty hours 30:00:00.000. The extra fraction of a decimal number is ignored; a negative duration is an error. Typically: PRINT DURATIONHMS MILLISECONDS - :T0. For a list you can take apart, see DURATIONTEXT. gologo extension."},
	"HEURE":            {en: "TIME", params: "", kind: "O", exemples: []string{"DONNE \"H HEURE", "DONNE \"MINUTES ( 60 * PREM HEURE ) + ITEM 2 HEURE"}, exemplesEn: []string{"MAKE \"H TIME", "MAKE \"MINUTES ( 60 * FIRST TIME ) + ITEM 2 TIME"}, descFr: "Retourne l'heure de l'ordinateur sous forme de liste [ heures minutes secondes ] : ECRIS HEURE affiche par exemple 14 32 5. PREM HEURE donne les heures, DER HEURE les secondes. Pratique pour dessiner une horloge avec la tortue. Pour mesurer une durée, MILLISECONDES et CHRONOMETRE sont plus précis. Extension gologo.", descEn: "Outputs the computer's time of day as a list [ hours minutes seconds ]: PRINT TIME shows for example 14 32 5. FIRST TIME gives the hours, LAST TIME the seconds. Handy to draw a clock with the turtle. To measure a duration, MILLISECONDS and STOPWATCH are more precise. gologo extension."},
	"DATE":             {en: "DATE", params: "", kind: "O", exemples: []string{"DONNE \"J DATE", "DONNE \"ANNEE DER DATE"}, exemplesEn: []string{"MAKE \"D DATE", "MAKE \"YEAR LAST DATE"}, descFr: "Retourne la date de l'ordinateur sous forme de liste [ jour mois année ], dans cet ordre quelle que soit la langue : ECRIS DATE affiche par exemple 5 12 2026. Extension gologo.", descEn: "Outputs the computer's date as a list [ day month year ], in this order whatever the language: PRINT DATE shows for example 5 12 2026. gologo extension."},
	"CHEMINESTIME":     {en: "ASTARPATH", params: "depart [successeurs] [but] [estimation]", kind: "O", exemples: []string{"ECRIS PREM CHEMINCOUT [ 1 1 ] [ APPLIQUE VOISINS :? [ 20 20 ] [ LISTE :? 1 ] ] [ :? = [ 20 20 ] ] ECRIS EXPLORES", "ECRIS PREM CHEMINESTIME [ 1 1 ] [ APPLIQUE VOISINS :? [ 20 20 ] [ LISTE :? 1 ] ] [ :? = [ 20 20 ] ] [ ( 20 - PREM :? ) + ( 20 - DER :? ) ] ECRIS EXPLORES"}, exemplesEn: []string{"PRINT FIRST CHEAPESTPATH [ 1 1 ] [ MAP NEIGHBORS :? [ 20 20 ] [ LIST :? 1 ] ] [ :? = [ 20 20 ] ] PRINT EXPLORED", "PRINT FIRST ASTARPATH [ 1 1 ] [ MAP NEIGHBORS :? [ 20 20 ] [ LIST :? 1 ] ] [ :? = [ 20 20 ] ] [ ( 20 - FIRST :? ) + ( 20 - LAST :? ) ] PRINT EXPLORED"}, descFr: "Comme CHEMINCOUT, retourne [ cout chemin ] : le chemin le moins coûteux de depart jusqu'au premier état qui vérifie le but, ou la liste vide s'il n'y en a pas. La quatrième liste est une estimation : pour l'état :?, à peu près ce qu'il reste à payer pour atteindre le but (un entier positif ou nul). CHEMINESTIME examine d'abord les états qui semblent les plus près du but : c'est l'algorithme A* (prononcer « A étoile »). Les exemples cherchent un chemin à travers une grille vide de 20 sur 20, de la case [ 1 1 ] à la case [ 20 20 ], chaque pas coûtant 1. L'estimation est le nombre de pas qui restent si rien ne gêne : ( 20 - PREM :? ) + ( 20 - DER :? ). Les deux primitives trouvent un chemin de 38 pas, mais CHEMINCOUT examine les 400 cases, CHEMINESTIME seulement 39 : EXPLORES donne ce nombre après chaque recherche. Si l'estimation ne dépasse jamais le vrai coût restant, le chemin trouvé est le moins coûteux, comme avec CHEMINCOUT. Une estimation de 0 partout redonne CHEMINCOUT ; une estimation trop forte peut rendre un chemin plus cher. Extension gologo.", descEn: "Like CHEAPESTPATH, outputs [ cost path ]: the cheapest path from depart to the first state that satisfies the goal, or the empty list if there is none. The fourth list is an estimate: for the state :?, roughly what is left to pay to reach the goal (an integer, zero or more). ASTARPATH looks first at the states that seem nearest to the goal: this is the A* algorithm (say \"A star\"). The examples look for a path across an empty 20 by 20 grid, from cell [ 1 1 ] to cell [ 20 20 ], each step costing 1. The estimate is the number of steps left if nothing is in the way: ( 20 - FIRST :? ) + ( 20 - LAST :? ). Both primitives find a path of 38 steps, but CHEAPESTPATH looks at all 400 cells, ASTARPATH only 39: EXPLORED gives this number after each search. If the estimate is never more than the real cost left, the path found is the cheapest, as with CHEAPESTPATH. An estimate of 0 everywhere gives CHEAPESTPATH back; an estimate that is too high can output a more expensive path. gologo extension."},
	"EXPLORES":         {en: "EXPLORED", params: "", kind: "O", exemples: []string{"ECRIS COMPTE CHEMIN 1 [ LISTE :? + 1 :? * 2 ] [ :? = 10 ] ECRIS EXPLORES"}, exemplesEn: []string{"PRINT COUNT PATH 1 [ LIST :? + 1 :? * 2 ] [ :? = 10 ] PRINT EXPLORED"}, descFr: "Retourne le nombre d'états examinés par la dernière recherche : ACCESSIBLES, CHEMIN, CHEMINCOUT ou CHEMINESTIME. Un état est examiné quand la recherche le prend pour regarder s'il est le but, puis chercher ses successeurs. Pratique pour comparer le travail de deux méthodes qui trouvent le même chemin, comme CHEMINCOUT et CHEMINESTIME. Vaut 0 avant toute recherche et après RAZ. Extension gologo.", descEn: "Outputs the number of states looked at by the last search: REACHABLE, PATH, CHEAPESTPATH or ASTARPATH. A state is looked at when the search takes it to check whether it is the goal, then to find its successors. Handy to compare the work of two methods that find the same path, such as CHEAPESTPATH and ASTARPATH. It is 0 before any search and after RESET. gologo extension."},
	"PRODUITCARTESIEN": {en: "CARTESIAN", params: "liste n", kind: "O", exemples: []string{"MONTRE PRODUITCARTESIEN [ A B ] 2", "MONTRE ( PRODUITCARTESIEN [ 1 2 ] [ X Y ] )", "MONTRE PRODUITCARTESIEN [ A B ] 0", "ECRIS COMPTE FILTRE PRODUITCARTESIEN INTERVALLE 1 6 2 [ ( SOMME :? ) = 7 ]"}, descFr: "Retourne la liste de tous les n-uplets formés d'éléments de la liste : PRODUITCARTESIEN [ A B ] 2 donne [ [ A A ] [ A B ] [ B A ] [ B B ] ], tous les mots de 2 lettres écrits avec A et B. Avec plusieurs listes entre parenthèses, chaque n-uplet prend un élément de chaque liste : ( PRODUITCARTESIEN [ 1 2 ] [ X Y ] ) donne [ [ 1 X ] [ 1 Y ] [ 2 X ] [ 2 Y ] ] ; sans parenthèses, deux listes suffisent. Les n-uplets sont dans l'ordre du dictionnaire, le dernier élément change le plus vite. Avec n = 0, le résultat est [ [ ] ] : un seul n-uplet, vide. Accepte aussi des tableaux. Pratique pour essayer toutes les combinaisons, comme dans le dernier exemple, qui compte les lancers de deux dés dont la somme fait 7. Un million de n-uplets au plus. Extension gologo.", descEn: "Outputs the list of all the tuples made of members of the list: CARTESIAN [ A B ] 2 gives [ [ A A ] [ A B ] [ B A ] [ B B ] ], all the 2-letter words written with A and B. With several lists in parentheses, each tuple takes one member of each list: ( CARTESIAN [ 1 2 ] [ X Y ] ) gives [ [ 1 X ] [ 1 Y ] [ 2 X ] [ 2 Y ] ]; without parentheses, two lists are enough. The tuples are in dictionary order, the last member changes fastest. With n = 0, the result is [ [ ] ]: one tuple, empty. Also accepts arrays. Handy to try all the combinations, as in the last example, which counts the throws of two dice whose sum is 7. At most one million tuples. gologo extension."},
	"AJOUTEENSEMBLE":   {en: "SETADD", params: "nom valeur", kind: "C", exemples: []string{"AJOUTEENSEMBLE \"VUS [ 2 3 ]", "AJOUTEENSEMBLE \"VUS 7 AJOUTEENSEMBLE \"VUS 7.0 ECRIS TAILLEENSEMBLE \"VUS"}, descFr: "Ajoute valeur à l'ensemble nommé nom, qui est créé s'il n'existe pas. Un ensemble ne garde pas de doublon : si la valeur y est déjà, rien ne change. Majuscules et minuscules sont confondues (\"POMME et \"pomme sont la même valeur), 7 et 7.0 aussi ; une liste comme [ 2 3 ] est une seule valeur, égale à une autre liste de mêmes éléments ; un tableau n'est égal qu'à lui-même. Une liste qui contient un tableau est gardée telle qu'elle est au moment de l'ajout : changer ensuite le tableau avec FIXEITEM ne change pas l'ensemble. DANSENSEMBLE? dit ensuite en un temps constant si une valeur y est, même parmi des centaines de milliers : c'est la bonne façon de retenir les positions déjà visitées dans un parcours. Les ensembles sont globaux, comme les listes de propriétés : VE les garde, RAZ les vide. Tous les ensembles réunis contiennent au plus 10 millions de valeurs. Extension gologo.", descEn: "Adds valeur to the set named nom, which is created if it does not exist. A set keeps no duplicate: if the value is already there, nothing changes. Upper and lower case are the same (\"APPLE and \"apple are the same value), and so are 7 and 7.0; a list like [ 2 3 ] is one value, equal to another list of the same members; an array is equal only to itself. A list that contains an array is kept as it is when added: changing the array afterwards with SETITEM does not change the set. INSET? then tells in constant time whether a value is there, even among hundreds of thousands: it is the right way to remember the positions already visited in a search. Sets are global, like property lists: CLEARSCREEN keeps them, RESET empties them. All the sets together hold at most 10 million values. gologo extension."},
	"DANSENSEMBLE?":    {en: "INSET?", enAliases: []string{"INSETP"}, params: "nom valeur", kind: "P", exemples: []string{"AJOUTEENSEMBLE \"VUS [ 2 3 ] ECRIS DANSENSEMBLE? \"VUS [ 2 3 ]", "ECRIS DANSENSEMBLE? \"VUS [ 3 2 ]"}, descFr: "Retourne VRAI si valeur est dans l'ensemble nommé nom, FAUX sinon (ou si l'ensemble n'existe pas). La réponse prend le même temps quelle que soit la taille de l'ensemble, contrairement à MEMBRE? qui parcourt une liste. Les valeurs sont comparées comme par AJOUTEENSEMBLE. Extension gologo.", descEn: "Outputs TRUE if valeur is in the set named nom, FALSE otherwise (or if the set does not exist). The answer takes the same time whatever the size of the set, unlike MEMBER? which goes through a list. Values are compared as by SETADD. gologo extension."},
	"ENSEMBLE":         {en: "SETMEMBERS", params: "nom", kind: "O", exemples: []string{"AJOUTEENSEMBLE \"E 3 AJOUTEENSEMBLE \"E 1 AJOUTEENSEMBLE \"E 3 MONTRE ENSEMBLE \"E"}, descFr: "Retourne la liste des valeurs de l'ensemble nommé nom, dans l'ordre où elles ont été ajoutées ; la liste vide [ ] si l'ensemble est vide ou n'existe pas. Une valeur ajoutée deux fois n'apparaît qu'une fois, sous la forme de son premier ajout. Extension gologo.", descEn: "Outputs the list of the values of the set named nom, in the order they were added; the empty list [ ] if the set is empty or does not exist. A value added twice appears only once, as it was first added. gologo extension."},
	"TAILLEENSEMBLE":   {en: "SETCOUNT", params: "nom", kind: "O", exemples: []string{"AJOUTEENSEMBLE \"E \"A AJOUTEENSEMBLE \"E \"B ECRIS TAILLEENSEMBLE \"E"}, descFr: "Retourne le nombre de valeurs de l'ensemble nommé nom (0 s'il n'existe pas). Plus rapide que COMPTE ENSEMBLE, qui construit la liste. Extension gologo.", descEn: "Outputs the number of values in the set named nom (0 if it does not exist). Faster than COUNT SETMEMBERS, which builds the list. gologo extension."},
	"VIDEENSEMBLE":     {en: "CLEARSET", params: "nom", kind: "C", exemples: []string{"VIDEENSEMBLE \"VUS"}, descFr: "Vide l'ensemble nommé nom : toutes ses valeurs sont oubliées. Sans effet si l'ensemble n'existe pas. RAZ vide tous les ensembles. Extension gologo.", descEn: "Empties the set named nom: all its values are forgotten. No effect if the set does not exist. RESET empties every set. gologo extension."},

	// grilles et chemins
	"POSITIONS":   {en: "POSITIONS", params: "chose conteneur", kind: "O", exemples: []string{"MONTRE POSITIONS \"B [ A B C B ]", "MONTRE POSITIONS \"N \"BANANE", "DONNE \"G { { . S . } { S . . } } MONTRE POSITIONS \"S :G", "DONNE \"G { { . S . } { S . . } } MONTRE PREM POSITIONS \"S :G", "ECRIS COMPTE POSITIONS \". { { . S . } { S . . } }"}, descFr: "Retourne la liste de toutes les places où se trouve chose. Dans une liste ou un mot, ce sont les rangs (à partir de 1) ; dans un tableau, les indices ; dans une grille (un tableau de lignes, par exemple lu avec LISFICHIER \"GRILLE), ce sont les positions [ ligne colonne ], qu'on peut donner directement à ITEMMD ou à VOISINS. Si chose n'y est pas, la liste est vide. PREM POSITIONS donne la première place, et COMPTE POSITIONS le nombre de fois où chose apparaît : plus besoin d'écrire une boucle pour chercher le départ d'un labyrinthe ou compter les murs. Comme pour EGAL?, majuscules et minuscules sont confondues. Pour chercher un morceau de mot, voir POSITION. Extension gologo.", descEn: "Outputs the list of all the places where chose is. In a list or a word, these are the ranks (from 1); in an array, the indexes; in a grid (an array of rows, for example read with READFILE \"GRID), these are the positions [ row column ], which you can give directly to MDITEM or NEIGHBORS. If chose is not there, the list is empty. FIRST POSITIONS gives the first place, and COUNT POSITIONS the number of times chose appears: no need to write a loop to find the start of a maze or count the walls. As for EQUALP, upper and lower case are the same. To look for a piece of a word, see POSITION. gologo extension."},
	"VOISINS":     {en: "NEIGHBORS", params: "position grille", kind: "O", exemples: []string{"MONTRE VOISINS [ 2 2 ] [ 3 3 ]", "MONTRE VOISINS [ 1 1 ] [ 3 3 ]", "MONTRE ( VOISINS [ 1 1 ] [ 3 3 ] 8 )", "DONNE \"P { { A B C } { D E F } } MONTRE APPLIQUE VOISINS [ 1 2 ] :P [ ITEMMD :? :P ]"}, descFr: "Retourne la liste des positions des cases qui touchent la case position, dans une grille. Une grille est un quadrillage de cases, comme un plateau de jeu ; chaque case est repérée par sa position [ ligne colonne ] : [ 1 1 ] est la case en haut à gauche, [ 2 3 ] la 3e case de la 2e ligne. Les voisines viennent dans cet ordre : au-dessus, à droite, en dessous, à gauche. Les cases qui sortiraient de la grille sont oubliées : une case du milieu a 4 voisines, une case du bord 3, un coin 2. (VOISINS position grille 8) ajoute les 4 cases en diagonale. La grille est un tableau à deux dimensions (lu avec LISFICHIER \"GRILLE, ou écrit { { A B C } { D E F } }), ou seulement sa taille [ hauteur largeur ]. On lit ensuite le contenu de chaque case voisine avec ITEMMD, comme dans le dernier exemple, qui donne les lettres autour de B. On peut aussi donner sa propre liste de déplacements, par exemple [ [ -1 0 ] [ 1 0 ] ] pour en haut et en bas seulement. VOISINS donne des positions et ne regarde pas le contenu des cases (un mur est une voisine comme une autre) ; VOISINAGE, lui, travaille sur les valeurs des cases. Extension gologo.", descEn: "Outputs the list of the positions of the cells touching the cell at position, in a grid. A grid is a checkerboard of cells, like a game board; each cell is identified by its position [ row column ]: [ 1 1 ] is the top left cell, [ 2 3 ] the 3rd cell of the 2nd row. The neighbours come in this order: above, right, below, left. Cells that would be outside the grid are left out: a middle cell has 4 neighbours, an edge cell 3, a corner 2. (NEIGHBORS position grid 8) adds the 4 diagonal cells. The grid is a two-dimensional array (read with READFILE \"GRID, or written { { A B C } { D E F } }), or just its size [ height width ]. You then read the content of each neighbouring cell with MDITEM, as in the last example, which gives the letters around B. You can also give your own list of moves, for example [ [ -1 0 ] [ 1 0 ] ] for up and down only. NEIGHBORS gives positions and does not look at what is in the cells (a wall is a neighbour like any other); NEIGHBORHOOD works on the values of the cells. gologo extension."},
	"VOISINAGE":   {en: "NEIGHBORHOOD", params: "grille [expr]", kind: "O", exemples: []string{"MONTRE VOISINAGE { { 1 2 } { 3 4 } } [ :? * 10 ]", "MONTRE VOISINAGE { { 1 2 } { 3 4 } } [ COMPTE :?1 ]", "MONTRE ( VOISINAGE { { 1 2 } { 3 4 } } [ COMPTE :?1 ] 4 )", "MONTRE VOISINAGE { { 1 0 0 } { 0 1 0 } } [ COMPTE FILTRE :?1 [ :? = 1 ] ]", "MONTRE VOISINAGE { { 1 2 } { 3 4 } } [ PREM :?2 ]"}, descFr: "Fabrique une nouvelle grille de même taille en recalculant chaque case d'après ses voisines (voir VOISINS pour les grilles et les positions). Pour chaque case, l'expression entre crochets est calculée et son résultat devient la valeur de la case dans la nouvelle grille. Dans l'expression, :? est la valeur de la case, :?1 la liste des valeurs de ses voisines (8 au milieu, moins sur les bords et dans les coins) et :?2 sa position [ ligne colonne ]. Les exemples, dans l'ordre : multiplier chaque case par 10 ; compter les voisines de chaque case ; pareil sans les diagonales ; compter, autour de chaque case, les voisines qui valent 1 ; retrouver le numéro de ligne de chaque case. L'ancienne grille n'est pas modifiée et sert à calculer toutes les cases. VOISINAGE peut servir à programmer le jeu de la vie : l'expression applique alors les règles du jeu (naissance, survie) à chaque case. (VOISINAGE grille [expr] 4) ne regarde que les voisines du dessus, de droite, du dessous et de gauche. Extension gologo.", descEn: "Builds a new grid of the same size by recomputing each cell from its neighbours (see NEIGHBORS for grids and positions). For each cell, the expression in brackets is computed and its result becomes the value of the cell in the new grid. In the expression, :? is the value of the cell, :?1 the list of the values of its neighbours (8 in the middle, fewer on the edges and in the corners) and :?2 its position [ row column ]. The examples, in order: multiply each cell by 10; count the neighbours of each cell; the same without the diagonals; count, around each cell, the neighbours equal to 1; find the row number of each cell. The old grid is not modified and is used to compute every cell. NEIGHBORHOOD can be used to program the game of life: the expression then applies the rules of the game (birth, survival) to each cell. (NEIGHBORHOOD grid [expr] 4) only looks at the neighbours above, right, below and left. gologo extension."},
	"ACCESSIBLES": {en: "REACHABLE", params: "depart [successeurs]", kind: "O", exemples: []string{"DONNEPROP \"PORTES \"CHAMBRE [ COULOIR ] DONNEPROP \"PORTES \"COULOIR [ CHAMBRE CUISINE ] DONNEPROP \"PORTES \"CUISINE [ COULOIR SALON CELLIER ] DONNEPROP \"PORTES \"CELLIER [ CUISINE ] DONNEPROP \"PORTES \"SALON [ CUISINE JARDIN ] DONNEPROP \"PORTES \"JARDIN [ SALON ] ECRIS PROP \"PORTES \"CUISINE", "MONTRE ACCESSIBLES \"CHAMBRE [ PROP \"PORTES :? ]", "ECRIS COMPTE ACCESSIBLES \"CELLIER [ PROP \"PORTES :? ]", "MONTRE ( ACCESSIBLES \"CHAMBRE [ PROP \"PORTES :? ] 2 )"}, exemplesEn: []string{"PPROP \"DOORS \"BEDROOM [ HALL ] PPROP \"DOORS \"HALL [ BEDROOM KITCHEN ] PPROP \"DOORS \"KITCHEN [ HALL LIVING PANTRY ] PPROP \"DOORS \"PANTRY [ KITCHEN ] PPROP \"DOORS \"LIVING [ KITCHEN GARDEN ] PPROP \"DOORS \"GARDEN [ LIVING ] PRINT GPROP \"DOORS \"KITCHEN", "SHOW REACHABLE \"BEDROOM [ GPROP \"DOORS :? ]", "PRINT COUNT REACHABLE \"PANTRY [ GPROP \"DOORS :? ]", "SHOW ( REACHABLE \"BEDROOM [ GPROP \"DOORS :? ] 2 )"}, descFr: "Donne tous les endroits où l'on peut aller en partant de depart, chacun avec sa distance, c'est-à-dire le nombre d'étapes qu'il faut pour l'atteindre. Le résultat est une liste de paires [ endroit distance ], du plus proche au plus loin ; le départ y est aussi, avec la distance 0. Comme pour CHEMIN, on écrit entre crochets où l'on peut aller depuis l'endroit :? où l'on se trouve. Un endroit peut être un mot (une pièce, une ville), un nombre ou une position [ ligne colonne ] dans une grille. Les exemples reprennent la maison de CHEMIN. Le premier remplit le carnet PORTES : pour chaque pièce, les pièces où mène une porte. Le deuxième donne toutes les pièces avec leur distance depuis la chambre : le couloir est à 1 porte, la cuisine à 2, et ainsi de suite. Le troisième compte les pièces que l'on peut atteindre depuis le cellier : toute la maison, soit 6 pièces. Entre parenthèses, (ACCESSIBLES depart [successeurs] n) ne va pas plus loin que n étapes : le dernier exemple s'arrête à 2 portes de la chambre. Pratique pour savoir jusqu'où l'on peut aller, ou combien de cases d'une grille on peut atteindre. Extension gologo.", descEn: "Gives all the places you can go to starting from depart, each one with its distance, that is the number of steps needed to reach it. The result is a list of pairs [ place distance ], from the nearest to the farthest; the start is in it too, with distance 0. As for PATH, you write in brackets where you can go from the place :? you are in. A place can be a word (a room, a town), a number or a position [ row column ] in a grid. The examples use the house of PATH again. The first one fills the DOORS notebook: for each room, the rooms a door leads to. The second one gives all the rooms with their distance from the bedroom: the hall is 1 door away, the kitchen 2, and so on. The third one counts the rooms you can reach from the pantry: the whole house, that is 6 rooms. In parentheses, (REACHABLE depart [successeurs] n) goes no further than n steps: the last example stops 2 doors away from the bedroom. Handy to know how far you can go, or how many cells of a grid you can reach. gologo extension."},
	"CHEMIN":      {en: "PATH", params: "depart [successeurs] [but]", kind: "O", exemples: []string{"DONNEPROP \"PORTES \"CHAMBRE [ COULOIR ] DONNEPROP \"PORTES \"COULOIR [ CHAMBRE CUISINE ] DONNEPROP \"PORTES \"CUISINE [ COULOIR SALON CELLIER ] DONNEPROP \"PORTES \"CELLIER [ CUISINE ] DONNEPROP \"PORTES \"SALON [ CUISINE JARDIN ] DONNEPROP \"PORTES \"JARDIN [ SALON ] ECRIS PROP \"PORTES \"CUISINE", "ECRIS CHEMIN \"CHAMBRE [ PROP \"PORTES :? ] [ :? = \"JARDIN ]", "ECRIS ( COMPTE CHEMIN \"CHAMBRE [ PROP \"PORTES :? ] [ :? = \"JARDIN ] ) - 1", "MONTRE CHEMIN \"CHAMBRE [ PROP \"PORTES :? ] [ :? = \"GRENIER ]", "ECRIS CHEMIN 1 [ LISTE :? + 1 :? * 2 ] [ :? = 10 ]"}, exemplesEn: []string{"PPROP \"DOORS \"BEDROOM [ HALL ] PPROP \"DOORS \"HALL [ BEDROOM KITCHEN ] PPROP \"DOORS \"KITCHEN [ HALL LIVING PANTRY ] PPROP \"DOORS \"PANTRY [ KITCHEN ] PPROP \"DOORS \"LIVING [ KITCHEN GARDEN ] PPROP \"DOORS \"GARDEN [ LIVING ] PRINT GPROP \"DOORS \"KITCHEN", "PRINT PATH \"BEDROOM [ GPROP \"DOORS :? ] [ :? = \"GARDEN ]", "PRINT ( COUNT PATH \"BEDROOM [ GPROP \"DOORS :? ] [ :? = \"GARDEN ] ) - 1", "SHOW PATH \"BEDROOM [ GPROP \"DOORS :? ] [ :? = \"ATTIC ]", "PRINT PATH 1 [ LIST :? + 1 :? * 2 ] [ :? = 10 ]"}, descFr: "Cherche le plus court chemin, en nombre d'étapes, pour aller de depart jusqu'à un but, et retourne la liste des étapes, départ compris (ou la liste vide s'il n'y a aucun chemin). On lui dit deux choses, chacune entre crochets, :? désignant l'étape où l'on se trouve : successeurs donne la liste des étapes où l'on peut aller depuis :?, et but est une condition, vraie quand :? est arrivé. Une étape peut être un mot (une pièce, une ville), un nombre, ou une position [ ligne colonne ] dans une grille (voir VOISINS). Les exemples décrivent une maison. Le premier remplit un carnet, l'objet PORTES : chaque nom de pièce y est une propriété dont la valeur donne les pièces où l'on peut aller ; CHEMIN trouve ensuite comment aller de la chambre au jardin. Le nombre de portes à franchir est COMPTE du chemin moins 1. Il n'y a pas de grenier : la liste est vide. Le dernier exemple part du nombre 1 et, à chaque étape, ajoute 1 ou double, jusqu'à 10. CHEMIN essaie d'abord tout ce qui est à 1 étape, puis à 2 étapes, et ainsi de suite : le premier chemin trouvé est donc le plus court. Si les étapes n'ont pas toutes la même longueur, voir CHEMINCOUT. Extension gologo.", descEn: "Looks for the shortest path, in number of steps, from depart to a goal, and outputs the list of the steps, start included (or the empty list if there is no path). You tell it two things, each in brackets, :? standing for the step you are on: successeurs gives the list of the steps you can go to from :?, and but is a condition, true when :? has arrived. A step can be a word (a room, a town), a number, or a position [ row column ] in a grid (see NEIGHBORS). The examples describe a house. The first one fills a notebook, the DOORS object: each room name is a property whose value lists the rooms you can go to; PATH then finds how to go from the bedroom to the garden. The number of doors to go through is COUNT of the path minus 1. There is no attic: the list is empty. The last example starts from the number 1 and, at each step, adds 1 or doubles, until 10. PATH first tries everything 1 step away, then 2 steps away, and so on: the first path found is therefore the shortest. If the steps do not all have the same length, see CHEAPESTPATH. gologo extension."},
	"CHEMINCOUT":  {en: "CHEAPESTPATH", params: "depart [successeurs] [but]", kind: "O", exemples: []string{"DONNEPROP \"ROUTES \"A [ [ B 5 ] [ C 2 ] ] DONNEPROP \"ROUTES \"C [ [ B 1 ] [ D 7 ] ] DONNEPROP \"ROUTES \"B [ [ D 3 ] ] ECRIS PROP \"ROUTES \"A", "MONTRE CHEMINCOUT \"A [ PROP \"ROUTES :? ] [ :? = \"D ]", "ECRIS CHEMIN \"A [ APPLIQUE PROP \"ROUTES :? [ PREM :? ] ] [ :? = \"D ]", "MONTRE CHEMINCOUT 1 [ LISTE ( LISTE :? + 1 1 ) ( LISTE :? * 2 3 ) ] [ :? = 10 ]"}, exemplesEn: []string{"PPROP \"ROADS \"A [ [ B 5 ] [ C 2 ] ] PPROP \"ROADS \"C [ [ B 1 ] [ D 7 ] ] PPROP \"ROADS \"B [ [ D 3 ] ] PRINT GPROP \"ROADS \"A", "SHOW CHEAPESTPATH \"A [ GPROP \"ROADS :? ] [ :? = \"D ]", "PRINT PATH \"A [ MAP GPROP \"ROADS :? [ FIRST :? ] ] [ :? = \"D ]", "SHOW CHEAPESTPATH 1 [ LIST ( LIST :? + 1 1 ) ( LIST :? * 2 3 ) ] [ :? = 10 ]"}, descFr: "Comme CHEMIN, mais quand les étapes n'ont pas toutes le même coût (une durée, une distance, un prix...) : retourne le chemin qui coûte le moins en tout, sous la forme [ coût chemin ], ou la liste vide s'il n'y en a pas. Ici, successeurs donne pour :? une liste de paires [ étape coût ] : où l'on peut aller, et ce que coûte d'y aller (un nombre entier, positif ou nul). Les exemples décrivent des routes à sens unique entre des villes A, B, C et D, avec leur durée en minutes : de A on va à B en 5 minutes ou à C en 2 minutes, de C on va à B en 1 minute ou à D en 7 minutes, de B on va à D en 3 minutes. Le trajet le plus rapide de A à D passe par C puis B : 6 minutes. CHEMIN, qui ne compte que les étapes, choisit A B D : 2 étapes seulement, mais 8 minutes. Le dernier exemple part de 1 pour arriver à 10, où ajouter 1 coûte 1 et doubler coûte 3. Extension gologo.", descEn: "Like PATH, but when the steps do not all have the same cost (a time, a distance, a price...): outputs the path that costs the least in total, as [ cost path ], or the empty list if there is none. Here, successeurs gives for :? a list of pairs [ step cost ]: where you can go, and what it costs to go there (an integer, zero or more). The examples describe one-way roads between towns A, B, C and D, with their duration in minutes: from A you go to B in 5 minutes or to C in 2 minutes, from C you go to B in 1 minute or to D in 7 minutes, from B you go to D in 3 minutes. The fastest trip from A to D goes through C then B: 6 minutes. PATH, which only counts the steps, chooses A B D: only 2 steps, but 8 minutes. The last example goes from 1 to 10, where adding 1 costs 1 and doubling costs 3. gologo extension."},
	"PIEGE":       {en: "CATCH", params: "mot [instr]", kind: "C", exemples: []string{"PIEGE \"FIN [ LANCE \"FIN ]"}, descFr: "Exécute instr ; attrape un LANCE de même étiquette. Étiquette ERREUR : attrape aussi les erreurs d'exécution.", descEn: "Runs instr; catches a THROW with the same tag. Tag ERROR also catches runtime errors."},
	"LANCE":       {en: "THROW", params: "mot", kind: "C", exemples: []string{"PIEGE \"FIN [ LANCE \"FIN ]"}, descFr: "Interrompt l'exécution et saute jusqu'au PIEGE de même étiquette.", descEn: "Stops execution and jumps to the CATCH with the same tag."},
	"TESTE":       {en: "TEST", params: "pred", kind: "C", exemples: []string{"TESTE 2 > 1 SIVRAI [ ECRIS \"OUI ]"}, descFr: "Mémorise le résultat d'un prédicat, pour SIVRAI / SIFAUX.", descEn: "Remembers a predicate's result, for IFTRUE / IFFALSE."},
	"SIVRAI":      {en: "IFTRUE", enAliases: []string{"IFT"}, params: "[instr]", kind: "C", exemples: []string{"TESTE 2 > 1 SIVRAI [ ECRIS \"OUI ]"}, descFr: "Exécute instr si le dernier TESTE était VRAI.", descEn: "Runs instr if the last TEST was TRUE."},
	"SIFAUX":      {en: "IFFALSE", enAliases: []string{"IFF"}, params: "[instr]", kind: "C", exemples: []string{"TESTE 1 > 2 SIFAUX [ ECRIS \"NON ]"}, descFr: "Exécute instr si le dernier TESTE était FAUX.", descEn: "Runs instr if the last TEST was FALSE."},

	// fichiers (dossier de travail "Logo", fichiers .GLG)
	"SAUVE":     {en: "SAVE", params: "mot liste", kind: "C", exemples: []string{"SAUVE \"DESSIN CONTENU"}, descFr: "Sauve dans le fichier mot les procédures et variables désignées par liste (noms nus = procédures, \"nom = variables, :nom = liste de noms ; CONTENU = tout).", descEn: "Saves to file word the procedures and variables given by list (bare names = procedures, \"name = variables, :name = list of names; CONTENTS = everything)."},
	"SAUVEPNG":  {en: "SAVEPNG", params: "mot", kind: "C", exemples: []string{"SAUVEPNG \"DESSIN"}, descFr: "Sauve le dessin (champ graphique) dans mot.PNG, dans le dossier de travail (comme SAUVE). Demande confirmation si le fichier existe.", descEn: "Saves the drawing (graphics field) to word.PNG, in the working folder (like SAVE). Asks for confirmation if the file exists."},
	"RAMENE":    {en: "LOAD", params: "mot", kind: "C", exemples: []string{"RAMENE \"DESSIN"}, descFr: "Relit le fichier mot et DEFINIT son contenu directement DANS L'ESPACE DE TRAVAIL : ses procédures et variables redeviennent aussitôt utilisables (chaque procédure affiche \"VOUS VENEZ DE DEFINIR\"). Rien d'autre à faire. --- Différence avec CHARGE : RAMENE définit tout de suite (pour SE SERVIR d'un programme), tandis que CHARGE place seulement le fichier dans l'éditeur sans l'exécuter (pour le RETRAVAILLER).", descEn: "Re-reads file word and DEFINES its contents directly IN THE WORKSPACE: its procedures and variables become usable at once (each procedure prints \"X DEFINED\"). Nothing else to do. --- Difference with EDLOAD: LOAD defines right away (to USE a program), whereas EDLOAD only puts the file in the editor without running it (to REWORK it)."},
	"CHARGE":    {en: "EDLOAD", params: "mot", kind: "C", exemples: []string{"CHARGE \"DESSIN"}, descFr: "Charge le fichier mot DANS L'ÉDITEUR, SANS l'interpréter : son texte devient le contenu de l'éditeur (ED sans argument le rouvre). Il faut ouvrir ED puis valider par Ctrl+S pour qu'il soit exécuté. --- Différence avec RAMENE : CHARGE sert à RELIRE ou MODIFIER un programme avant de le valider, tandis que RAMENE définit directement son contenu dans l'espace de travail (utilisable tout de suite).", descEn: "Loads file word INTO THE EDITOR, WITHOUT running it: its text becomes the editor content (ED with no argument reopens it). You must open ED then validate with Ctrl+S to run it. --- Difference with LOAD: EDLOAD is to READ or EDIT a program before validating it, whereas LOAD defines its contents directly in the workspace (usable right away)."},
	"SAUVED":    {en: "EDSAVE", params: "mot", kind: "C", exemples: []string{"SAUVED \"DESSIN"}, descFr: "Sauve le contenu courant de l'éditeur dans le fichier mot.", descEn: "Saves the current editor content to file word."},
	"CATALOGUE": {en: "CATALOG", enAliases: []string{"CAT"}, params: "", kind: "C", exemples: []string{"CATALOGUE"}, descFr: "Liste les fichiers du dossier de travail (nom et taille).", descEn: "Lists the files in the working directory (name and size)."},
	"DETRUIS":   {en: "ERASEFILE", params: "mot", kind: "C", exemples: []string{"DETRUIS \"DESSIN"}, descFr: "Supprime définitivement le fichier mot. Refuse de supprimer un fichier ouvert.", descEn: "Permanently deletes file word. Refuses to delete an open file."},

	// fichiers de donnees : modele "flux" FMSLogo (v2.0). on ouvre un fichier, on en
	// fait le flux de lecture/ecriture courant, puis LISLIGNE/ECRIS lisent/ecrivent dedans
	"OUVRELECTURE":       {en: "OPENREAD", params: "nomfichier", kind: "C", exemples: []string{"OUVRELECTURE \"DESSIN.GLG FERME \"DESSIN.GLG"}, descFr: "Ouvre le fichier en lecture (position au début). Erreur si le fichier est introuvable ou déjà ouvert. Repris de FMSLogo.", descEn: "Opens the file for reading (position at the start). Error if the file is missing or already open. From FMSLogo."},
	"OUVREECRITURE":      {en: "OPENWRITE", params: "nomfichier", kind: "C", exemples: []string{"OUVREECRITURE \"SORTIE.TXT FERME \"SORTIE.TXT"}, descFr: "Ouvre le fichier en écriture, en écrasant son contenu existant SANS demander confirmation (fidélité FMSLogo). Le crée s'il n'existe pas. Repris de FMSLogo.", descEn: "Opens the file for writing, overwriting any existing content WITHOUT asking (FMSLogo fidelity). Creates it if absent. From FMSLogo."},
	"OUVREAJOUT":         {en: "OPENAPPEND", params: "nomfichier", kind: "C", exemples: []string{"OUVREAJOUT \"JOURNAL.TXT FERME \"JOURNAL.TXT"}, descFr: "Ouvre le fichier en écriture, position à la fin (ajout). Le crée s'il n'existe pas. Repris de FMSLogo.", descEn: "Opens the file for writing, position at the end (append). Creates it if absent. From FMSLogo."},
	"OUVREMAJ":           {en: "OPENUPDATE", params: "nomfichier", kind: "C", exemples: []string{"OUVREMAJ \"DESSIN.GLG FERME \"DESSIN.GLG"}, descFr: "Ouvre le fichier en lecture ET écriture (une seule position, partagée). Le crée s'il n'existe pas. Repris de FMSLogo.", descEn: "Opens the file for reading AND writing (a single, shared position). Creates it if absent. From FMSLogo."},
	"FERME":              {en: "CLOSE", params: "nomfichier", kind: "C", exemples: []string{"OUVRELECTURE \"DESSIN.GLG FERME \"DESSIN.GLG"}, descFr: "Ferme le fichier. S'il était le flux de lecture/écriture courant, on repasse au clavier/à la console. Erreur si le fichier n'est pas ouvert. Repris de FMSLogo.", descEn: "Closes the file. If it was the current read/write stream, we revert to keyboard/console. Error if the file is not open. From FMSLogo."},
	"FERMETOUT":          {en: "CLOSEALL", params: "", kind: "C", exemples: []string{"OUVRELECTURE \"DESSIN.GLG FERMETOUT"}, descFr: "Ferme tous les fichiers ouverts. Repris de FMSLogo.", descEn: "Closes all open files. From FMSLogo."},
	"TOUSOUVERTS":        {en: "ALLOPEN", params: "", kind: "O", exemples: []string{"MONTRE TOUSOUVERTS"}, descFr: "Retourne la liste des noms des fichiers actuellement ouverts. Repris de FMSLogo.", descEn: "Outputs the list of names of currently open files. From FMSLogo."},
	"FIXELECTURE":        {en: "SETREAD", params: "nomfichier ou liste", kind: "C", exemples: []string{"OUVRELECTURE \"DESSIN.GLG FIXELECTURE \"DESSIN.GLG FIXELECTURE [ ] FERME \"DESSIN.GLG"}, descFr: "Choisit le flux de lecture courant : LISCAR/LISMOT/LL/LISLIGNE liront dans ce fichier. Une liste vide [ ] revient au clavier. Erreur si le fichier n'est pas ouvert en lecture. Repris de FMSLogo.", descEn: "Sets the current read stream: READCHAR/READWORD/READLIST/READRAWLINE will read from this file. An empty list [ ] reverts to the keyboard. Error if the file is not open for reading. From FMSLogo."},
	"FIXEECRITURE":       {en: "SETWRITE", params: "nomfichier ou liste", kind: "C", exemples: []string{"OUVREECRITURE \"SORTIE.TXT FIXEECRITURE \"SORTIE.TXT FIXEECRITURE [ ] FERME \"SORTIE.TXT"}, descFr: "Choisit le flux d'écriture courant : ECRIS/MONTRE/TAPE écriront dans ce fichier. Une liste vide [ ] revient à la console. Erreur si le fichier n'est pas ouvert en écriture. Repris de FMSLogo.", descEn: "Sets the current write stream: PRINT/SHOW/TYPE will write to this file. An empty list [ ] reverts to the console. Error if the file is not open for writing. From FMSLogo."},
	"FIXEFINLIGNE":       {en: "SETEOL", params: "\"LF ou \"CRLF", kind: "C", exemples: []string{"FIXEFINLIGNE \"CRLF"}, descFr: "Choisit la fin de ligne écrite dans les fichiers : \"LF (défaut, façon Unix) ou \"CRLF (façon Windows). La lecture accepte toujours les deux. Extension gologo.", descEn: "Sets the line ending written to files: \"LF (default, Unix-style) or \"CRLF (Windows-style). Reading always accepts both. gologo extension."},
	"FINLIGNE":           {en: "EOL", params: "", kind: "O", exemples: []string{"ECRIS FINLIGNE"}, descFr: "Retourne le réglage courant de fin de ligne : \"LF ou \"CRLF. Extension gologo.", descEn: "Outputs the current line-ending setting: \"LF or \"CRLF. gologo extension."},
	"FLUXLECTURE":        {en: "READER", params: "", kind: "O", exemples: []string{"MONTRE FLUXLECTURE"}, descFr: "Retourne le nom du flux de lecture courant, ou [ ] si c'est le clavier. Repris de FMSLogo.", descEn: "Outputs the name of the current read stream, or [ ] if it is the keyboard. From FMSLogo."},
	"FLUXECRITURE":       {en: "WRITER", params: "", kind: "O", exemples: []string{"MONTRE FLUXECRITURE"}, descFr: "Retourne le nom du flux d'écriture courant, ou [ ] si c'est la console. Repris de FMSLogo.", descEn: "Outputs the name of the current write stream, or [ ] if it is the console. From FMSLogo."},
	"FINFICHIER?":        {en: "EOF?", enAliases: []string{"EOFP"}, params: "", kind: "P", exemples: []string{"ECRIS FINFICHIER?"}, descFr: "Retourne VRAI s'il n'y a plus rien à lire dans le flux de lecture courant. Au clavier, retourne toujours FAUX. Repris de FMSLogo.", descEn: "Outputs TRUE if there is nothing left to read in the current read stream. On the keyboard, always FALSE. From FMSLogo."},
	"POSLECTURE":         {en: "READPOS", params: "", kind: "O", exemples: []string{"ECRIS POSLECTURE"}, descFr: "Retourne la position d'octet courante en lecture, ou -1 si le flux est le clavier. Repris de FMSLogo.", descEn: "Outputs the current read byte position, or -1 if the stream is the keyboard. From FMSLogo."},
	"POSECRITURE":        {en: "WRITEPOS", params: "", kind: "O", exemples: []string{"ECRIS POSECRITURE"}, descFr: "Retourne la position d'octet courante en écriture, ou -1 si le flux est la console. Repris de FMSLogo.", descEn: "Outputs the current write byte position, or -1 if the stream is the console. From FMSLogo."},
	"FIXEPOSLECTURE":     {en: "SETREADPOS", params: "octet", kind: "C", exemples: []string{"OUVRELECTURE \"DESSIN.GLG FIXELECTURE \"DESSIN.GLG FIXEPOSLECTURE 0 FERME \"DESSIN.GLG"}, descFr: "Déplace le pointeur de lecture du flux courant à la position octet (à partir de 0). Erreur si la position est hors fichier ou au milieu d'un caractère. Repris de FMSLogo.", descEn: "Moves the current read pointer to byte position (0-based). Error if the position is out of file or in the middle of a character. From FMSLogo."},
	"FIXEPOSECRITURE":    {en: "SETWRITEPOS", params: "octet", kind: "C", exemples: []string{"OUVREECRITURE \"SORTIE.TXT FIXEECRITURE \"SORTIE.TXT FIXEPOSECRITURE 0 FERME \"SORTIE.TXT"}, descFr: "Déplace le pointeur d'écriture du flux courant à la position octet (à partir de 0). Repris de FMSLogo.", descEn: "Moves the current write pointer to byte position (0-based). From FMSLogo."},
	"LISLIGNE":           {en: "READRAWLINE", params: "", kind: "O", exemples: []string{"OUVRELECTURE \"DESSIN.GLG FIXELECTURE \"DESSIN.GLG ECRIS LISLIGNE FIXELECTURE [ ] FERME \"DESSIN.GLG"}, descFr: "Lit une ligne brute du flux de lecture courant et la retourne comme un seul mot (aucune interprétation). C'est LE bon récepteur pour parcourir un fichier ligne par ligne. [ ] en fin de fichier. Repris de FMSLogo.", descEn: "Reads a raw line from the current read stream and outputs it as a single word (no interpretation). This is THE receiver to walk a file line by line. [ ] at end of file. From FMSLogo."},
	"LISCARS":            {en: "READCHARS", enAliases: []string{"RCS"}, params: "n", kind: "O", exemples: []string{"OUVRELECTURE \"DESSIN.GLG FIXELECTURE \"DESSIN.GLG ECRIS LISCARS 4 FIXELECTURE [ ] FERME \"DESSIN.GLG"}, descFr: "Lit n caractères du flux de lecture courant et les retourne comme un mot. [ ] en fin de fichier. Repris de FMSLogo.", descEn: "Reads n characters from the current read stream and outputs them as a word. [ ] at end of file. From FMSLogo."},
	"FICHIERVERSTABLEAU": {en: "FILETOARRAY", params: "nomfichier", kind: "O", exemples: []string{"MONTRE FICHIERVERSTABLEAU \"DESSIN.GLG", "DONNE \"L FICHIERVERSTABLEAU \"DESSIN.GLG ECRIS COMPTE :L"}, descFr: "Charge tout un fichier texte d'un coup et retourne un tableau dont chaque case est une ligne (1re ligne en case 1). COMPTE donne le nombre de lignes, pour itérer facilement. Ouvre, lit et ferme le fichier tout seul. Refuse un fichier binaire (FICHIER BINAIRE). Extension gologo.", descEn: "Loads a whole text file at once and outputs an array whose cells are its lines (first line in cell 1). COUNT gives the number of lines, for easy iteration. Opens, reads and closes the file on its own. Refuses a binary file (BINARY FILE). gologo extension."},
	"LISFICHIER":         {en: "READFILE", params: "nomfichier format", kind: "O", exemples: []string{"OUVREECRITURE \"SCORES.TXT FIXEECRITURE \"SCORES.TXT ECRIS [ LEA 12 15 ] ECRIS [ TOM 9 ] ECRIS [ ] ECRIS [ ZOE 14 11 ] FIXEECRITURE [ ] FERME \"SCORES.TXT", "ECRIS COMPTE LISFICHIER \"SCORES.TXT \"LIGNES", "ECRIS ITEM 1 LISFICHIER \"SCORES.TXT \"LIGNES", "MONTRE LISFICHIER \"SCORES.TXT \"NOMBRES", "MONTRE LISFICHIER \"SCORES.TXT \"ENTIERS", "ECRIS COMPTE LISFICHIER \"SCORES.TXT \"BLOCS", "ECRIS ITEMMD [ 4 3 ] LISFICHIER \"SCORES.TXT \"GRILLE"}, exemplesEn: []string{"OPENWRITE \"SCORES.TXT SETWRITE \"SCORES.TXT PRINT [ LEA 12 15 ] PRINT [ TOM 9 ] PRINT [ ] PRINT [ ZOE 14 11 ] SETWRITE [ ] CLOSE \"SCORES.TXT", "PRINT COUNT READFILE \"SCORES.TXT \"LINES", "PRINT ITEM 1 READFILE \"SCORES.TXT \"LINES", "SHOW READFILE \"SCORES.TXT \"NUMBERS", "SHOW READFILE \"SCORES.TXT \"INTEGERS", "PRINT COUNT READFILE \"SCORES.TXT \"BLOCKS", "PRINT MDITEM [ 4 3 ] READFILE \"SCORES.TXT \"GRID"}, descFr: "Lit d'un coup tout un fichier texte rangé dans le dossier de travail et retourne son contenu déjà découpé : pas besoin d'ouvrir le fichier, de le lire ligne par ligne puis de le fermer. Le second mot, format, choisit le découpage. \"LIGNES : une liste avec une ligne par élément (les lignes vides comptent aussi). \"NOMBRES : pour chaque ligne, la liste des nombres entiers qu'elle contient. \"ENTIERS : tous les nombres entiers du fichier, à la suite, dans une seule liste. \"BLOCS : les paquets de lignes séparés par une ligne vide (ou faite seulement d'espaces), chaque paquet étant une liste de lignes. \"GRILLE : un tableau à deux dimensions avec un caractère par case, à lire avec ITEMMD [ ligne colonne ] (voir VOISINS) ; les lignes plus courtes sont complétées par des espaces. \"TEXTE : tout le fichier en un seul mot, sans le dernier saut de ligne. Les noms anglais (\"LINES, \"NUMBERS, \"INTEGERS, \"BLOCKS, \"GRID, \"TEXT) marchent aussi. Le premier exemple crée le fichier SCORES.TXT de 4 lignes : LEA 12 15, TOM 9, une ligne vide, puis ZOE 14 11. Refuse un fichier binaire. Extension gologo.", descEn: "Reads a whole text file of the work folder at once and outputs its content already split: no need to open the file, read it line by line and close it. The second word, format, chooses how to split. \"LINES: a list with one line per member (empty lines count too). \"NUMBERS: for each line, the list of the integers it contains. \"INTEGERS: all the integers of the file, one after the other, in a single list. \"BLOCKS: the groups of lines separated by an empty line (or one made only of spaces), each group being a list of lines. \"GRID: a two-dimensional array with one character per cell, read with MDITEM [ row column ] (see NEIGHBORS); shorter lines are padded with spaces. \"TEXT: the whole file as one word, without the last line break. The French names (\"LIGNES, \"NOMBRES, \"ENTIERS, \"BLOCS, \"GRILLE, \"TEXTE) work too. The first example creates the file SCORES.TXT with 4 lines: LEA 12 15, TOM 9, an empty line, then ZOE 14 11. Refuses a binary file. gologo extension."},

	// exemples livres avec l'install (dossier examples, lecture seule)
	"CATALOGUEEX": {en: "CATALOGEX", enAliases: []string{"CATEX"}, params: "", kind: "C", exemples: []string{"CATALOGUEEX"}, descFr: "Liste les fichiers d'exemples (nom et taille), comme CATALOGUE mais dans le dossier des exemples fourni avec GoLogo. Erreur s'il n'y a pas de dossier d'exemples.", descEn: "Lists the example files (name and size), like CATALOG but in the examples directory shipped with GoLogo. Error if there is no examples directory."},
	"RAMENEEX":    {en: "LOADEX", params: "mot", kind: "C", exemples: []string{"RAMENEEX \"DESSIN"}, descFr: "Comme RAMENE, mais va chercher le fichier dans le dossier des exemples : relit le fichier et DÉFINIT son contenu dans l'espace de travail (utilisable tout de suite). Erreur si le dossier d'exemples ou le fichier est absent ou illisible.", descEn: "Like LOAD, but reads the file from the examples directory: re-reads it and DEFINES its contents in the workspace (usable at once). Error if the examples directory or the file is missing or unreadable."},
	"CHARGEEX":    {en: "EDLOADEX", params: "mot", kind: "C", exemples: []string{"CHARGEEX \"DESSIN"}, descFr: "Comme CHARGE, mais va chercher le fichier dans le dossier des exemples : place son texte dans l'éditeur SANS l'interpréter (ED le rouvre, à valider par Ctrl+S). Erreur si le dossier d'exemples ou le fichier est absent ou illisible.", descEn: "Like EDLOAD, but reads the file from the examples directory: puts its text in the editor WITHOUT running it (EDIT reopens it, validate with Ctrl+S). Error if the examples directory or the file is missing or unreadable."},
	"FORMATE":     {en: "FORMAT", params: "n", kind: "C", exemples: []string{"FORMATE 0"}, descFr: "Formatait une disquette (matériel d'époque). Sans effet ici.", descEn: "Formatted a floppy disk (period hardware). No effect here."},
	"LECTEUR":     {en: "DRIVE", params: "", kind: "O", exemples: []string{"ECRIS LECTEUR"}, descFr: "Retournait le lecteur de disquette courant. Sans objet ici (rend 1).", descEn: "Returned the current disk drive. Not applicable here (outputs 1)."},
	"FLECTEUR":    {en: "SETDRIVE", params: "n", kind: "C", exemples: []string{"FLECTEUR 0"}, descFr: "Choisissait le lecteur de disquette. Sans effet ici.", descEn: "Selected the disk drive. No effect here."},

	// materiel d'origine (compat : sans effet)
	"REGLE":  {en: "REGLE", params: "", kind: "C", exemples: []string{"REGLE"}, descFr: "Crayon optique d'origine. Compatibilité : sans effet.", descEn: "Original light pen. Compatibility: no effect."},
	"ENTREE": {en: "ENTREE", params: "n", kind: "C", exemples: []string{"ENTREE 1"}, descFr: "Choisissait le canal d'entrée. Compatibilité : sans effet.", descEn: "Selected the input channel. Compatibility: no effect."},
	"SORTIE": {en: "SORTIE", params: "n", kind: "C", exemples: []string{"SORTIE 2"}, descFr: "Choisissait le canal de sortie (console, imprimante...). Compatibilité : sans effet.", descEn: "Selected the output channel (console, printer...). Compatibility: no effect."},
	"FLI":    {en: "FLI", params: "n", kind: "C", exemples: []string{"FLI 1"}, descFr: "Fond de ligne d'origine. Compatibilité : sans effet.", descEn: "Original line fill. Compatibility: no effect."},
	"COPIE":  {en: "COPIE", enAliases: []string{"COPY"}, params: "", kind: "C", exemples: []string{"COPIE"}, descFr: "« Imprime » l'écran : enregistre une copie d'écran PNG numérotée (PAGE_1.PNG, PAGE_2.PNG...) dans le sous-dossier PRINTER du dossier de travail.", descEn: "\"Prints\" the screen: saves a numbered PNG screenshot (PAGE_1.PNG, PAGE_2.PNG...) in the PRINTER subfolder of the work directory."},
	".SER":   {en: ".SER", params: "n1 n2", kind: "C", exemples: []string{".SER 1 2"}, descFr: "Port série (inexistant sur MO5). Compatibilité : sans effet.", descEn: "Serial port (absent on the original). Compatibility: no effect."},
	".CHB":   {en: ".CHB", params: "mot n", kind: "C", exemples: []string{".CHB \"PROG 0"}, descFr: "Chargement binaire en mémoire. Compatibilité : sans effet.", descEn: "Binary load into memory. Compatibility: no effect."},
	".RES":   {en: ".RES", params: "a", kind: "C", exemples: []string{".RES 0"}, descFr: "Réservait de la mémoire. Compatibilité : sans effet.", descEn: "Reserved memory. Compatibility: no effect."},
	".DEP":   {en: ".DEP", params: "a v", kind: "C", exemples: []string{".DEP 100 0"}, descFr: "Déposait un octet en mémoire. Compatibilité : sans effet.", descEn: "Stored a byte in memory. Compatibility: no effect."},
	".ROUT":  {en: ".ROUT", params: "a", kind: "C", exemples: []string{".ROUT 100"}, descFr: "Exécutait une routine machine. Compatibilité : sans effet.", descEn: "Ran a machine-code routine. Compatibility: no effect."},
	".EXA":   {en: ".EXA", params: "a", kind: "O", exemples: []string{"ECRIS .EXA 0"}, descFr: "Lisait un octet en mémoire. Compatibilité : rend toujours 0.", descEn: "Read a byte in memory. Compatibility: always outputs 0."},

	// divers
	"QUITTE":   {en: "BYE", frAliases: []string{"QUITTER"}, enAliases: []string{"GOODBYE", "QUIT"}, params: "", kind: "C", exemples: []string{"QUITTE"}, descFr: "Quitte GoLogo.", descEn: "Quits GoLogo."},
	"AIDE":     {en: "HELP", params: "[ commande ]", kind: "C", exemples: []string{"AIDE REPETE"}, descFr: "Sans argument, liste toutes les commandes. Avec un nom (ex. AIDE AVANCE), affiche sa description, ses paramètres et ses alias.", descEn: "Without argument, lists all commands. With a name (e.g. HELP FORWARD), shows its description, parameters and aliases."},
	"FRANCAIS": {en: "FRENCH", frAliases: []string{"FR"}, params: "", kind: "C", exemples: []string{"FRANCAIS"}, descFr: "Bascule l'aide et les messages en français. Alias : FR.", descEn: "Switches help and messages to French. Alias: FR."},
	"ANGLAIS":  {en: "ENGLISH", enAliases: []string{"EN"}, params: "", kind: "C", exemples: []string{"ANGLAIS"}, descFr: "Bascule l'aide et les messages en anglais. Alias anglais : ENGLISH, EN.", descEn: "Switches help and messages to English. English aliases: ENGLISH, EN."},
	"LANGUE":   {en: "LANGUAGE", params: "", kind: "O", exemples: []string{"SI LANGUE = \"FR [ ECRIS [ BONJOUR ] ]"}, exemplesEn: []string{"IF LANGUAGE = \"EN [ PRINT [ HELLO ] ]"}, descFr: "Retourne la langue courante : le mot FR ou EN. Pratique pour ecrire un programme bilingue.", descEn: "Outputs the current language: the word FR or EN. Handy for writing a bilingual program."},
}

// libelle long d'un type de primitive, selon la langue
func kindLabel(lang, k string) string {
	en := map[string]string{"C": "command", "O": "operation", "P": "predicate"}
	fr := map[string]string{"C": "commande", "O": "opération", "P": "prédicat"}
	if lang == "EN" {
		return en[k]
	}
	return fr[k]
}

// nom canonique d'une entree dans la langue donnee
func canonical(lang, frKey string, e helpEntry) string {
	if lang == "EN" {
		return e.en
	}
	return frKey
}

// nom affiche dans le navigateur d'aide. en vue debutant FR on prefere le nom long
// et parlant (CACHETORTUE plutot que CT, RACINE plutot que RC) : le plus long parmi
// la cle, ses alias FR et les noms longs XLogo qui visent cette commande. sinon
// (vue complete ou EN) on garde le nom canonique
func aideDisplay(lang, frKey string, e helpEntry, extended bool) string {
	if extended || lang == "EN" {
		return canonical(lang, frKey, e)
	}
	if n, ok := aideNomDebutant[frKey]; ok {
		return n
	}
	best := frKey
	for _, a := range e.frAliases {
		if len(a) > len(best) {
			best = a
		}
	}
	for long, target := range xlogoAliases {
		if target == frKey && len(long) > len(best) {
			best = long
		}
	}
	return best
}

// liste triee des noms affiches dans la langue donnee. extended=false : seulement
// les commandes d'origine (SOLI fonctionnel), avec leur nom long pour le debutant ;
// extended=true : toutes les primitives (origine + extensions + compat), nom canonique
func aideNames(lang string, extended bool) []string {
	names := make([]string, 0, len(helpData))
	for fr, e := range helpData {
		if !extended && (categExtension[fr] || categCompat[fr]) && !categDebutant[fr] {
			continue
		}
		names = append(names, aideDisplay(lang, fr, e, extended))
	}
	sort.Strings(names)
	return names
}

// trouve la cle FR et l'entree d'un nom (FR ou EN, principal ou alias, alias XLogo
// inclus qui renvoient vers la fiche de leur cible)
// operateurs infixes -> fiche qui les decrit (AIDE, index de la doc)
var aideOperateurs = map[string]string{
	"+": "SOMME", "-": "DIFF", "*": "PROD", "/": "DIV",
	"=": "EGAL?", "<>": "EGAL?", "<": "PLP?", "<=": "PLP?", ">": "PLG?", ">=": "PLG?",
}

func lookupHelp(name string) (string, helpEntry, bool) {
	name = strings.ToUpper(name)
	for fr, e := range helpData {
		if name == fr || name == e.en {
			return fr, e, true
		}
		for _, a := range e.frAliases {
			if a == name {
				return fr, e, true
			}
		}
		for _, a := range e.enAliases {
			if a == name {
				return fr, e, true
			}
		}
	}
	// alias XLogo (BAISSECRAYON, FIXECAP...) : on renvoie la fiche de la cible (BC, FCAP...)
	if target, ok := xlogoAliases[name]; ok {
		return lookupHelp(target)
	}
	// alias FMSLogo (SCREENCOLOR, SETSC, HALT...) : pareil
	if target, ok := fmslogoAliases[name]; ok {
		return lookupHelp(target)
	}
	return "", helpEntry{}, false
}

// traduit les mots des parametres pour l'anglais
func translateParams(lang, p string) string {
	if lang != "EN" {
		return p
	}
	var b strings.Builder
	rs := []rune(p)
	for k := 0; k < len(rs); {
		if !unicode.IsLower(rs[k]) {
			b.WriteRune(rs[k])
			k++
			continue
		}
		j := k
		for j < len(rs) && unicode.IsLower(rs[j]) {
			j++
		}
		w := string(rs[k:j])
		if en, ok := paramsEn[w]; ok {
			w = en
		}
		b.WriteString(w)
		k = j
	}
	return b.String()
}

// mots des parametres, mot entier (chose1 -> thing1)
var paramsEn = map[string]string{
	"liste": "list", "mot": "word", "commande": "command", "ou": "or",
	"listeindices": "indexlist", "listetailles": "sizelist",
	"tableau": "array", "tableaumd": "mdarray", "grille": "grid",
	"chose": "thing", "valeur": "value", "valeurs": "values", "elements": "members",
	"nom": "name", "nomvar": "varname", "nomfichier": "filename", "texte": "text",
	"chaine": "string", "separateur": "separator", "ancien": "old", "nouveau": "new",
	"conteneur": "container", "depart": "start", "debut": "start", "fin": "end",
	"pas": "step", "successeurs": "successors", "but": "goal", "octet": "byte",
	"longueur": "length", "taille": "size", "titre": "title", "vitesse": "speed",
	"rangs": "places", "indice": "index", "lig": "row", "defaut": "default", "clé": "key",
}

// les lignes d'aide d'une commande dans la langue donnee
func aideDetail(lang, name string) ([]string, bool) {
	frKey, e, ok := lookupHelp(name)
	if !ok {
		return nil, false
	}
	canon := frKey
	if lang == "EN" {
		canon = e.en
	}
	header := canon
	if e.params != "" {
		header += " " + translateParams(lang, e.params)
	}
	header += "   (" + kindLabel(lang, e.kind) + ")"
	lines := []string{header}
	lines = append(lines, categorieLine(lang, frKey)) // d'origine / extension / compat
	lines = append(lines, "")
	desc := e.descFr
	if lang == "EN" {
		desc = e.descEn
	}
	out := append(lines, wrapText(desc, 70)...)
	ex := e.exemples
	if lang == "EN" {
		ex = enExamples(e)
	}
	out = append(out, exampleLines(lang, ex)...)
	if e.palette {
		out = append(out, paletteLines(lang)...)
	}
	// section Alias (tous les autres noms, XLogo inclus), juste avant Voir aussi
	out = append(out, aliasLines(lang, frKey, e)...)
	return append(out, seeAlsoLines(lang, voirAussi[frKey])...), true
}

// tous les AUTRES noms de la commande (alias) dans la langue lang : alias FR, nom EN
// + alias EN, et les alias XLogo qui pointent dessus, en excluant le nom canonique
// deja affiche dans l'en-tete
func aliasNames(lang, frKey string, e helpEntry) []string {
	set := map[string]bool{frKey: true}
	for _, a := range e.frAliases {
		set[a] = true
	}
	if e.en != "" {
		set[e.en] = true
	}
	for _, a := range e.enAliases {
		set[a] = true
	}
	for x, target := range xlogoAliases {
		if set[strings.ToUpper(target)] {
			set[strings.ToUpper(x)] = true
		}
	}
	for x, target := range fmslogoAliases {
		if set[strings.ToUpper(target)] {
			set[strings.ToUpper(x)] = true
		}
	}
	canon := frKey
	if lang == "EN" {
		canon = e.en
	}
	var out []string
	for n := range set {
		if n != canon {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// la section "Alias" (les autres noms, en ligne, separes par des espaces), ou nil
// si la commande n'a pas d'alias
func aliasLines(lang, frKey string, e helpEntry) []string {
	al := aliasNames(lang, frKey, e)
	if len(al) == 0 {
		return nil
	}
	label := "Alias : "
	if lang == "EN" {
		label = "Aliases: "
	}
	return []string{"", label + strings.Join(al, " ")}
}

// la section "Voir aussi" / "See also" : les primitives liees, avec leur nom dans
// la langue courante
func seeAlsoLines(lang string, names []string) []string {
	var out []string
	for _, n := range names {
		if frKey, e, ok := lookupHelp(n); ok {
			out = append(out, canonical(lang, frKey, e))
		}
	}
	if len(out) == 0 {
		return nil
	}
	label := "Voir aussi : "
	if lang == "EN" {
		label = "See also: "
	}
	return []string{"", label + strings.Join(out, " ")}
}

// les exemples en anglais : l'override exemplesEn s'il existe (quand la traduction
// auto se plante, ex. les notes de JOUE), sinon la traduction auto de chaque exemple FR
func enExamples(e helpEntry) []string {
	if len(e.exemplesEn) > 0 {
		return e.exemplesEn
	}
	out := make([]string, len(e.exemples))
	for i, s := range e.exemples {
		out[i] = translateExample(s)
	}
	return out
}

// formate les lignes "Exemple(s)" (deja dans la bonne langue) : un seul sur la meme
// ligne, plusieurs en liste sous un titre. quand un exemple affiche un resultat
// (ECRIS/MONTRE...), on montre ce resultat juste apres, precede d'une fleche
func exampleLines(lang string, ex []string) []string {
	if len(ex) == 0 {
		return nil
	}
	res := exampleResultsLang(ex, lang)
	if len(ex) == 1 {
		label := "Exemple : "
		if lang == "EN" {
			label = "Example: "
		}
		out := []string{"", label + ex[0]}
		if res[0] != "" {
			out = append(out, resultLines("  ", res[0])...)
		}
		return out
	}
	label := "Exemples :"
	if lang == "EN" {
		label = "Examples:"
	}
	out := []string{"", label}
	for i, e := range ex {
		out = append(out, "  "+e)
		if res[i] != "" {
			out = append(out, resultLines("    ", res[i])...)
		}
	}
	return out
}

// le resultat d'un exemple derriere une fleche ; s'il fait plusieurs lignes, les
// suivantes s'alignent sous la premiere
func resultLines(indent, res string) []string {
	parts := strings.Split(res, "\n")
	out := []string{indent + "-> " + parts[0]}
	for _, p := range parts[1:] {
		out = append(out, indent+"   "+p)
	}
	return out
}

// commandes d'affichage : un exemple qui en contient une produit un resultat
// visible qu'on peut montrer dans l'aide (FR et alias EN)
var outputCmds = map[string]bool{
	"ECRIS": true, "EC": true, "PRINT": true, "PR": true,
	"MONTRE": true, "SHOW": true, "TAPE": true, "TYPE": true,
}

func containsOutputCmd(ex string) bool {
	for _, tok := range strings.Fields(ex) {
		if outputCmds[strings.ToUpper(tok)] {
			return true
		}
	}
	return false
}

// calcule, pour chaque exemple, ce qu'il afficherait (ou "" si l'exemple ne montre
// rien ou se plante). on relance l'exemple dans un interpreteur jetable, sans ecran
// ni clavier, en n'executant que ceux qui contiennent une commande d'affichage
// (les autres ne produisent rien d'interessant, et ca evite ATTENDS et compagnie).
// dans la langue de la fiche : les sorties qui contiennent des mots (ex. RESOUS
// qui rend "x = 2 ou x = 3") la suivent
func exampleResultsLang(ex []string, lang string) []string {
	res := make([]string, len(ex))
	var sandbox *Interp
	var buf *strings.Builder
	for i, e := range ex {
		if !containsOutputCmd(e) {
			continue
		}
		if sandbox == nil {
			buf = &strings.Builder{}
			sandbox = New(turtle.New(turtle.NewRecorder()), buf)
			sandbox.SetLang(lang)
			sandbox.rng = rand.New(rand.NewSource(1))
			// dossier jetable : un exemple fichier n'ecrit jamais dans ~/Logo
			sandbox.SetWorkDir(filepath.Join(os.TempDir(), "gologo-aide"))
		} else {
			sandbox.vars = map[string]Value{} // oublie les variables de l'exemple precedent
			sandbox.frames = nil
			buf.Reset()
		}
		// RNG re-seede AVANT chaque exemple : la sortie d'un exemple avec HASARD
		// ne depend que de lui-meme, pas de l'ordre ni des exemples voisins
		// (sinon un simple reordonnancement ferait bouger des sorties figees).
		sandbox.rng.Seed(1)
		if err := sandbox.RunString(e); err != nil {
			continue
		}
		// une ligne par ligne affichee (blancs compactes, lignes vides ignorees) :
		// un exemple qui ecrit trois lignes en montre trois
		var lines []string
		for _, l := range strings.Split(buf.String(), "\n") {
			if l = strings.Join(strings.Fields(l), " "); l != "" {
				lines = append(lines, l)
			}
		}
		res[i] = strings.Join(lines, "\n")
	}
	if sandbox != nil {
		sandbox.closeAllFiles() // un exemple fichier ne laisse rien d'ouvert derriere lui
	}
	return res
}

// traduit les noms de commandes d'un exemple FR vers l'EN : complet -> complet
// (ECRIS->PRINT), court -> court (AV->FD). le reste (nombres, mots, crochets,
// variables) passe tel quel
func translateExample(ex string) string {
	toks := strings.Fields(ex)
	for i, t := range toks {
		up := strings.ToUpper(t)
		frKey, e, ok := lookupHelp(up)
		if !ok {
			continue
		}
		switch {
		case up == frKey:
			toks[i] = e.en
		case len(e.enAliases) > 0:
			toks[i] = e.enAliases[0]
		default:
			toks[i] = e.en
		}
	}
	return strings.Join(toks, " ")
}

// coupe un texte en lignes d'au plus width caracteres (sur les espaces)
func wrapText(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if len(cur)+1+len(w) > width {
			lines = append(lines, cur)
			cur = w
		} else {
			cur += " " + w
		}
	}
	return append(lines, cur)
}

// resout un mot (primitive ou alias, FR/EN) vers le nom de sa fiche d'aide tel
// qu'affiche dans la langue courante et dans la vue demandee (extended : aide
// complete, noms canoniques ; sinon aide debutant, noms longs), ou ("", false) si
// aucune fiche. sert au F1 contextuel de l'editeur (aide directe sur le mot sous le
// curseur) et a retrouver une fiche quand on change de vue : la meme commande n'y
// porte pas forcement le meme nom (CT / CACHETORTUE)
func (i *Interp) HelpName(word string, extended bool) (string, bool) {
	if frKey, entry, ok := lookupHelp(word); ok {
		return aideDisplay(i.Lang(), frKey, entry, extended), true
	}
	return "", false
}

// prepare les donnees du navigateur d'aide. extended=false : aide debutant
// (commandes d'origine SOLI) ; extended=true : aide complete (toutes les
// primitives). le mode survit a la bascule de langue (Ctrl+L)
func (i *Interp) HelpOpen(extended bool) (names []string, details map[string][]string, lang string, switchLang HelpSwitch) {
	build := func(lang string) ([]string, map[string][]string) {
		names := aideNames(lang, extended)
		details := make(map[string][]string, len(names))
		for _, n := range names {
			lines, _ := aideDetail(lang, n)
			details[n] = lines
		}
		return names, details
	}
	switchLang = func(lang, current string) ([]string, map[string][]string, string) {
		i.setLang(lang)
		names, details := build(lang)
		newCurrent := ""
		if frKey, entry, ok := lookupHelp(current); ok {
			newCurrent = aideDisplay(lang, frKey, entry, extended)
		}
		return names, details, newCurrent
	}
	lang = i.Lang()
	names, details = build(lang)
	return names, details, lang, switchLang
}

func formeAide(e *eval) (Value, error) {
	in := e.i
	if in.help == nil {
		return Value{}, fmt.Errorf("AIDE INDISPONIBLE")
	}
	names, details, lang, switchLang := in.HelpOpen(true) // AIDE ouvre l'aide complete
	start := ""
	if !e.atEnd() {
		if d := e.data[e.pos]; d.Kind == DSymbol || d.Kind == DWord || d.Kind == DOp {
			e.pos++
			name := d.Text
			if cle, op := aideOperateurs[name]; op { // AIDE <= : fiche de PLP?
				name = cle
			}
			frKey, entry, ok := lookupHelp(name)
			if !ok {
				// erreur produite en FR, ErrorText la traduira si on est en EN
				return Value{}, fmt.Errorf("JE N'AI PAS D'AIDE POUR %s", strings.ToUpper(d.Text))
			}
			start = canonical(lang, frKey, entry)
		}
	}
	in.help(names, details, start, lang, switchLang)
	return None, nil
}
