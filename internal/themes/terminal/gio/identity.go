//go:build !wails

package terminalgio

import (
	_ "embed"
	"gioui.org/font"
	"gioui.org/font/opentype"
	standardgio "musica-nativa/internal/themes/standard/gio"
	"musica-nativa/internal/themes/visual"
	"sync"
)

//go:embed fonts/JetBrainsMono-Regular.ttf
var terminalRegularTTF []byte

//go:embed fonts/JetBrainsMono-Bold.ttf
var terminalBoldTTF []byte

//go:embed fonts/LICENSE-JetBrainsMono.txt
var nativeTerminalFontLicense string

var nativeTerminalFaces = sync.OnceValue(func() []font.FontFace {
	var faces []font.FontFace
	for _, data := range [][]byte{terminalRegularTTF, terminalBoldTTF} {
		f, err := opentype.ParseCollection(data)
		if err != nil {
			panic(err)
		}
		faces = append(faces, f...)
	}
	return append(faces, standardgio.Faces()...)
})
var Identity = visual.NewIdentity("JetBrains Mono, Go", "JetBrains Mono, Go", font.Normal, font.Bold, font.Bold, nativeTerminalFaces, nativeTerminalGlyphs())

func Licenses() string { return nativeTerminalFontLicense }
