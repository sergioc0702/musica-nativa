//go:build gio

package main

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	"testing"
)

func TestNativeNowPlayingAlbumLinkPreservesIdentity(t *testing.T) {
	var router input.Router
	var ops op.Ops
	a := song{ID: "a", Title: "Una", Artist: "Artista A", Album: "Igual", Available: true}
	b := song{ID: "b", Title: "Otra", Artist: "Artista B", Album: "Igual", Available: true}
	u := &ui{th: material.NewTheme(), page: "Inicio"}
	u.library.Tracks = []song{a, b}
	u.search.SetText("filtro anterior")
	frame := func() {
		ops.Reset()
		u.nowPlayingGroupLink(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(220, 40))}, image.Rect(0, 0, 220, 24), b, true)
		router.Frame(&ops)
	}
	frame()
	pos := f32.Pt(80, 12)
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
	frame()
	if u.page != "Grupo" || !u.groupAlbum || len(u.rows) != 1 || u.rows[0].ID != "b" || u.query != "" {
		t.Fatalf("wrong album: %s %+v", u.page, u.rows)
	}
}
func TestNativeNowPlayingOnlyContextActions(t *testing.T) {
	var router input.Router
	var ops op.Ops
	track := song{ID: "a", Title: "Una", Path: "a.wav", Available: true}
	u := &ui{th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}, page: "Inicio"}
	r := image.Rect(0, 0, 300, 36)
	frame := func() {
		ops.Reset()
		u.nowPlayingContextActions(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(300, 100))}, r, track, false)
		router.Frame(&ops)
	}
	frame()
	for _, id := range []string{"queue", "lyrics", "repeat", "heart"} {
		if u.buttons[id] != nil {
			t.Fatal("duplicated player control", id)
		}
	}
	cell := nativeNowPlayingActionCells(r, 2)[0]
	pos := f32.Pt(float32(cell.Min.X+10), 18)
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
	frame()
	if len(u.jobs) != 1 || !u.queueDirty {
		t.Fatal("enqueue failed")
	}
}
func TestNativeNowPlayingFileDetailsUseKnownMetadata(t *testing.T) {
	if got := nativeNowPlayingFileInfo(song{Format: "flac", Year: 2024, SizeBytes: 10 * 1024 * 1024}); got != "FLAC · 2024 · 10.0 MiB" {
		t.Fatal(got)
	}
	if got := nativeNowPlayingFileInfo(song{}); got != "" {
		t.Fatalf("invented metadata %q", got)
	}
}
