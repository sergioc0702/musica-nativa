package standardgio

import (
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/goregular"

	"musica-nativa/internal/frontend/themes/visual"
)

// Gio loads entire font tables, not just the glyphs on screen. The desktop
// design only uses upright regular, bold and medium: keep those exact fonts
// without parsing nine unused italic, mono and small-cap faces.
var Faces = visual.LazyFaces(nil, goregular.TTF, gobold.TTF, gomedium.TTF)

var Identity = visual.NewIdentity("", "", 0, 0, 0, Faces, nil)
