# GoLogo for VS Code

*[Version française plus bas](#gologo-pour-vs-code-fr).*

Write [GoLogo](https://gologo.be-root.com/) programs in VS Code and run them in a
GoLogo window with one click.

## Requirements

GoLogo **3.2 or later** must be installed on the computer: the extension does not
include it. Download it from the
[releases page](https://github.com/clamy54/gologo/releases). The extension finds it
in the usual install locations and in the `PATH`; otherwise, set `gologo.path`.

## Features

- **Syntax highlighting** of `.glg` files, French and English primitives, upper or
  lower case.
- **Run** (▶ button at the top of the editor, or **F5**): saves the file and runs it
  in a GoLogo window. When the program ends, the window shows
  `END OF PROGRAM: PRESS A KEY TO CLOSE`; press a key to close it. What the program
  prints, and its error, also appear in the **GoLogo** output panel.
- **▶ Run** links above the program and above each procedure without inputs
  (`TO SQUARE` … `END`): the file is loaded, then the procedure is called.
- **Stop** (■ button, or **Shift+F5**): interrupts the program like Ctrl+C in
  GoLogo; the window then waits for a key. Click Stop again to close the window.
- **Convert to Upper Case** (command palette): the selection, or the whole file.

## Upper and lower case

The GoLogo console types everything in upper case. In VS Code you can write in
lower case: primitive and procedure names work the same way, but a quoted word keeps
its case (`PRINT "Hello` prints `Hello`). To get the GoLogo look, use
**Convert to Upper Case**, or set `gologo.uppercaseOnSave`.

## Working folder

Files read or written by the program (`READFILE`, `SAVE`, `OPENREAD`…) are looked
for in the folder of the file being run (setting `gologo.workDir`: `file` or
`workspace`). A name typed in upper case also finds a file written in lower case.

## Settings

| Setting | Default | |
|---|---|---|
| `gologo.path` | empty | GoLogo executable; empty = search automatically |
| `gologo.workDir` | `file` | working folder: the file's, or the workspace root |
| `gologo.language` | `auto` | language GoLogo starts in: `auto`, `fr`, `en` |
| `gologo.codeLens` | `true` | ▶ Run links |
| `gologo.uppercaseOnSave` | `false` | upper case when saving |

Running is disabled in a folder that is not trusted (Restricted Mode). The GoLogo
window needs VS Code to run on the same computer: it does not open in a remote
session (SSH, WSL, container).

---

<a id="gologo-pour-vs-code-fr"></a>

# GoLogo pour VS Code

Écrivez vos programmes [GoLogo](https://gologo.be-root.com/) dans VS Code et
exécutez-les d'un clic dans une fenêtre GoLogo.

## Prérequis

GoLogo **3.2 ou plus** doit être installé sur l'ordinateur : l'extension ne le
contient pas. Téléchargez-le sur la
[page des versions](https://github.com/clamy54/gologo/releases). L'extension le
trouve aux emplacements d'installation habituels et dans le `PATH` ; sinon,
renseignez `gologo.path`.

## Fonctions

- **Coloration** des fichiers `.glg`, primitives françaises et anglaises, en
  majuscules ou en minuscules.
- **Exécuter** (bouton ▶ en haut de l'éditeur, ou **F5**) : enregistre le fichier et
  l'exécute dans une fenêtre GoLogo. À la fin du programme, la fenêtre affiche
  `FIN DU PROGRAMME : UNE TOUCHE POUR FERMER` ; une touche la ferme. Ce que le
  programme écrit, et son erreur, s'affichent aussi dans le panneau de sortie
  **GoLogo**.
- Liens **▶ Exécuter** au-dessus du programme et de chaque procédure sans paramètre
  (`POUR CARRE` … `FIN`) : le fichier est chargé, puis la procédure appelée.
- **Arrêter** (bouton ■, ou **Maj+F5**) : interrompt le programme comme Ctrl+C dans
  GoLogo ; la fenêtre attend ensuite une touche. Cliquez de nouveau sur Arrêter pour
  la fermer.
- **Mettre en majuscules** (palette de commandes) : la sélection, ou tout le fichier.

## Majuscules et minuscules

La console GoLogo tape tout en majuscules. Dans VS Code, vous pouvez écrire en
minuscules : les noms de primitives et de procédures marchent pareil, mais un mot
cité garde sa casse (`ECRIS "Bonjour` affiche `Bonjour`). Pour retrouver l'allure
de GoLogo, utilisez **Mettre en majuscules**, ou activez `gologo.uppercaseOnSave`.

## Dossier de travail

Les fichiers lus ou écrits par le programme (`LISFICHIER`, `SAUVE`,
`OUVRELECTURE`…) sont cherchés dans le dossier du fichier exécuté (réglage
`gologo.workDir` : `file` ou `workspace`). Un nom tapé en majuscules retrouve aussi
un fichier écrit en minuscules.

## Réglages

| Réglage | Défaut | |
|---|---|---|
| `gologo.path` | vide | exécutable GoLogo ; vide = recherche automatique |
| `gologo.workDir` | `file` | dossier de travail : celui du fichier, ou la racine de l'espace de travail |
| `gologo.language` | `auto` | langue de démarrage de GoLogo : `auto`, `fr`, `en` |
| `gologo.codeLens` | `true` | liens ▶ Exécuter |
| `gologo.uppercaseOnSave` | `false` | majuscules à l'enregistrement |

L'exécution est désactivée dans un dossier non approuvé (mode restreint). La
fenêtre GoLogo demande que VS Code tourne sur le même ordinateur : elle ne s'ouvre
pas dans une session distante (SSH, WSL, conteneur).
