//go:build !windows && !darwin

package render

import (
	"gioui.org/app"
	"gioui.org/io/system"
)

func handleVue(e app.ViewEvent) uintptr {
	if e.Valid() {
		return 1
	}
	return 0
}

// X11 ; Gio v0.10 ignore ActionRaise sous Wayland
func premierPlan(w *app.Window, h uintptr) {
	w.Perform(system.ActionRaise)
}
