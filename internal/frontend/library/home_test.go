package library

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeHomeUsesFrameDate(t *testing.T) {
	u := ui.New(session.New(nil))
	var ops op.Ops
	var router input.Router
	g := layout.Context{
		Ops: &ops, Source: router.Source(),
		Now:         time.Date(2020, time.June, 3, 10, 0, 0, 0, time.Local),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(960, 600)),
	}
	DrawPage(u, g, 0, 960, 600, ui.PlaybackState{}, ui.Song{})
	if u.Home.Day != "2020-06-03" {
		t.Fatalf("home used %q instead of frame date", u.Home.Day)
	}
}

func TestNativeHomeShelfMinimalMetadata(t *testing.T) {
	group := collection.Group{Name: "Álbum", Artist: "Artista de prueba", Tracks: []ui.Song{{ID: "one"}}}
	if got := ui.GroupTileSubtitle(group, true, true); got != "Artista de prueba" {
		t.Fatalf("album metadata %q", got)
	}
	if got := ui.GroupTileSubtitle(group, false, true); got != "1 canción" {
		t.Fatalf("artist metadata %q", got)
	}
	if got := ui.GroupTileSubtitle(group, true, false); got != "Artista de prueba · 1 canción" {
		t.Fatalf("library metadata changed %q", got)
	}
}
