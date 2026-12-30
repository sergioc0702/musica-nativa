package ui

import (
	"image"
	"time"

	"gioui.org/op/paint"
	"gioui.org/widget"

	"musica-nativa/internal/frontend/palette"
)

type TerminalConsole struct {
	Input widget.Editor
	Logs  [5]string
	Count int
}

func (c *TerminalConsole) Append(msg string) {
	if c.Count < len(c.Logs) {
		c.Logs[c.Count] = msg
		c.Count++
		return
	}
	copy(c.Logs[:], c.Logs[1:])
	c.Logs[len(c.Logs)-1] = msg
}

type TerminalMotion struct {
	TrackID, CoverID string
	Start            time.Time
}

type VaporwaveBackdropKey struct {
	Size  image.Point
	Skin  palette.VaporwaveSkin
	Scene bool
}

type VaporwaveBackdrop struct {
	Key   VaporwaveBackdropKey
	Image paint.ImageOp
}
