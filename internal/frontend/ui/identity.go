package ui

import (
	"gioui.org/font"
	"gioui.org/text"

	visualid "musica-nativa/internal/frontend/themes/identity"
)

// UI composition owns the active shaper; identity assets do not depend on it.
func (u *State) ApplyIdentity(design string) {
	identity := visualid.ForDesign(design)
	if u.Material == nil || u.identity == identity {
		return
	}
	u.identity = identity
	u.Material.Face = identity.Typeface()
	u.Material.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(identity.Faces()))
}

func (u *State) nativeIdentityFont(f font.Font, size int, bold bool) font.Font {
	return u.identity.Font(f, bold, size >= TypeSection)
}
