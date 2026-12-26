//go:build !wails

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
)

func TestNativeHomeRankingClick(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{page: "Inicio", th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}}
	tracks := []song{{ID: "a", Title: "Primera", Available: true}, {ID: "b", Title: "Segunda", Available: true}}
	frame := func() {
		ops.Reset()
		u.homeTopRanking(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(900, 200))}, 900, PlaybackState{}, tracks)
		router.Frame(&ops)
	}
	frame()
	pos := f32.Pt(125, 38+6+geom.HomeRankRowHeight+25)
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	if len(u.jobs) != 1 || !u.queueDirty || u.page != "Inicio" {
		t.Fatalf("click on ranking failed: %s jobs=%d", u.page, len(u.jobs))
	}
}
