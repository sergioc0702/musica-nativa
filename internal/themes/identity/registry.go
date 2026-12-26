//go:build !wails

// Package identity resolves native visual identities by persisted family ID.
package identity

import (
	"gioui.org/font"
	brutalistagio "musica-nativa/internal/themes/brutalista/gio"
	"musica-nativa/internal/themes/family"
	mixtapegio "musica-nativa/internal/themes/mixtape/gio"
	standardgio "musica-nativa/internal/themes/standard/gio"
	terminalgio "musica-nativa/internal/themes/terminal/gio"
	vaporwavegio "musica-nativa/internal/themes/vaporwave/gio"
	"musica-nativa/internal/themes/visual"
)

type Identity = visual.Identity

var nativeIdentities = map[string]*Identity{
	designfamily.Brutalista: &brutalistagio.Identity,
	designfamily.Terminal:   &terminalgio.Identity,
	designfamily.Mixtape:    &mixtapegio.Identity,
	designfamily.Vaporwave:  &vaporwavegio.Identity,
}

func ForDesign(design string) *Identity {
	if t, ok := nativeIdentities[design]; ok {
		return t
	}
	return &standardgio.Identity
}
func Glyph(design string, data []byte) []byte { return ForDesign(design).ResolveGlyph(data) }
func Licenses() string {
	return brutalistagio.Licenses() + "\n\n" + terminalgio.Licenses() + "\n\n" + mixtapegio.Licenses() + "\n\n" + vaporwavegio.Licenses()
}
func StandardFaces() []font.FontFace { return standardgio.Faces() }
