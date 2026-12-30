//go:build !windows

package platform

import (
	"gioui.org/app"

	"musica-nativa/internal/domain/themes"
)

func (c *WindowChrome) View(e app.ViewEvent, theme themes.Theme) {}
func (c *WindowChrome) Sync(theme themes.Theme)                  {}
func SystemReducedMotion() bool                                  { return false }
