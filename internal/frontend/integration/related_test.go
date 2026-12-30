package integration

import (
	"context"
	"image"
	"path/filepath"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"musica-nativa/internal/backend"
	playerview "musica-nativa/internal/frontend/player"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeRelatedGeometryFitsAvailableSpace(t *testing.T) {
	for _, c := range []struct{ h, count, want int }{{60, 3, 0}, {105, 3, 1}, {155, 3, 2}, {240, 3, 3}, {240, 1, 1}} {
		bounds := image.Rect(0, 0, 334, 480+c.h)
		card := image.Rect(0, 0, 334, 480)
		got := playerview.RelatedGeometry(bounds, card, c.count)
		if got.Count != c.want {
			t.Fatalf("height=%d count=%d: %+v", c.h, c.count, got)
		}
		if got.Count > 0 {
			if !got.Card.In(bounds) || got.Card.Overlaps(card) || !got.Heading.In(got.Card) || !got.Link.In(got.Card) || got.Heading.Overlaps(got.Link) {
				t.Fatalf("invalid card: %+v", got)
			}
			for i := 0; i < got.Count; i++ {
				if !got.Rows[i].In(got.Card) || got.Rows[i].Overlaps(got.Heading) {
					t.Fatal("invalid row", got.Rows[i])
				}
			}
		}
	}
}

func TestNativeRelatedCacheInvalidation(t *testing.T) {
	cur := ui.Song{ID: "a", Artist: "Artist", Available: true}
	u := &ui.State{}
	u.Library.Tracks = []ui.Song{cur, {ID: "b", Artist: "Artist", Available: true}}
	first := playerview.RelatedSnapshot(u, cur)
	if first.Count != 1 || first.Tracks[0].ID != "b" {
		t.Fatal(first)
	}
	u.Library.Tracks = []ui.Song{cur, {ID: "c", Artist: "Artist", Available: true}}
	if cached := playerview.RelatedSnapshot(u, cur); cached.Tracks[0].ID != "b" {
		t.Fatal("recomputed on unchanged render")
	}
	u.Related = ui.RelatedCache{}
	if fresh := playerview.RelatedSnapshot(u, cur); fresh.Tracks[0].ID != "c" {
		t.Fatal("failed invalidation")
	}
	if fresh := playerview.RelatedSnapshot(u, ui.Song{ID: "z", Artist: "Other"}); fresh.Count != 0 {
		t.Fatal("stale after track change")
	}
}

func TestNativeRelatedButtonsPlayAndNavigate(t *testing.T) {
	var ops op.Ops
	var router input.Router
	root := t.TempDir()
	cur := ui.Song{ID: "a", Path: filepath.Join(root, "a.wav"), Title: "First", Artist: "Artist A", Available: true}
	other := ui.Song{ID: "b", Path: filepath.Join(root, "b.wav"), Title: "Second", Artist: "Artist A", Available: true}
	for _, path := range []string{cur.Path, other.Path} {
		if err := writeTestWAV(path, 8000, 8000); err != nil {
			t.Fatal(err)
		}
	}
	store := openTestStore(t)
	if err := store.UpsertTracks(context.Background(), []ui.Song{cur, other}); err != nil {
		t.Fatal(err)
	}
	player := newHeadlessPlayer()
	defer player.Close()
	if _, _, err := player.SetOutput("shared", ""); err != nil {
		t.Fatal(err)
	}
	svc := backend.NewLibraryService(store, player)
	svc.SetQueue([]string{cur.ID, other.ID}, 0)
	u := &ui.State{Material: material.NewTheme(), Bridge: &session.Bridge{Jobs: make(chan session.Command, 8)}, Page: "Inicio"}
	u.Library.Tracks = []ui.Song{cur, other, {ID: "c", Artist: "Artist B", Available: true}}
	u.Search.SetText("old filter")
	bounds := image.Rect(0, 0, 334, 700)
	fitted := playerview.RelatedGeometry(bounds, image.Rect(0, 0, 334, 470), 1)
	frame := func() {
		ops.Reset()
		clear(u.UsedButtons)
		playerview.DrawRelated(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(bounds.Size())}, fitted, cur, playerview.RelatedSnapshot(u, cur))
		router.Frame(&ops)
	}
	click := func(r image.Rectangle) {
		pos := f32.Pt(float32(r.Min.X+r.Dx()/2), float32(r.Min.Y+r.Dy()/2))
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
		frame()
	}
	frame()
	click(fitted.Rows[0])
	if len(u.Jobs) != 1 || !u.QueueDirty || u.Page != "Inicio" {
		t.Fatal("song row did not request playback in place")
	}
	if err := (<-u.Jobs)(svc); err != nil {
		t.Fatal(err)
	}
	if got := player.State().Path; got != other.Path {
		t.Fatal("wrong track played", got)
	}
	if ids, at := svc.QueueSnapshot(); len(ids) != 2 || ids[0] != cur.ID || ids[1] != other.ID || at != 1 {
		t.Fatal("queue order did not survive", ids, at)
	}
	click(fitted.Link)
	if u.Page != "Grupo" || u.GroupAlbum || u.Query != "" || len(u.Rows) != 2 {
		t.Fatalf("wrong artist navigation: %s, %v", u.Page, u.Rows)
	}
}

func BenchmarkNativeRelatedSnapshotCached(b *testing.B) {
	u := &ui.State{}
	cur := ui.Song{ID: "current", Artist: "Artist", Available: true}
	u.Library.Tracks = make([]ui.Song, 10000)
	u.Library.Tracks[9999] = ui.Song{ID: "last", Artist: "Artist", Available: true}
	playerview.RelatedSnapshot(u, cur)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if playerview.RelatedSnapshot(u, cur).Count != 1 {
			b.Fatal("invalid cache")
		}
	}
}

func TestNativeRelatedFillsNormalSidebarWithoutStretchedRows(t *testing.T) {
	bounds := image.Rect(0, 0, 334, 723)
	details := image.Rect(0, 0, 334, 478)
	l := playerview.RelatedGeometry(bounds, details, 7)
	if l.Count != 4 || l.Card.Max.Y != bounds.Max.Y {
		t.Fatalf("unfilled normal panel: %+v", l)
	}
	for _, row := range l.Rows[:l.Count] {
		if row.Dy() < 44 || row.Dy() > 60 {
			t.Fatalf("unbalanced row %v", row)
		}
	}
	small := playerview.RelatedGeometry(bounds, details, 3)
	if small.Count != 3 || bounds.Max.Y-small.Card.Max.Y > 9 {
		t.Fatalf("three available songs should use almost all space: %+v", small)
	}
	tall := playerview.RelatedGeometry(image.Rect(0, 0, 334, 1200), details, 1)
	if tall.Count != 1 || tall.Rows[0].Dy() > 60 {
		t.Fatalf("do not stretch a lone song: %+v", tall)
	}
}
