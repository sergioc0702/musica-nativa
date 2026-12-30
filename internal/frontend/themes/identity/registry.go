// Package identity resolves native visual identities by persisted family ID.
package identity

import (
	"gioui.org/font"

	designfamily "musica-nativa/internal/domain/themes/family"
	brutalistagio "musica-nativa/internal/frontend/themes/brutalista"
	mixtapegio "musica-nativa/internal/frontend/themes/mixtape"
	standardgio "musica-nativa/internal/frontend/themes/standard"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
	vaporwavegio "musica-nativa/internal/frontend/themes/vaporwave"
	"musica-nativa/internal/frontend/themes/visual"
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
