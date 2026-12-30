package visual

import (
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

// LazyFaces parses embedded fonts on first use, in priority order. Any
// fallback faces are shared with the base family and always come last.
func LazyFaces(fallback func() []font.FontFace, fonts ...[]byte) func() []font.FontFace {
	return sync.OnceValue(func() []font.FontFace {
		faces := make([]font.FontFace, 0, len(fonts))
		for _, data := range fonts {
			parsed, err := opentype.ParseCollection(data)
			if err != nil {
				panic(err)
			}
			faces = append(faces, parsed...)
		}
		if fallback != nil {
			faces = append(faces, fallback()...)
		}
		return faces
	})
}
