// Package scenes renders the visual compositions for each theme family.
package scenes

import (
	"image"

	"musica-nativa/internal/frontend/ui"
)

func DrawBackground(u *ui.State, g ui.Context, x, y, w, h int) {
	id := ui.ThemeImageID(u.ActiveTheme().BackgroundImage)
	if u.AuroraChrome {
		DrawAuroraGradient(g, image.Rect(x, y, x+w, y+h), 0, true, AuroraBackdrop)
	}
	if u.DrawThemeStoredImage(g, x, y, w, h, id, ui.ThemeBackgroundSize) {
		// Keep text legible while leaving a visible backdrop on the center pane.
		shade := ui.Background
		shade.A = 168
		ui.Box(g, x, y, w, h, 0, shade)
	}
}
