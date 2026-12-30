package vaporwavegio

import (
	_ "embed"
	"math"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"golang.org/x/exp/shiny/iconvg"

	icons "musica-nativa/internal/frontend/lucideicons"
	standardgio "musica-nativa/internal/frontend/themes/standard"
	"musica-nativa/internal/frontend/themes/visual"
)

//go:embed fonts/SpaceGrotesk-Medium.ttf
var nativeSpaceMedium []byte

//go:embed fonts/SpaceGrotesk-Bold.ttf
var nativeSpaceBold []byte

//go:embed fonts/VT323-Regular.ttf
var nativeVHSTTF []byte

//go:embed fonts/LICENSE-SpaceGrotesk.txt
var nativeSpaceLicense string

//go:embed fonts/LICENSE-VT323.txt
var nativeVHSLicense string

// The medium and bold static instances are built from the original
// Android variable font, so Gio never needs to load or vary it per frame.
var nativeVaporwaveFaces = sync.OnceValue(func() []font.FontFace {
	var faces []font.FontFace
	for _, b := range [][]byte{nativeSpaceMedium, nativeSpaceBold, nativeVHSTTF} {
		f, err := opentype.ParseCollection(b)
		if err != nil {
			panic(err)
		}
		faces = append(faces, f...)
	}
	return append(faces, standardgio.Faces()...)
})
var Identity = visual.NewIdentity("Space Grotesk, Go", "Space Grotesk, Go", font.Medium, font.Bold, font.Bold, nativeVaporwaveFaces, nativeVaporwaveGlyphs())

// Neon line art, not pixel masks or physical keys. Semantic mappings keep
// next/previous, favorite/filled and volume/mute distinguishable.
func nativeVaporwaveGlyphs() map[*byte][]byte {
	out := map[*byte][]byte{}
	type shape = []float32
	ln := func(x, y, x2, y2 float32) shape {
		dx, dy := x2-x, y2-y
		l := float32(math.Hypot(float64(dx), float64(dy)))
		if l == 0 {
			l = 1
		}
		a, b := -dy*2.6/l, dx*2.6/l
		return shape{x + a, y + b, x2 + a, y2 + b, x2 - a, y2 - b, x - a, y - b}
	}
	lines := func(pts ...float32) []shape {
		var s []shape
		for i := 0; i+3 < len(pts); i += 2 {
			s = append(s, ln(pts[i], pts[i+1], pts[i+2], pts[i+3]))
		}
		return s
	}
	circle := func(x, y, r float32) []shape {
		var a []shape
		for i := 0; i < 12; i++ {
			t, z := float64(i)*math.Pi/6, float64(i+1)*math.Pi/6
			a = append(a, ln(x+r*float32(math.Cos(t)), y+r*float32(math.Sin(t)), x+r*float32(math.Cos(z)), y+r*float32(math.Sin(z))))
		}
		return a
	}
	encode := func(key []byte, shapes ...shape) {
		var e iconvg.Encoder
		e.Reset(iconvg.Metadata{ViewBox: iconvg.DefaultViewBox, Palette: iconvg.DefaultPalette})
		for i, p := range shapes {
			if i == 0 {
				e.StartPath(0, p[0], p[1])
			} else {
				e.ClosePathAbsMoveTo(p[0], p[1])
			}
			for j := 2; j < len(p); j += 2 {
				e.AbsLineTo(p[j], p[j+1])
			}
		}
		e.ClosePathEndPath()
		b, err := e.Bytes()
		if err != nil {
			panic(err)
		}
		out[&key[0]] = b
	}
	encode(icons.House, append(lines(-27, -2, 0, -26, 27, -2, 27, 24, -27, 24, -27, -2), lines(-8, 24, -8, 6, 8, 6, 8, 24)...)...)
	encode(icons.Music2, append(lines(-4, 14, -4, -21, 25, -27, 25, 7), append(circle(-12, 17, 9), circle(17, 10, 9)...)...)...)
	encode(icons.Disc3, append(lines(-26, -26, 26, -26, 26, 26, -26, 26, -26, -26), append(circle(0, 0, 15), circle(0, 0, 4)...)...)...)
	encode(icons.Mic, append(circle(0, -10, 13), lines(-25, 26, -23, 17, -13, 7, 13, 7, 23, 17, 25, 26)...)...)
	heart := shape{-27, -9, -19, -21, -8, -21, 0, -13, 8, -21, 19, -21, 27, -9, 24, 4, 0, 27, -24, 4, -27, -9}
	encode(icons.Heart, lines(heart...)...)
	encode(icons.HeartFilled, heart)
	encode(icons.ListMusic, ln(-25, -20, 25, -20), ln(-25, -8, 25, -8), ln(-25, 4, 6, 4), ln(18, 3, 18, 21), ln(18, 21, 8, 21), ln(18, 3, 27, 0))
	encode(icons.ChartNoAxesColumnIncreasing, ln(-28, 6, 28, 6), ln(-24, 14, 24, 14), ln(-19, 22, 19, 22), ln(-17, 0, -12, -13), ln(-12, -13, 0, -21), ln(0, -21, 12, -13), ln(12, -13, 17, 0))
	encode(icons.Settings, ln(-25, -19, 25, -19), ln(-25, 0, 25, 0), ln(-25, 19, 25, 19), ln(-12, -26, -12, -12), ln(12, -7, 12, 7), ln(-3, 12, -3, 26))
	encode(icons.Search, append(circle(-5, -5, 18), ln(9, 9, 26, 26))...)
	encode(icons.PlayFilled, shape{-16, -23, 24, 0, -16, 23})
	encode(icons.PauseFilled, shape{-20, -23, -7, -23, -7, 23, -20, 23}, shape{7, -23, 20, -23, 20, 23, 7, 23})
	encode(icons.SkipBack, shape{22, -21, -13, 0, 22, 21}, ln(-23, -23, -23, 23))
	encode(icons.SkipForward, shape{-22, -21, 13, 0, -22, 21}, ln(23, -23, 23, 23))
	encode(icons.Captions, append(lines(-27, -21, 27, -21, 27, 18, -8, 18, -20, 27, -20, 18, -27, 18, -27, -21), ln(-16, -7, 16, -7), ln(-16, 6, 8, 6))...)
	encode(icons.SlidersHorizontal, ln(-22, -21, -22, 21), ln(-11, -12, -11, 12), ln(0, -26, 0, 26), ln(11, -12, 11, 12), ln(22, -21, 22, 21))
	encode(icons.Volume2, append(append(lines(-27, -9, -13, -9, 1, -23, 1, 23, -13, 9, -27, 9, -27, -9), lines(11, -12, 17, -6, 17, 6, 11, 12)...), lines(21, -22, 29, -12, 29, 12, 21, 22)...)...)
	encode(icons.VolumeX, append(lines(-27, -9, -13, -9, 1, -23, 1, 23, -13, 9, -27, 9, -27, -9), ln(10, -12, 28, 12), ln(28, -12, 10, 12))...)
	return out
}

func Licenses() string { return nativeSpaceLicense + "\n\n" + nativeVHSLicense }
