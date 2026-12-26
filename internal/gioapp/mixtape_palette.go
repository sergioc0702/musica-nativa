//go:build !wails

package gioapp

import (
	"musica-nativa/internal/themes"
	mixtapetheme "musica-nativa/internal/themes/mixtape"
)

// El paquete de familia es dueño de la receta de color; gioapp solo conserva
// este alias para componer la vista con sus primitivas de dibujo.
type nativeMixtapeSkin = mixtapetheme.Skin

func nativeMixtapeSkinForTheme(t Theme) nativeMixtapeSkin {
	b, s, f, _, a := nativeThemePalette(t)
	return mixtapetheme.ResolveSkin(themes.Theme(t), b, s, f, a)
}
