package player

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

func TestNativeNowPlayingAlbumLinkPreservesIdentity(t *testing.T) {
	var router input.Router
	var ops op.Ops
	a := ui.Song{ID: "a", Title: "Una", Artist: "Artista A", Album: "Igual", Available: true}
	b := ui.Song{ID: "b", Title: "Otra", Artist: "Artista B", Album: "Igual", Available: true}
	u := &ui.State{Material: material.NewTheme(), Page: "Inicio"}
	u.Library.Tracks = []ui.Song{a, b}
	u.Search.SetText("filtro anterior")
	frame := func() {
		ops.Reset()
		nowPlayingGroupLink(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(220, 40))}, image.Rect(0, 0, 220, 24), b, true)
		router.Frame(&ops)
	}
	frame()
	pos := f32.Pt(80, 12)
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
	frame()
	if u.Page != "Grupo" || !u.GroupAlbum || len(u.Rows) != 1 || u.Rows[0].ID != "b" || u.Query != "" {
		t.Fatalf("wrong album: %s %+v", u.Page, u.Rows)
	}
}

func TestNativeNowPlayingOnlyContextActions(t *testing.T) {
	var router input.Router
	var ops op.Ops
	track := ui.Song{ID: "a", Title: "Una", Path: "a.wav", Available: true}
	u := &ui.State{Material: material.NewTheme(), Bridge: &session.Bridge{Jobs: make(chan session.Command, 8)}, Page: "Inicio"}
	r := image.Rect(0, 0, 334, 700)
	frame := func() {
		ops.Reset()
		clear(u.UsedButtons)
		DrawNowPlaying(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(r.Size())}, r, ui.PlaybackState{Path: track.Path}, track)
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
	if u.NowPlayingMenuTrack != track.ID {
		t.Fatal("cover menu did not open")
	}
	for _, id := range []string{"queue", "lyrics", "repeat", "heart"} {
		if _, ok := u.UsedButtons[id]; ok {
			t.Fatal("duplicated player control", id)
		}
	}
	cell := geom.NowPlayingActionCells(artwork, 2)[0]
	click(f32.Pt(float32(cell.Min.X+20), float32(cell.Min.Y+15)))
	if len(u.Jobs) != 1 || !u.QueueDirty || u.NowPlayingMenuTrack != "" {
		t.Fatal("enqueue failed or menu remained open")
	}
}

func TestNativeNowPlayingFileDetailsUseKnownMetadata(t *testing.T) {
	if got := ui.NowPlayingFileInfo(ui.Song{Format: "flac", Year: 2024, SizeBytes: 10 * 1024 * 1024}); got != "FLAC · 2024 · 10.0 MiB" {
		t.Fatal(got)
	}
	if got := ui.NowPlayingFileInfo(ui.Song{}); got != "" {
		t.Fatalf("invented metadata %q", got)
	}
}

func TestNativeDetailsNoPersistentActionButtons(t *testing.T) {
	var ops op.Ops
	var router input.Router
	track := ui.Song{ID: "a", Path: "a.wav", Title: "Una", Artist: "Artista", Album: "Album", Available: true}
	u := &ui.State{Material: material.NewTheme(), Bridge: &session.Bridge{Jobs: make(chan session.Command, 8)}}
	r := image.Rect(0, 0, 334, 700)
	DrawNowPlaying(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(r.Size())}, r, ui.PlaybackState{Path: track.Path}, track)
	for _, id := range []string{"addqueue", "addtoplaylist", "heart"} {
		if _, ok := u.UsedButtons[id]; ok {
			t.Fatalf("persistent control: %s", id)
		}
	}
}
