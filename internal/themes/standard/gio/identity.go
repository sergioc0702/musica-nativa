//go:build !wails

package standardgio

import (
	"musica-nativa/internal/themes/visual"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/goregular"
)

// Gio loads entire font tables, not just the glyphs on screen. The desktop
// design only uses upright regular, bold and medium: keep those exact fonts
// without parsing nine unused italic, mono and small-cap faces.
var Faces = sync.OnceValue(func() []font.FontFace {
	faces := make([]font.FontFace, 0, 3)
	for _, data := range [][]byte{goregular.TTF, gobold.TTF, gomedium.TTF} {
		parsed, err := opentype.ParseCollection(data)
		if err != nil {
			panic(err)
		} // embedded, build-time font assets
		faces = append(faces, parsed...)
	}
	return faces
})

var Identity = visual.NewIdentity("", "", 0, 0, 0, Faces, nil)
