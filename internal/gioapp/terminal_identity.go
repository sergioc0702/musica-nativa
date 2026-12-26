//go:build gio

package gioapp

import (
	_ "embed"
	"gioui.org/font"
	"gioui.org/font/opentype"
	"sync"
)

//go:embed identityfonts/JetBrainsMono-Regular.ttf
var terminalRegularTTF []byte

//go:embed identityfonts/JetBrainsMono-Bold.ttf
var terminalBoldTTF []byte

//go:embed identityfonts/LICENSE-JetBrainsMono.txt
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
	return append(faces, nativeFontFaces()...)
})
var nativeTerminalIdentity = nativeIdentity{
	body: "JetBrains Mono, Go", display: "JetBrains Mono, Go",
	bodyWeight: font.Normal, strongWeight: font.Bold, displayWeight: font.Bold,
	faces: nativeTerminalFaces, glyphs: nativeTerminalGlyphs(),
}
