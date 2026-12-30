package player

import (
	"image"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/ui"
)

func TestNativeFloatLyricWrapsLongText(t *testing.T) {
	var ops op.Ops
	u := &ui.State{Material: material.NewTheme()}
	g := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 500))}
	short := floatLyricTextRow(u, g, 300, ui.LyricLine{Text: "Texto breve"}, true, false)
	ops.Reset()
	long := floatLyricTextRow(u, g, 300, ui.LyricLine{Text: strings.Repeat("palabras de prueba visual ", 10)}, true, true)
	if long.Size.Y <= short.Size.Y || long.Size.Y <= 64 {
		t.Fatalf("long row did not wrap: %v %v", long.Size, short.Size)
	}
}
