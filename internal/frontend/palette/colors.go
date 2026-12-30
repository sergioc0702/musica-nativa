// Package palette converts theme colors into drawing colors.
package palette

import (
	"fmt"
	"image/color"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/colorutil"
	"musica-nativa/internal/domain/themes/standard"
)

func BlendTheme(a, b color.NRGBA, weight int) color.NRGBA {
	return colorutil.Blend(a, b, weight)
}

func ThemePalette(t themes.Theme) (background, surface, text, subtle, accent color.NRGBA) {
	def := standard.Nocturno()
	return ParseInk(t.Background, ParseInk(def.Background, RGB(0x121214))),
		ParseInk(t.Surface, ParseInk(def.Surface, RGB(0x1d1d21))),
		ParseInk(t.Text, ParseInk(def.Text, RGB(0xf4f4f6))),
		ParseInk(t.Muted, ParseInk(def.Muted, RGB(0xa1a1aa))),
		ParseInk(t.Accent, ParseInk(def.Accent, RGB(0xff7a59)))
}

func RGB(v int) color.NRGBA {
	return color.NRGBA{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255}
}

func ParseInk(s string, fallback color.NRGBA) color.NRGBA {
	var v int
	if _, err := fmt.Sscanf(s, "#%06x", &v); err == nil {
		return RGB(v)
	}
	return fallback
}
