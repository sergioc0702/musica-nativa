//go:build gio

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

func TestNativeFloatChromeResponsive(t *testing.T) {
	for _, sz := range []image.Point{image.Pt(340, 260), image.Pt(440, 430), image.Pt(720, 620)} {
		r := image.Rectangle{Min: image.Pt(20, 30), Max: image.Pt(20+sz.X, 30+sz.Y)}
		q := nativeFloatChromeGeometry(r)
		for _, c := range []image.Rectangle{q.Drag, q.Title, q.Icon, q.Expand, q.Close, q.Body, q.Resize} {
			if c.Empty() || !c.In(r) {
				t.Fatalf("overflow: %+v", q)
			}
		}
		if q.Drag.Overlaps(q.Expand) || q.Drag.Overlaps(q.Close) || q.Title.Overlaps(q.Expand) || q.Expand.Overlaps(q.Close) || q.Body.Overlaps(q.Resize) {
			t.Fatalf("overlap %+v", q)
		}
	}
}
func TestNativeFloatRowGeometry(t *testing.T) {
	for _, w := range []int{280, 312, 400, 650} {
		b := nativeFloatEQRowGeometry(w)
		if !b.Slider.In(b.Row) || b.Frequency.Overlaps(b.Slider) || b.Slider.Overlaps(b.Value) || b.Slider.Dx() < 100 || b.Row.Dy() > 32 {
			t.Fatalf("equalizer %d: %+v", w, b)
		}
		q := nativeFloatQueueRowGeometry(w)
		rs := []image.Rectangle{q.Rank, q.Art, q.Title, q.Artist, q.Duration}
		for i, r := range rs {
			if !r.In(q.Row) || r.Empty() {
				t.Fatalf("queue overflow: %+v", q)
			}
			for _, p := range rs[:i] {
				if r.Overlaps(p) {
					t.Fatalf("queue overlap %+v", q)
				}
			}
		}
	}
	if nativeFloatLyricHeight(20) != 44 || nativeFloatLyricHeight(90) < 104 {
		t.Fatal("lyrics not adapted to text")
	}
}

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
