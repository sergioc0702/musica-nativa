package mixtape

import (
	"image/color"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/colorutil"
)

type Skin struct{ Shell, Paper, Ink, Stripe, Glass, Deck, DeckInk, Key, KeyInk, Meter color.NRGBA }

var skins = map[string]Skin{
	"mixtape-ahumado": {
		Shell: colorutil.RGB(0x3a383e), Paper: colorutil.RGB(0xece6d6),
		Ink: colorutil.RGB(0x1d1a15), Stripe: colorutil.RGB(0xc63f2b),
		Glass: colorutil.RGB(0xc8c2b4), Deck: colorutil.RGB(0x0c0c0e),
		DeckInk: colorutil.RGB(0xf3f0ea), Key: colorutil.RGB(0xe9542f),
		KeyInk: colorutil.RGB(0x1b0a05), Meter: colorutil.RGB(0x3fbac2),
	},
	"mixtape-naranja": {
		Shell: colorutil.RGB(0x2a2320), Paper: colorutil.RGB(0xfbf1dc),
		Ink: colorutil.RGB(0x2a1a10), Stripe: colorutil.RGB(0xee7a23),
		Glass: colorutil.RGB(0xd9cbb0), Deck: colorutil.RGB(0x1f1208),
		DeckInk: colorutil.RGB(0xfbf1dc), Key: colorutil.RGB(0xffb36b),
		KeyInk: colorutil.RGB(0x2a2320), Meter: colorutil.RGB(0xfbf1dc),
	},
	"mixtape-cinta-azul": {
		Shell: colorutil.RGB(0x2f5fd0), Paper: colorutil.RGB(0xffffff),
		Ink: colorutil.RGB(0x131c3a), Stripe: colorutil.RGB(0xffd23f),
		Glass: colorutil.RGB(0xbccbea), Deck: colorutil.RGB(0x0c1a48),
		DeckInk: colorutil.RGB(0xe9edf8), Key: colorutil.RGB(0xffd23f),
		KeyInk: colorutil.RGB(0x131c3a), Meter: colorutil.RGB(0xff6f91),
	},
	"mixtape-menta": {
		Shell: colorutil.RGB(0x21312f), Paper: colorutil.RGB(0xf6f1e3),
		Ink: colorutil.RGB(0x1d2a28), Stripe: colorutil.RGB(0xff6f59),
		Glass: colorutil.RGB(0xcfd8cf), Deck: colorutil.RGB(0x0d2320),
		DeckInk: colorutil.RGB(0xf6f1e3), Key: colorutil.RGB(0xff6f59),
		KeyInk: colorutil.RGB(0x2a0a05), Meter: colorutil.RGB(0xff6f59),
	},
	"mixtape-chicle": {
		Shell: colorutil.RGB(0x2fc7bb), Paper: colorutil.RGB(0xffffff),
		Ink: colorutil.RGB(0x3a1030), Stripe: colorutil.RGB(0xff3d81),
		Glass: colorutil.RGB(0xffe3ef), Deck: colorutil.RGB(0xffd1e3),
		DeckInk: colorutil.RGB(0x3a0f2c), Key: colorutil.RGB(0xffe14d),
		KeyInk: colorutil.RGB(0x3a0f2c), Meter: colorutil.RGB(0xffe14d),
	},
	"mixtape-uva": {
		Shell: colorutil.RGB(0x241043), Paper: colorutil.RGB(0xf3ecff),
		Ink: colorutil.RGB(0x241043), Stripe: colorutil.RGB(0xffb400),
		Glass: colorutil.RGB(0xd6cbe8), Deck: colorutil.RGB(0x170a2c),
		DeckInk: colorutil.RGB(0xf3ecff), Key: colorutil.RGB(0xffb400),
		KeyInk: colorutil.RGB(0x241043), Meter: colorutil.RGB(0xff5fa2),
	},
}

func LookupSkin(id string) (Skin, bool) { c, ok := skins[id]; return c, ok }

// ResolveSkin aplica los colores propios de Mixtape a una paleta integrada o
// deriva una carcasa coherente para una paleta personalizada de la familia.
func ResolveSkin(t themes.Theme, b, s, f, a color.NRGBA) Skin {
	if c, ok := LookupSkin(t.ID); ok && t.BuiltIn {
		return c
	}
	paper := colorutil.Blend(f, colorutil.RGB(0xf5ead3), 76)
	deck := colorutil.Blend(b, colorutil.RGB(0x101014), 60)
	return Skin{colorutil.Blend(s, deck, 40), paper, colorutil.OnAccent(paper), a, colorutil.Blend(paper, s, 35), deck, colorutil.OnAccent(deck), a, colorutil.OnAccent(a), colorutil.Blend(a, f, 45)}
}
