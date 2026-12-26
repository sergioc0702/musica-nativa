//go:build !wails

package gioapp

import (
	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// newWindowBridge prepara los canales antes de iniciar el trabajo en segundo plano.
func newWindowBridge(w *app.Window) *bridge {
	return &bridge{
		Window:         w,
		jobs:           make(chan command, 64),
		images:         make(chan coverKey, 32),
		results:        make(chan cover, 32),
		refresh:        make(chan bool, 1),
		states:         make(chan AppState, 2),
		historyUpdates: make(chan ListeningHistory, 1),
		scanUpdates:    make(chan ScanProgress, 1),
		errors:         make(chan error, 4),
		stop:           make(chan struct{}),
		done:           make(chan struct{}),
	}
}

// newWindowUI configura la primera pantalla y los controles de cada sección.
func newWindowUI(b *bridge) *ui {
	u := &ui{
		bridge:                 b,
		th:                     material.NewTheme(),
		page:                   "Inicio",
		buttons:                map[string]*widget.Clickable{},
		cache:                  map[coverKey]paint.ImageOp{},
		pending:                map[coverKey]bool{},
		bench:                  make(chan string, 4),
		animationSystemReduced: nativeSystemReducedMotion(),
		currentQueueIndex:      -1,
	}
	u.applyNativeIdentity("")
	u.list.Axis = layout.Vertical
	u.playlistList.Axis = layout.Vertical
	u.settingsList.Axis = layout.Vertical
	u.playlistName.SingleLine = true
	u.playlistResults = make(chan playlistViewResult, 8)
	u.lyricResults = make(chan nativeLyricResult, 4)
	u.floatLyricsResults = make(chan floatLyricsResult, 4)
	u.lyricTools.results = make(chan nativeLyricToolResult, 4)
	u.lyricList.Axis = layout.Vertical
	u.groupList.Axis = layout.Vertical
	u.extraList.Axis = layout.Vertical
	u.lyricActive = -1
	u.search.SingleLine = true
	u.themeUI.init()
	return u
}
