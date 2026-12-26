//go:build !wails

package gioapp

import (
	"gioui.org/font"
	"gioui.org/text"
	visualid "musica-nativa/internal/themes/identity"
)

// UI composition owns the active shaper; identity assets do not depend on it.
func (u *ui) applyNativeIdentity(design string) {
	identity := visualid.ForDesign(design)
	if u.th == nil || u.identity == identity {
		return
	}
	u.identity = identity
	u.th.Face = identity.Typeface()
	u.th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(identity.Faces()))
}

func (u *ui) nativeIdentityFont(f font.Font, size int, bold bool) font.Font {
	return u.identity.Font(f, bold, size >= typeSection)
}
