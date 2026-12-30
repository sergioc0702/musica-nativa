//go:build windows

package window

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	geom "musica-nativa/internal/frontend/geometry"
	"musica-nativa/internal/frontend/settings"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeUpdateScreenFirstClickOnlyPrepares(t *testing.T) {
	// No real connection or installation: inject a fake release just as a
	// completed check would. The first button must not enter a busy phase.
	o := nativeTestOffer("abc", "hash")
	u := &ui.State{Material: material.NewTheme(), Page: "Actualizaciones"}
	u.UpdateState.FinishCheck(&o, nil, time.Now())
	var router input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		settings.UpdatePanel(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(800, 650)), Now: time.Now()}, 0, 0, 800, 650)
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
	if u.UpdateConfirmVersion != o.Version || u.UpdateState.Snapshot().Busy {
		t.Fatal("first click installed or failed to prepare")
	}
	frame() // render the invalidated confirmation before clicking its new controls
	click(200, 282)
	if u.UpdateConfirmVersion != "" || u.UpdateState.Snapshot().Busy {
		t.Fatal("cancel did not clear confirmation")
	}
}

func TestNativeUpdateNoticeOpensPageWithoutInstalling(t *testing.T) {
	o := nativeTestOffer("abc", "hash")
	for _, size := range []image.Point{image.Pt(1600, 900), image.Pt(900, 560)} {
		var router input.Router
		var ops op.Ops
		u := &ui.State{Material: material.NewTheme(), Page: "Inicio"}
		u.UpdateState.FinishCheck(&o, nil, time.Now())
		side := geom.ChromeGeometry(size.X, size.Y, false, 1).Sidebar
		frame := func() {
			ops.Reset()
			drawNativeSidebar(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Now: time.Now()}, side, size.X)
			router.Frame(&ops)
		}
		frame()
		pos := f32.Pt(float32(side.Min.X+side.Dx()/2), float32(side.Max.Y-79))
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		if u.Page != "Actualizaciones" || u.UpdateState.Snapshot().Busy || u.UpdateConfirmVersion != "" {
			t.Fatalf("%v: aviso no navego de forma segura; pagina=%q", size, u.Page)
		}
	}
}

func TestUpdateOfferIsLocalToWindow(t *testing.T) {
	first, other := new(ui.State), new(ui.State)
	offer := nativeTestOffer("v2", "test")
	checked := time.Date(2026, time.June, 1, 10, 0, 0, 0, time.UTC)
	first.UpdateState.BeginCheck()
	first.UpdateState.FinishCheck(&offer, nil, checked)
	offer.Version = "changed"
	if got := first.UpdateState.Snapshot(); got.Version != "v99.0.0" || !got.Checked.Equal(checked) {
		t.Fatal(got)
	}
	if got := other.UpdateState.Snapshot(); got.Phase != "idle" || !got.Checked.IsZero() || got.Version != "" {
		t.Fatal(got)
	}
}
