//go:build windows

package window

import (
	"musica-nativa/internal/frontend/settings"
	"musica-nativa/internal/frontend/ui"
)

// Triggered once after the first healthy frame, never by a polling timer.
// The executable/marker checks and network request are off the UI thread.
func checkNativeUpdatesAtStartup(u *ui.State) {
	go func() {
		installed := u.Updates.Installed()
		if !u.UpdateState.BeginStartupCheck(installed) {
			return
		}
		u.Invalidate()
		settings.RunUpdateCheck(u)
	}()
}
