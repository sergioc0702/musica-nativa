package palette

import (
	"musica-nativa/internal/domain/themes"
	vaporwavetheme "musica-nativa/internal/domain/themes/vaporwave"
)

// Vaporwave define los colores de la escena. La ventana solo los dibuja.
type VaporwaveSkin = vaporwavetheme.Skin

func VaporwaveSkinForTheme(t themes.Theme) VaporwaveSkin {
	b, s, f, _, a := ThemePalette(t)
	return vaporwavetheme.ResolveSkin(themes.Theme(t), b, s, f, a)
}
