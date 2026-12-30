// Package frontend is the entry point for the native desktop interface.
package frontend

import (
	"musica-nativa/internal/contract"
	"musica-nativa/internal/frontend/ui"
	"musica-nativa/internal/frontend/window"
)

func Run(open contract.OpenSession, updates contract.Updates) {
	window.Run(open, updates)
}

func IconLicense() string { return ui.IconLicense() }
