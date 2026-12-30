package palette

import (
	"musica-nativa/internal/domain/themes"
	mixtapetheme "musica-nativa/internal/domain/themes/mixtape"
)

// El paquete de familia es dueño de la receta de color; gioapp solo conserva
// este alias para componer la vista con sus primitivas de dibujo.
type MixtapeSkin = mixtapetheme.Skin

func MixtapeSkinForTheme(t themes.Theme) MixtapeSkin {
	b, s, f, _, a := ThemePalette(t)
	return mixtapetheme.ResolveSkin(themes.Theme(t), b, s, f, a)
}
