package ui

import (
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/family"
	"musica-nativa/internal/frontend/platform"
	"musica-nativa/internal/frontend/session"
)

// New configura la primera pantalla y los controles de cada sección.
func New(b *session.Bridge) *State {
	u := &State{
		Bridge:                 b,
		Material:               material.NewTheme(),
		Page:                   "Inicio",
		Buttons:                map[string]*widget.Clickable{},
		Cache:                  map[session.CoverKey]paint.ImageOp{},
		Pending:                map[session.CoverKey]bool{},
		Bench:                  make(chan string, 4),
		AnimationSystemReduced: platform.SystemReducedMotion(),
		CurrentQueueIndex:      -1,
	}
	u.ApplyIdentity(designfamily.Standard)
	u.List.Axis = layout.Vertical
	u.Playlists.List.Axis = layout.Vertical
	u.SettingsList.Axis = layout.Vertical
	u.Playlists.Name.SingleLine = true
	u.Playlists.Results = make(chan PlaylistViewResult, 8)
	u.Lyrics.Results = make(chan LyricResult, 4)
	u.Lyrics.FloatResults = make(chan FloatLyricsResult, 4)
	u.Lyrics.Tools.Results = make(chan LyricToolResult, 4)
	u.Lyrics.List.Axis = layout.Vertical
	u.GroupList.Axis = layout.Vertical
	u.ExtraList.Axis = layout.Vertical
	u.Lyrics.Active = -1
	u.Search.SingleLine = true
	u.ThemeUI.Init()
	return u
}
