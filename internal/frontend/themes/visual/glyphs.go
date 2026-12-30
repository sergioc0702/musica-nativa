package visual

import "golang.org/x/exp/shiny/iconvg"

// Glyphs maps the shared icon resources to their theme-specific variants.
type Glyphs map[*byte][]byte

// Polygon encodes one filled icon from closed contours of x,y pairs.
func (glyphs Glyphs) Polygon(key []byte, contours ...[]float32) {
	var e iconvg.Encoder
	e.Reset(iconvg.Metadata{ViewBox: iconvg.DefaultViewBox, Palette: iconvg.DefaultPalette})
	for i, points := range contours {
		if i == 0 {
			e.StartPath(0, points[0], points[1])
		} else {
			e.ClosePathAbsMoveTo(points[0], points[1])
		}
		for j := 2; j < len(points); j += 2 {
			e.AbsLineTo(points[j], points[j+1])
		}
	}
	e.ClosePathEndPath()
	data, err := e.Bytes()
	if err != nil {
		panic(err)
	}
	glyphs[&key[0]] = data
}
