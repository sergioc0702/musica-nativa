//go:build !wails

// Package visual defines native visual identity without importing the application.
package visual

import "gioui.org/font"

// An identity belongs to a design, never to a palette. The widget tree and
// action semantics are shared; only faces and glyph assets vary.
type Identity struct {
	body, display                           font.Typeface
	bodyWeight, strongWeight, displayWeight font.Weight
	faces                                   func() []font.FontFace
	glyphs                                  map[*byte][]byte
}

// NewIdentity keeps a stable identity with lazy font parsing and semantic glyphs.
func NewIdentity(body, display font.Typeface, bodyWeight, strongWeight, displayWeight font.Weight, faces func() []font.FontFace, glyphs map[*byte][]byte) Identity {
	return Identity{body: body, display: display, bodyWeight: bodyWeight, strongWeight: strongWeight, displayWeight: displayWeight, faces: faces, glyphs: glyphs}
}
func (i *Identity) ResolveGlyph(data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	if glyph := i.glyphs[&data[0]]; len(glyph) != 0 {
		return glyph
	}
	return data
}

// Typeface is the ordinary reading face, not a decorative indicator.
func (i *Identity) Typeface() font.Typeface { return i.body }

// Faces returns the shared immutable collection. It is loaded lazily once.
func (i *Identity) Faces() []font.FontFace { return i.faces() }

// Font selects the family and weight for the requested semantic role.
func (i *Identity) Font(f font.Font, bold, display bool) font.Font {
	if i == nil || i.display == "" {
		return f
	}
	if bold && display {
		f.Typeface = i.display
		f.Weight = i.displayWeight
	} else if bold {
		f.Weight = i.strongWeight
	} else {
		f.Weight = i.bodyWeight
	}
	return f
}

// Glyphs is a snapshot of the semantic mappings used by tests and tools.
func (i *Identity) Glyphs() map[*byte][]byte {
	out := make(map[*byte][]byte, len(i.glyphs))
	for k, v := range i.glyphs {
		out[k] = v
	}
	return out
}
