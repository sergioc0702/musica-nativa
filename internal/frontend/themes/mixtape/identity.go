package mixtapegio

import (
	_ "embed"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"golang.org/x/exp/shiny/iconvg"

	icons "musica-nativa/internal/frontend/lucideicons"
	standardgio "musica-nativa/internal/frontend/themes/standard"
	"musica-nativa/internal/frontend/themes/visual"
)

//go:embed fonts/BricolageGrotesque-Medium.ttf
var nativeBricolageMedium []byte

//go:embed fonts/BricolageGrotesque-Bold.ttf
var nativeBricolageBold []byte

//go:embed fonts/ReenieBeanie-Regular.ttf
var nativeReenie []byte

//go:embed fonts/LICENSE-BricolageGrotesque.txt
var nativeBricolageLicense string

//go:embed fonts/LICENSE-ReenieBeanie.txt
var nativeReenieLicense string

var nativeMixtapeFaces = sync.OnceValue(func() []font.FontFace {
	var faces []font.FontFace
	for _, b := range [][]byte{nativeBricolageMedium, nativeBricolageBold, nativeReenie} {
		f, err := opentype.ParseCollection(b)
		if err != nil {
			panic(err)
		}
		faces = append(faces, f...)
	}
	return append(faces, standardgio.Faces()...)
})
var Identity = visual.NewIdentity("Bricolage Grotesque, Go", "Bricolage Grotesque, Go", font.Medium, font.Bold, font.Bold, nativeMixtapeFaces, nativeMixtapeGlyphs())

// Original physical-control glyphs, encoded once. Non-cassette-specific
// commands retain the app's familiar semantic symbols.
func nativeMixtapeGlyphs() map[*byte][]byte {
	out := map[*byte][]byte{}
	poly := func(key []byte, shapes ...[]float32) {
		var e iconvg.Encoder
		e.Reset(iconvg.Metadata{ViewBox: iconvg.DefaultViewBox, Palette: iconvg.DefaultPalette})
		for i, pts := range shapes {
			if i == 0 {
				e.StartPath(0, pts[0], pts[1])
			} else {
				e.ClosePathAbsMoveTo(pts[0], pts[1])
			}
			for j := 2; j < len(pts); j += 2 {
				e.AbsLineTo(pts[j], pts[j+1])
			}
		}
		e.ClosePathEndPath()
		b, err := e.Bytes()
		if err != nil {
			panic(err)
		}
		out[&key[0]] = b
	}
	rect := func(x, y, x2, y2 float32) []float32 { return []float32{x, y, x2, y, x2, y2, x, y2} }
	poly(icons.PlayFilled, []float32{-18, -24, 22, 0, -18, 24})
	poly(icons.PauseFilled, rect(-20, -24, -6, 24), rect(6, -24, 20, 24))
	poly(icons.SkipBack, rect(-26, -21, -18, 21), []float32{21, -23, -15, 0, 21, 23})
	poly(icons.SkipForward, rect(18, -21, 26, 21), []float32{-21, -23, 15, 0, -21, 23})
	// Tape cartridge: outlined shell and rectangular reel apertures.
	poly(icons.Disc3, rect(-28, -20, 28, -15), rect(-28, 15, 28, 20), rect(-28, -15, -23, 15), rect(23, -15, 28, 15), rect(-17, -8, -5, 5), rect(5, -8, 17, 5), rect(-5, 8, 5, 12))
	poly(icons.ChartNoAxesColumnIncreasing, rect(-28, -26, 28, -20), rect(-28, 20, 28, 26), rect(-28, -20, -23, 20), rect(23, -20, 28, 20), rect(-17, -11, -5, 5), rect(5, -11, 17, 5), rect(-10, 12, 10, 17))
	poly(icons.ListMusic, rect(-26, -24, 26, -19), rect(-26, -11, 26, -6), rect(-26, 2, 12, 7), rect(17, 2, 26, 23), rect(2, 18, 17, 23))
	poly(icons.SlidersHorizontal, rect(-26, -22, 26, -18), rect(-26, -2, 26, 2), rect(-26, 18, 26, 22), rect(-18, -27, -9, -13), rect(7, -7, 16, 7), rect(-4, 13, 5, 27))
	poly(icons.House, []float32{-29, -3, 0, -29, 29, -3, 22, 2, 0, -19, -22, 2}, rect(-22, 2, -15, 24), rect(15, 2, 22, 24), rect(-22, 19, 22, 25), rect(-6, 9, 6, 24))
	poly(icons.Music2, rect(-3, -27, 4, 14), rect(4, -27, 25, -20), rect(-24, 8, 4, 24), rect(18, -20, 25, 0))
	poly(icons.Mic, rect(-9, -27, 9, 5), rect(-22, -4, -15, 14), rect(15, -4, 22, 14), rect(-22, 10, 22, 17), rect(-3, 17, 3, 27), rect(-14, 25, 14, 30))
	poly(icons.Heart, []float32{-28, -10, -19, -22, -8, -22, 0, -13, 8, -22, 19, -22, 28, -10, 27, 3, 0, 28, -27, 3, -28, -10, -20, -9, -20, 0, 0, 19, 20, 0, 20, -9, 16, -15, 9, -15, 0, -5, -9, -15, -16, -15, -20, -9})
	poly(icons.HeartFilled, []float32{-28, -10, -19, -22, -8, -22, 0, -13, 8, -22, 19, -22, 28, -10, 27, 3, 0, 28, -27, 3})
	poly(icons.Settings, rect(-27, -20, 27, -15), rect(-27, -2, 27, 3), rect(-27, 16, 27, 21), rect(-19, -25, -10, -10), rect(9, -7, 18, 8), rect(-6, 11, 3, 26))
	poly(icons.Search, rect(-21, -26, 10, -20), rect(-26, -20, -20, 10), rect(10, -20, 16, 10), rect(-21, 10, 10, 16), []float32{10, 8, 29, 27, 24, 32, 5, 13})
	poly(icons.Volume2, rect(-27, -9, -14, 9), []float32{-14, -9, 2, -24, 2, 24, -14, 9}, rect(11, -12, 17, 12), rect(23, -22, 28, 22))
	poly(icons.VolumeX, rect(-27, -9, -14, 9), []float32{-14, -9, 2, -24, 2, 24, -14, 9}, []float32{9, -15, 28, 10, 23, 15, 4, -10}, []float32{23, -15, 28, -10, 9, 15, 4, 10})
	return out
}

func Licenses() string { return nativeBricolageLicense + "\n\n" + nativeReenieLicense }
