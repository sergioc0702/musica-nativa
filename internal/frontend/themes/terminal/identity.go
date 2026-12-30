package terminalgio

import (
	_ "embed"

	"gioui.org/font"

	standardgio "musica-nativa/internal/frontend/themes/standard"
	"musica-nativa/internal/frontend/themes/visual"
)

//go:embed fonts/JetBrainsMono-Regular.ttf
var terminalRegularTTF []byte

//go:embed fonts/JetBrainsMono-Bold.ttf
var terminalBoldTTF []byte

//go:embed fonts/LICENSE-JetBrainsMono.txt
var nativeTerminalFontLicense string

var nativeTerminalFaces = visual.LazyFaces(standardgio.Faces, terminalRegularTTF, terminalBoldTTF)

var Identity = visual.NewIdentity("JetBrains Mono, Go", "JetBrains Mono, Go", font.Normal, font.Bold, font.Bold, nativeTerminalFaces, nativeTerminalGlyphs())

func Licenses() string { return nativeTerminalFontLicense }
