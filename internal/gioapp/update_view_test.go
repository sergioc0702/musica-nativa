//go:build !wails && windows

package gioapp

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	"testing"
	"time"
)

func TestNativeUpdateScreenFirstClickOnlyPrepares(t *testing.T) {
	// No real connection or installation: inject a fake release just as a
	// completed check would. The first button must not enter a busy phase.
	nativeUpdateUI.Lock()
	oldOffer, oldStatus, oldPhase, oldBusy, oldTime := nativeUpdateUI.offer, nativeUpdateUI.status, nativeUpdateUI.phase, nativeUpdateUI.busy, nativeUpdateUI.checked
	o := nativeTestOffer("abc", "hash")
	nativeUpdateUI.offer = &o
	nativeUpdateUI.phase = "available"
	nativeUpdateUI.busy = false
	nativeUpdateUI.status = "Disponible"
	nativeUpdateUI.Unlock()
	t.Cleanup(func() {
		nativeUpdateUI.Lock()
		nativeUpdateUI.offer, nativeUpdateUI.status, nativeUpdateUI.phase, nativeUpdateUI.busy, nativeUpdateUI.checked = oldOffer, oldStatus, oldPhase, oldBusy, oldTime
		nativeUpdateUI.Unlock()
	})
	u := &ui{th: material.NewTheme(), page: "Actualizaciones"}
	var router input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		u.nativeUpdatePanel(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 650)), Now: time.Now()}, 0, 0, 800, 650)
		router.Frame(&ops)
	}
	click := func(x, y float32) {
		p := f32.Pt(x, y)
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p})
		frame()
	}
	frame()
	click(600, 250)
	if u.updateConfirmVersion != o.Version || nativeUpdateUI.snapshot().Busy {
		t.Fatal("first click installed or failed to prepare")
	}
	frame() // render the invalidated confirmation before clicking its new controls
	click(200, 282)
	if u.updateConfirmVersion != "" || nativeUpdateUI.snapshot().Busy {
		t.Fatal("cancel did not clear confirmation")
	}
}

func TestNativeUpdateNoticeOpensPageWithoutInstalling(t *testing.T) {
	nativeUpdateUI.Lock()
	oldOffer, oldStatus, oldPhase, oldBusy, oldTime := nativeUpdateUI.offer, nativeUpdateUI.status, nativeUpdateUI.phase, nativeUpdateUI.busy, nativeUpdateUI.checked
	o := nativeTestOffer("abc", "hash")
	nativeUpdateUI.offer, nativeUpdateUI.phase, nativeUpdateUI.busy = &o, "available", false
	nativeUpdateUI.Unlock()
	t.Cleanup(func() {
		nativeUpdateUI.Lock()
		nativeUpdateUI.offer, nativeUpdateUI.status, nativeUpdateUI.phase, nativeUpdateUI.busy, nativeUpdateUI.checked = oldOffer, oldStatus, oldPhase, oldBusy, oldTime
		nativeUpdateUI.Unlock()
	})
	for _, size := range []image.Point{image.Pt(1600, 900), image.Pt(900, 560)} {
		var router input.Router
		var ops op.Ops
		u := &ui{th: material.NewTheme(), page: "Inicio"}
		side := geom.ChromeGeometry(size.X, size.Y, false, 1).Sidebar
		frame := func() {
			ops.Reset()
			u.drawNativeSidebar(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Now: time.Now()}, side, size.X)
			router.Frame(&ops)
		}
		frame()
		pos := f32.Pt(float32(side.Min.X+side.Dx()/2), float32(side.Max.Y-79))
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		if u.page != "Actualizaciones" || nativeUpdateUI.snapshot().Busy || u.updateConfirmVersion != "" {
			t.Fatalf("%v: aviso no navego de forma segura; pagina=%q", size, u.page)
		}
	}
}
