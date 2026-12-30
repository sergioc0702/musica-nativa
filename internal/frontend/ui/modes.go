package ui

import (
	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/mixtape"
	"musica-nativa/internal/domain/themes/standard"
	"musica-nativa/internal/domain/themes/terminal"
	"musica-nativa/internal/domain/themes/vaporwave"
)

// A copy of the unchanged palette retains its visual style; a custom palette
// with edits uses the regular components rather than ignoring the new colors.
func UsesAurora(t Theme) bool {
	if UsesBrutalista(t) || UsesTerminal(t) || UsesMixtape(t) || UsesVaporwave(t) {
		return false
	}
	a := standard.Default()
	return t.Background == a.Background && t.Surface == a.Surface && t.Accent == a.Accent && t.Text == a.Text && t.Muted == a.Muted
}

// A native theme design is not inferred from the palette. Only the active
// family's shape policy changes; layout and shared controls remain reusable.
func UsesBrutalista(t Theme) bool { return t.Design == brutalista.Design }

func UsesMixtape(t Theme) bool { return t.Design == mixtape.Design }

func UsesTerminal(t Theme) bool { return t.Design == terminal.Design }

func (u *State) HasScene() bool {
	return u.BrutalistaChrome || u.TerminalChrome || u.MixtapeChrome || u.VaporwaveChrome
}

func UsesVaporwave(t Theme) bool { return t.Design == vaporwave.Design }
