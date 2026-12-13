package logo

import (
	"errors"
	"fmt"
	"strings"
)

// formes attendues des primitives a plusieurs formes, rappelees a la suite de
// leurs erreurs de donnees : "<erreur> ; POURCHAQUE ATTEND : ..."
var formesAttendues = map[string][2]string{
	"POURCHAQUE": {`LISTE [ INSTRUCTIONS AVEC :? ]  OU  "VAR LISTE [ INSTRUCTIONS AVEC :VAR ]`,
		`LIST [ INSTRUCTIONS WITH :? ]  OR  "VAR LIST [ INSTRUCTIONS WITH :VAR ]`},
	"DECOUPE": {`MOT "SEPARATEUR  OU  MOT [ POSITIONS ]  OU  ( DECOUPE MOT )`,
		`WORD "SEPARATOR  OR  WORD [ POSITIONS ]  OR  ( SPLIT WORD )`},
	"TRIE": {`LISTE  OU  ( TRIE LISTE [ CLE AVEC :? ] )`,
		`LIST  OR  ( SORT LIST [ KEY WITH :? ] )`},
	"TRANCHE": {`SEQUENCE DEBUT FIN  OU  ( TRANCHE SEQUENCE DEBUT )  OU  ( TRANCHE SEQUENCE DEBUT FIN PAS )`,
		`SEQUENCE START END  OR  ( SLICE SEQUENCE START )  OR  ( SLICE SEQUENCE START END STEP )`},
	"ACCESSIBLES": {`DEPART [ SUCCESSEURS DE :? ]  OU  ( ACCESSIBLES DEPART [ SUCCESSEURS DE :? ] ETAPESMAX )`,
		`START [ SUCCESSORS OF :? ]  OR  ( REACHABLE START [ SUCCESSORS OF :? ] MAXSTEPS )`},
	"NOTEDISTANCES": {`"CARNET DEPART [ SUCCESSEURS DE :? ]  OU  ( NOTEDISTANCES "CARNET DEPART [ SUCCESSEURS DE :? ] ETAPESMAX )`,
		`"NOTEBOOK START [ SUCCESSORS OF :? ]  OR  ( RECORDDISTANCES "NOTEBOOK START [ SUCCESSORS OF :? ] MAXSTEPS )`},
	"CUMULS":   {`LISTE  OU  ( CUMULS LISTE DEPART )`, `LIST  OR  ( RUNNINGSUMS LIST START )`},
	"FRACTION": {`ENTIER ENTIER  (OU FRACTIONS)`, `INTEGER INTEGER  (OR FRACTIONS)`},
	"RESOUSSYSTEME": {`[ [ X + Y = 10 ] [ X - Y = 2 ] ]  OU  [ [ [ [ NOM COEF ] ... ] DROITE ] ... ]`,
		`[ [ X + Y = 10 ] [ X - Y = 2 ] ]  OR  [ [ [ [ NAME COEF ] ... ] RIGHT ] ... ]`},
	"FENETRES":        {`LISTE N  OU  MOT N`, `LIST N  OR  WORD N`},
	"REUNIONPLAGES":   {`[ [ DEBUT FIN ] ... ]  OU  [ DEBUT FIN ]`, `[ [ START END ] ... ]  OR  [ START END ]`},
	"INTERPLAGES":     {`[ [ DEBUT FIN ] ... ] [ [ DEBUT FIN ] ... ]`, `[ [ START END ] ... ] [ [ START END ] ... ]`},
	"OTEPLAGES":       {`[ [ DEBUT FIN ] ... ] [ [ DEBUT FIN ] ... ]`, `[ [ START END ] ... ] [ [ START END ] ... ]`},
	"TAILLEPLAGES":    {`[ [ DEBUT FIN ] ... ]  OU  [ DEBUT FIN ]`, `[ [ START END ] ... ]  OR  [ START END ]`},
	"SUPERPOSEPLAGES": {`[ [ DEBUT FIN VALEUR ] ... ]`, `[ [ START END VALUE ] ... ]`},
	"NOTECOUTS": {`"CARNET DEPART [ [ SUCCESSEUR COUT ] ... DE :? ]  OU  ( NOTECOUTS "CARNET DEPART [ [ SUCCESSEUR COUT ] ... DE :? ] COUTMAX )`,
		`"NOTEBOOK START [ [ SUCCESSOR COST ] ... OF :? ]  OR  ( RECORDCOSTS "NOTEBOOK START [ [ SUCCESSOR COST ] ... OF :? ] MAXCOST )`},
	"PREMIERVRAI":    {`DEBUT FIN [ CONDITION SUR :? ]`, `START END [ CONDITION ON :? ]`},
	"COMPOSANTES":    {`LISTE [ VOISINS DE :? ]`, `LIST [ NEIGHBORS OF :? ]`},
	"TRITOPOLOGIQUE": {`LISTE [ SUIVANTS DE :? ]`, `LIST [ NEXT OF :? ]`},
	"ARBRECOUVRANT":  {`[ [ A B COUT ] ... ]`, `[ [ A B COST ] ... ]`},
	"TOUTESDISTANCES": {`"CARNET LISTE [ [ SUCCESSEUR COUT ] ... DE :? ]`,
		`"NOTEBOOK LIST [ [ SUCCESSOR COST ] ... OF :? ]`},
	"DISTANCEEDITION": {`MOT1 MOT2  OU  LISTE1 LISTE2`, `WORD1 WORD2  OR  LIST1 LIST2`},
	"CHEMIN": {`DEPART [ SUCCESSEURS DE :? ] [ BUT ATTEINT PAR :? ]`,
		`START [ SUCCESSORS OF :? ] [ GOAL REACHED BY :? ]`},
	"CHEMINCOUT": {`DEPART [ [ SUCCESSEUR COUT ] ... DE :? ] [ BUT ATTEINT PAR :? ]`,
		`START [ [ SUCCESSOR COST ] ... OF :? ] [ GOAL REACHED BY :? ]`},
	"CHEMINESTIME": {`DEPART [ [ SUCCESSEUR COUT ] ... DE :? ] [ BUT ATTEINT PAR :? ] [ COUT RESTANT ESTIME POUR :? ]`,
		`START [ [ SUCCESSOR COST ] ... OF :? ] [ GOAL REACHED BY :? ] [ ESTIMATED COST LEFT FOR :? ]`},
	"INTERVALLE": {`DEBUT FIN  OU  ( INTERVALLE DEBUT FIN PAS )`,
		`START END  OR  ( RANGE START END STEP )`},
	"PRODUITCARTESIEN": {`LISTE N  OU  ( PRODUITCARTESIEN LISTE1 LISTE2 ... )`,
		`LIST N  OR  ( CARTESIAN LIST1 LIST2 ... )`},
	"VERSBASE": {`N BASE  OU  ( VERSBASE N BASE LARGEUR )`, `N BASE  OR  ( TOBASE N BASE WIDTH )`},
	"HEXA":     {`N  OU  ( HEXA N LARGEUR )`, `N  OR  ( HEX N WIDTH )`},
	"OCTAL":    {`N  OU  ( OCTAL N LARGEUR )`, `N  OR  ( OCT N WIDTH )`},
	"BINAIRE":  {`N  OU  ( BINAIRE N LARGEUR )`, `N  OR  ( BIN N WIDTH )`},
}

const (
	sepFormes   = " ; "
	attendFr    = " ATTEND : "
	attendEn    = " EXPECTS: "
	pasAssezDe  = "PAS ASSEZ DE DONNEES POUR "
	tropDeDonne = "TROP DE DONNEES POUR "
)

// erreur de donnees de la primitive up (nom tel qu'ecrit) : on rappelle ses formes
func avecFormes(up string, err error) error {
	fr, _, ok := lookupHelp(up)
	if !ok {
		return err
	}
	f, ok := formesAttendues[fr]
	if !ok {
		return err
	}
	return errors.New(err.Error() + sepFormes + up + attendFr + f[0])
}

// une erreur de cette primitive meme (et pas d'un appel imbrique), qu'elle
// porte le nom ecrit ou le nom francais (FOREACH -> POURCHAQUE)
func erreurDeDonnees(up string, err error) bool {
	m := err.Error()
	nom, ok := strings.CutPrefix(m, pasAssezDe)
	if !ok {
		if nom, ok = strings.CutPrefix(m, tropDeDonne); !ok {
			return false
		}
	}
	if nom == up {
		return true
	}
	fr, _, ok := lookupHelp(up)
	return ok && nom == fr
}

// "<erreur> ; X ATTEND : formes" -> anglais ; faux si le message n'a pas cette forme
func localizeFormes(msg string) (string, bool) {
	i := strings.LastIndex(msg, sepFormes)
	if i < 0 {
		return "", false
	}
	tete, queue := msg[:i], msg[i+len(sepFormes):]
	j := strings.Index(queue, attendFr)
	if j < 0 {
		return "", false
	}
	nom, formes := queue[:j], queue[j+len(attendFr):]
	for _, f := range formesAttendues {
		if f[0] == formes {
			return fmt.Sprintf("%s%s%s%s%s", localizeErr(tete), sepFormes, primNameEN(nom), attendEn, f[1]), true
		}
	}
	return "", false
}
