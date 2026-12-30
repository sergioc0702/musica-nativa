package library

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	geom "musica-nativa/internal/frontend/geometry"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeHomeRankingClick(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui.State{Page: "Inicio", Material: material.NewTheme(), Bridge: &session.Bridge{Jobs: make(chan session.Command, 8)}}
	tracks := []ui.Song{{ID: "a", Title: "Primera", Available: true}, {ID: "b", Title: "Segunda", Available: true}}
	frame := func() {
		ops.Reset()
		homeTopRanking(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(900, 200))}, 900, ui.PlaybackState{}, tracks)
		router.Frame(&ops)
	}
	frame()
	pos := f32.Pt(125, 38+6+geom.HomeRankRowHeight+25)
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	if len(u.Jobs) != 1 || !u.QueueDirty || u.Page != "Inicio" {
		t.Fatalf("click on ranking failed: %s jobs=%d", u.Page, len(u.Jobs))
	}
}
