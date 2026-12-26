//go:build !wails

package gioapp

import (
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	"strings"
	"testing"
)

func TestNativeFloatLyricWrapsLongText(t *testing.T) {
	var ops op.Ops
	u := &ui{th: material.NewTheme()}
	g := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 500))}
	short := u.floatLyricTextRow(g, 300, LyricLine{Text: "Texto breve"}, true, false)
	ops.Reset()
	long := u.floatLyricTextRow(g, 300, LyricLine{Text: strings.Repeat("palabras de prueba visual ", 10)}, true, true)
	if long.Size.Y <= short.Size.Y || long.Size.Y <= 64 {
		t.Fatalf("long row did not wrap: %v %v", long.Size, short.Size)
	}
}
