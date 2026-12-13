package render

import (
	"golang.org/x/sys/windows"

	"gioui.org/app"
)

var procSwitchToThisWindow = windows.NewLazySystemDLL("user32.dll").NewProc("SwitchToThisWindow")

func handleVue(e app.ViewEvent) uintptr {
	if v, ok := e.(app.Win32ViewEvent); ok {
		return v.HWND
	}
	return 0
}

// appele par la boucle d'evenements. le verrou de premier plan refuse
// SetForegroundWindow a un processus lance en fond (l'extension VS Code) ;
// SwitchToThisWindow (celui d'Alt+Tab) passe, et restaure une fenetre reduite.
// ni AttachThreadInput (touche a la file clavier de l'appli active) ni
// HWND_TOPMOST (ActionRaise de Gio). hors de la boucle : si l'appli active ne
// repond plus, seule cette goroutine attend
func premierPlan(w *app.Window, h uintptr) {
	go func() {
		// la fenetre a pu se fermer entre-temps : HWND a nous, sinon rien
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(windows.HWND(h), &pid); err != nil ||
			pid != windows.GetCurrentProcessId() {
			return
		}
		procSwitchToThisWindow.Call(h, 1)
	}()
}
