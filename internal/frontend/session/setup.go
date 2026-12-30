package session

import (
	"gioui.org/app"

	"musica-nativa/internal/contract"
	"musica-nativa/internal/domain/library"
)

// New prepara los canales antes de iniciar el trabajo en segundo plano.
func New(w *app.Window) *Bridge {
	return &Bridge{
		Window:         w,
		Jobs:           make(chan Command, 64),
		Images:         make(chan CoverKey, 32),
		Results:        make(chan Cover, 32),
		Refresh:        make(chan bool, 1),
		States:         make(chan contract.AppState, 2),
		HistoryUpdates: make(chan library.ListeningHistory, 1),
		ScanUpdates:    make(chan contract.ScanProgress, 1),
		Errors:         make(chan error, 4),
		Stop:           make(chan struct{}),
		Done:           make(chan struct{}),
	}
}
