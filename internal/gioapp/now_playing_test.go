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
	r := image.Rect(0, 0, 334, 700)
	frame := func() {
		ops.Reset()
		clear(u.usedButtons)
		u.drawNativeNowPlaying(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(r.Size())}, r, PlaybackState{Path: track.Path}, track)
		router.Frame(&ops)
	}
	click := func(pos f32.Point) {
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
		frame()
	}
	frame()
	artwork := geom.NowPlayingGeometry(r).Artwork
	click(f32.Pt(float32(artwork.Min.X+20), float32(artwork.Min.Y+20)))
	if u.nowPlayingMenuTrack != track.ID {
		t.Fatal("cover menu did not open")
	}
	for _, id := range []string{"queue", "lyrics", "repeat", "heart"} {
		if _, ok := u.usedButtons[id]; ok {
			t.Fatal("duplicated player control", id)
		}
	}
	cell := geom.NowPlayingActionCells(artwork, 2)[0]
	click(f32.Pt(float32(cell.Min.X+20), float32(cell.Min.Y+15)))
	if len(u.jobs) != 1 || !u.queueDirty || u.nowPlayingMenuTrack != "" {
		t.Fatal("enqueue failed or menu remained open")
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

func TestNativeDetailsNoPersistentActionButtons(t *testing.T) {
	var ops op.Ops
	var router input.Router
	track := song{ID: "a", Path: "a.wav", Title: "Una", Artist: "Artista", Album: "Album", Available: true}
	u := &ui{th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}}
	r := image.Rect(0, 0, 334, 700)
	u.drawNativeNowPlaying(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(r.Size())}, r, PlaybackState{Path: track.Path}, track)
	for _, id := range []string{"addqueue", "addtoplaylist", "heart"} {
		if _, ok := u.usedButtons[id]; ok {
			t.Fatalf("persistent control: %s", id)
		}
	}
}
