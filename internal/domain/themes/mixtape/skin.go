package mixtape

import (
	"image/color"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/colorutil"
)

type Skin struct{ Shell, Paper, Ink, Stripe, Glass, Deck, DeckInk, Key, KeyInk, Meter color.NRGBA }

func rgb(v int) color.NRGBA {
	return color.NRGBA{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255}
}

var skins = map[string]Skin{
	"mixtape-ahumado":    {rgb(0x3a383e), rgb(0xece6d6), rgb(0x1d1a15), rgb(0xc63f2b), rgb(0xc8c2b4), rgb(0x0c0c0e), rgb(0xf3f0ea), rgb(0xe9542f), rgb(0x1b0a05), rgb(0x3fbac2)},
	"mixtape-naranja":    {rgb(0x2a2320), rgb(0xfbf1dc), rgb(0x2a1a10), rgb(0xee7a23), rgb(0xd9cbb0), rgb(0x1f1208), rgb(0xfbf1dc), rgb(0xffb36b), rgb(0x2a2320), rgb(0xfbf1dc)},
	"mixtape-cinta-azul": {rgb(0x2f5fd0), rgb(0xffffff), rgb(0x131c3a), rgb(0xffd23f), rgb(0xbccbea), rgb(0x0c1a48), rgb(0xe9edf8), rgb(0xffd23f), rgb(0x131c3a), rgb(0xff6f91)},
	"mixtape-menta":      {rgb(0x21312f), rgb(0xf6f1e3), rgb(0x1d2a28), rgb(0xff6f59), rgb(0xcfd8cf), rgb(0x0d2320), rgb(0xf6f1e3), rgb(0xff6f59), rgb(0x2a0a05), rgb(0xff6f59)},
	"mixtape-chicle":     {rgb(0x2fc7bb), rgb(0xffffff), rgb(0x3a1030), rgb(0xff3d81), rgb(0xffe3ef), rgb(0xffd1e3), rgb(0x3a0f2c), rgb(0xffe14d), rgb(0x3a0f2c), rgb(0xffe14d)},
	"mixtape-uva":        {rgb(0x241043), rgb(0xf3ecff), rgb(0x241043), rgb(0xffb400), rgb(0xd6cbe8), rgb(0x170a2c), rgb(0xf3ecff), rgb(0xffb400), rgb(0x241043), rgb(0xff5fa2)},
}

func LookupSkin(id string) (Skin, bool) { c, ok := skins[id]; return c, ok }

// ResolveSkin aplica los colores propios de Mixtape a una paleta integrada o
// deriva una carcasa coherente para una paleta personalizada de la familia.
func ResolveSkin(t themes.Theme, b, s, f, a color.NRGBA) Skin {
	if c, ok := LookupSkin(t.ID); ok && t.BuiltIn {
		return c
	}
	paper := colorutil.Blend(f, rgb(0xf5ead3), 76)
	deck := colorutil.Blend(b, rgb(0x101014), 60)
	return Skin{colorutil.Blend(s, deck, 40), paper, colorutil.OnAccent(paper), a, colorutil.Blend(paper, s, 35), deck, colorutil.OnAccent(deck), a, colorutil.OnAccent(a), colorutil.Blend(a, f, 45)}
}
