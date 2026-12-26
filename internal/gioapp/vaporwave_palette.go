//go:build !wails

package gioapp

import (
	"musica-nativa/internal/themes"
	vaporwavetheme "musica-nativa/internal/themes/vaporwave"
)

// Vaporwave define los colores de la escena. La ventana solo los dibuja.
type nativeVaporwaveSkin = vaporwavetheme.Skin

func nativeVaporwaveSkinForTheme(t Theme) nativeVaporwaveSkin {
	b, s, f, _, a := nativeThemePalette(t)
	return vaporwavetheme.ResolveSkin(themes.Theme(t), b, s, f, a)
}
