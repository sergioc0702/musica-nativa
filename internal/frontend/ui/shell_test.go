package ui

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"

	geom "musica-nativa/internal/frontend/geometry"
)

func TestNativeFloatingBoundsAndZOrder(t *testing.T) {
	for _, size := range []image.Point{image.Pt(900, 466), image.Pt(1600, 806)} {
		r := geom.ClampFloating(image.Rect(-100, 500, 2400, 1600), size.X, size.Y)
		if r.Min.X < 8 || r.Min.Y < 8 || r.Max.X > size.X-8 || r.Max.Y > size.Y-8 || r.Dx() < 320 || r.Dy() < 250 {
			t.Fatalf("bad bounds %v for %v", r, size)
		}
	}
	var shell Shell
	shell.Toggle(0)
	shell.Toggle(2)
	shell.raise(0)
	if shell.Top() != 0 {
		t.Fatal("raise did not reorder")
	}
	shell.Toggle(0)
	if shell.Top() != 2 {
		t.Fatal("close did not reveal earlier panel")
	}
}

func TestNativeFloatingPointerDragAndResize(t *testing.T) {
	var router input.Router
	var ops op.Ops
	var shell Shell
	shell.Toggle(0)
	panel := &shell.Panels[0]
	panel.Rect = image.Rect(100, 100, 500, 420)
	frame := func() {
		ops.Reset()
		g := layout.Context{Ops: &ops, Source: router.Source(), Constraints: layout.Exact(image.Pt(1000, 700))}
		shell.UpdateFloat(g, 0, 1000, 700)
		r := panel.Rect
		FloatHit(g, image.Rect(r.Min.X, r.Min.Y, r.Max.X-100, r.Min.Y+40), &panel.Move, pointer.CursorGrab)
		FloatHit(g, image.Rect(r.Max.X-22, r.Max.Y-22, r.Max.X, r.Max.Y), &panel.Resize, pointer.CursorSouthEastResize)
		router.Frame(&ops)
	}
	move := func(kind pointer.Kind, x, y float32) {
		router.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y)})
		frame()
	}
	frame()
	move(pointer.Press, 120, 120)
	move(pointer.Move, 220, 170)
	move(pointer.Release, 220, 170)
	if panel.Rect.Min != image.Pt(200, 150) {
		t.Fatalf("drag result %v", panel.Rect)
	}
	move(pointer.Press, 595, 465)
	move(pointer.Move, 665, 515)
	move(pointer.Release, 665, 515)
	if panel.Rect.Dx() != 470 || panel.Rect.Dy() != 370 {
		t.Fatalf("resize result %v", panel.Rect)
	}
}
