package vaporwave

import (
	"image/color"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/colorutil"
)

type Skin struct{ Sky1, Sky2, Sun1, Sun2, Grid, Floor, Palm, Deck, ChromaA, ChromaB color.NRGBA }

var skins = map[string]Skin{
	"vaporwave-atardecer-rosa": {
		Sky1: colorutil.RGB(0x2a1146), Sky2: colorutil.RGB(0xff71ce),
		Sun1: colorutil.RGB(0xfffb96), Sun2: colorutil.RGB(0xff71ce),
		Grid: colorutil.RGB(0x01cdfe), Floor: colorutil.RGB(0x120622),
		Palm: colorutil.RGB(0x120622), Deck: colorutil.RGB(0x2a1146),
		ChromaA: colorutil.RGB(0xff2a6d), ChromaB: colorutil.RGB(0x05d9e8),
	},
	"vaporwave-menta-y-lila": {
		Sky1: colorutil.RGB(0x211e44), Sky2: colorutil.RGB(0xb967ff),
		Sun1: colorutil.RGB(0x05ffa1), Sun2: colorutil.RGB(0xb967ff),
		Grid: colorutil.RGB(0x05ffa1), Floor: colorutil.RGB(0x0e0c20),
		Palm: colorutil.RGB(0x0e0c20), Deck: colorutil.RGB(0x211e44),
		ChromaA: colorutil.RGB(0xb967ff), ChromaB: colorutil.RGB(0x05ffa1),
	},
	"vaporwave-noche-purpura": {
		Sky1: colorutil.RGB(0x0d0518), Sky2: colorutil.RGB(0x5a1f8f),
		Sun1: colorutil.RGB(0xff71ce), Sun2: colorutil.RGB(0xb967ff),
		Grid: colorutil.RGB(0xb967ff), Floor: colorutil.RGB(0x08030f),
		Palm: colorutil.RGB(0x08030f), Deck: colorutil.RGB(0x170a2b),
		ChromaA: colorutil.RGB(0xff71ce), ChromaB: colorutil.RGB(0x01cdfe),
	},
	"vaporwave-durazno": {
		Sky1: colorutil.RGB(0x3a1c30), Sky2: colorutil.RGB(0xff8fa3),
		Sun1: colorutil.RGB(0xffe29a), Sun2: colorutil.RGB(0xff8fa3),
		Grid: colorutil.RGB(0xffb38a), Floor: colorutil.RGB(0x1c0c17),
		Palm: colorutil.RGB(0x1c0c17), Deck: colorutil.RGB(0x3a1c30),
		ChromaA: colorutil.RGB(0xff8fa3), ChromaB: colorutil.RGB(0xffe29a),
	},
	"vaporwave-oceano": {
		Sky1: colorutil.RGB(0x0b2742), Sky2: colorutil.RGB(0x2ec4b6),
		Sun1: colorutil.RGB(0xffffff), Sun2: colorutil.RGB(0x01cdfe),
		Grid: colorutil.RGB(0xff71ce), Floor: colorutil.RGB(0x03101d),
		Palm: colorutil.RGB(0x03101d), Deck: colorutil.RGB(0x0b2742),
		ChromaA: colorutil.RGB(0xff71ce), ChromaB: colorutil.RGB(0x01cdfe),
	},
	"vaporwave-cromo": {
		Sky1: colorutil.RGB(0xd7d0f0), Sky2: colorutil.RGB(0xffc2e2),
		Sun1: colorutil.RGB(0xffffff), Sun2: colorutil.RGB(0xff9fd0),
		Grid: colorutil.RGB(0x6b4fd8), Floor: colorutil.RGB(0xcfc8e8),
		Palm: colorutil.RGB(0x3a3155), Deck: colorutil.RGB(0xd7d0f0),
		ChromaA: colorutil.RGB(0xff9fd0), ChromaB: colorutil.RGB(0x6b4fd8),
	},
}

func LookupSkin(id string) (Skin, bool) { c, ok := skins[id]; return c, ok }

// ResolveSkin aplica la identidad de una paleta integrada o deriva los tonos
// de escena desde los colores de una paleta Vaporwave personalizada.
func ResolveSkin(t themes.Theme, b, s, f, a color.NRGBA) Skin {
	if c, ok := LookupSkin(t.ID); ok && t.BuiltIn {
		return c
	}
	floor := colorutil.Blend(b, colorutil.RGB(0x100820), 45)
	return Skin{s, colorutil.Blend(s, a, 45), colorutil.Blend(a, f, 55), a, colorutil.Blend(a, f, 20), floor, floor, s, a, colorutil.Blend(a, f, 40)}
}
