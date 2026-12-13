package render

import (
	"github.com/ebitengine/purego/objc"

	"gioui.org/app"
	"gioui.org/io/system"
)

func handleVue(e app.ViewEvent) uintptr {
	if v, ok := e.(app.AppKitViewEvent); ok {
		return v.View
	}
	return 0
}

// appele par la boucle d'evenements, la vue vivante. sort la fenetre du Dock et
// la passe devant : depuis macOS 14 l'activation demandee par une appli en fond
// est souvent ignoree, orderFrontRegardless la rend quand meme visible
func premierPlan(w *app.Window, h uintptr) {
	w.Run(func() { // fil principal
		win := objc.ID(h).Send(objc.RegisterName("window"))
		if win == 0 {
			return
		}
		if objc.Send[bool](win, objc.RegisterName("isMiniaturized")) {
			win.Send(objc.RegisterName("deminiaturize:"), objc.ID(0))
		}
		win.Send(objc.RegisterName("orderFrontRegardless"))
	})
	w.Perform(system.ActionRaise) // activation + fenetre cle
}
