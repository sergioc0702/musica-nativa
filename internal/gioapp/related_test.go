//go:build !wails

package gioapp

import (
	"context"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	"musica-nativa/internal/core"
	"path/filepath"
	"testing"
)

func TestNativeRelatedArtistAndAlbumFallback(t *testing.T) {
	cur := song{ID: "current", Path: "current.wav", Artist: " Example ", Album: "Shared", AlbumArtist: "Various", Available: true}
	tracks := []song{cur,
		{ID: "a", Path: "a.wav", Artist: "example", Album: "Other", Available: true},
		{ID: "a", Path: "a.wav", Artist: "Example", Available: true},
		{ID: "missing", Artist: "Example", Available: false},
		{ID: "samepath", Path: "current.wav", Artist: "Example", Available: true},
		{ID: "b", Artist: "EXAMPLE", Available: true},
		{ID: "c", Artist: "Example", Available: true},
		{ID: "d", Artist: "Example", Available: true},
		{ID: "e", Artist: "Example", Available: true},
		{ID: "f", Artist: "Example", Available: true},
		{ID: "g", Artist: "Example", Available: true},
		{ID: "album", Artist: "Other", Album: "Shared", AlbumArtist: "Various", Available: true},
		{ID: "unrelated", Artist: "Other", Album: "Shared", AlbumArtist: "Different", Available: true},
	}
	result := nativeRelatedTracks(cur, tracks)
	if result.album || result.count != 6 || result.tracks[0].ID != "a" || result.tracks[1].ID != "b" || result.tracks[2].ID != "c" || result.tracks[5].ID != "f" {
		t.Fatalf("artist selection: %+v", result)
	}
	result = nativeRelatedTracks(cur, tracks[len(tracks)-2:])
	if !result.album || result.count != 1 || result.tracks[0].ID != "album" {
		t.Fatalf("album fallback: %+v", result)
	}
	if result := nativeRelatedTracks(song{ID: "unknown"}, tracks); result.count != 0 {
		t.Fatal("unknown metadata should not be recommended")
	}
	if result := nativeRelatedTracks(song{}, tracks); result.count != 0 {
		t.Fatal("empty track should not be recommended")
	}
}

func TestNativeRelatedGeometryFitsAvailableSpace(t *testing.T) {
	for _, c := range []struct{ h, count, want int }{{60, 3, 0}, {105, 3, 1}, {155, 3, 2}, {240, 3, 3}, {240, 1, 1}} {
		bounds := image.Rect(0, 0, 334, 480+c.h)
		card := image.Rect(0, 0, 334, 480)
		got := nativeRelatedGeometry(bounds, card, c.count)
		if got.count != c.want {
			t.Fatalf("height=%d count=%d: %+v", c.h, c.count, got)
		}
		if got.count > 0 {
			if !got.card.In(bounds) || got.card.Overlaps(card) || !got.heading.In(got.card) || !got.link.In(got.card) || got.heading.Overlaps(got.link) {
				t.Fatalf("invalid card: %+v", got)
			}
			for i := 0; i < got.count; i++ {
				if !got.rows[i].In(got.card) || got.rows[i].Overlaps(got.heading) {
					t.Fatal("invalid row", got.rows[i])
				}
			}
		}
	}
}

func TestNativeRelatedCacheInvalidation(t *testing.T) {
	cur := song{ID: "a", Artist: "Artist", Available: true}
	u := &ui{}
	u.library.Tracks = []song{cur, {ID: "b", Artist: "Artist", Available: true}}
	first := u.nativeRelatedSnapshot(cur)
	if first.count != 1 || first.tracks[0].ID != "b" {
		t.Fatal(first)
	}
	u.library.Tracks = []song{cur, {ID: "c", Artist: "Artist", Available: true}}
	if cached := u.nativeRelatedSnapshot(cur); cached.tracks[0].ID != "b" {
		t.Fatal("recomputed on unchanged render")
	}
	u.related = nativeRelatedCache{}
	if fresh := u.nativeRelatedSnapshot(cur); fresh.tracks[0].ID != "c" {
		t.Fatal("failed invalidation")
	}
	if fresh := u.nativeRelatedSnapshot(song{ID: "z", Artist: "Other"}); fresh.count != 0 {
		t.Fatal("stale after track change")
	}
}

func TestNativeRelatedButtonsPlayAndNavigate(t *testing.T) {
	var ops op.Ops
	var router input.Router
	root := t.TempDir()
	cur := song{ID: "a", Path: filepath.Join(root, "a.wav"), Title: "First", Artist: "Artist A", Available: true}
	other := song{ID: "b", Path: filepath.Join(root, "b.wav"), Title: "Second", Artist: "Artist A", Available: true}
	for _, path := range []string{cur.Path, other.Path} {
		if err := writeTestWAV(path, 8000, 8000); err != nil {
			t.Fatal(err)
		}
	}
	store := openTestStore(t)
	if err := store.UpsertTracks(context.Background(), []song{cur, other}); err != nil {
		t.Fatal(err)
	}
	player := newHeadlessPlayer()
	defer player.Close()
	if _, _, err := player.SetOutput("shared", ""); err != nil {
		t.Fatal(err)
	}
	svc := core.NewLibraryService(store, player)
	svc.SetQueue([]string{cur.ID, other.ID}, 0)
	u := &ui{th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}, page: "Inicio"}
	u.library.Tracks = []song{cur, other, {ID: "c", Artist: "Artist B", Available: true}}
	u.search.SetText("old filter")
	bounds := image.Rect(0, 0, 334, 700)
	fitted := nativeRelatedGeometry(bounds, image.Rect(0, 0, 334, 470), 1)
	frame := func() {
		ops.Reset()
		clear(u.usedButtons)
		u.drawNativeRelated(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(bounds.Size())}, fitted, cur, u.nativeRelatedSnapshot(cur))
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
	click(fitted.rows[0])
	if len(u.jobs) != 1 || !u.queueDirty || u.page != "Inicio" {
		t.Fatal("song row did not request playback in place")
	}
	if err := (<-u.jobs)(svc); err != nil {
		t.Fatal(err)
	}
	if got := player.State().Path; got != other.Path {
		t.Fatal("wrong track played", got)
	}
	if ids, at := svc.NativeQueueSnapshot(); len(ids) != 2 || ids[0] != cur.ID || ids[1] != other.ID || at != 1 {
		t.Fatal("queue order did not survive", ids, at)
	}
	click(fitted.link)
	if u.page != "Grupo" || u.groupAlbum || u.query != "" || len(u.rows) != 2 {
		t.Fatalf("wrong artist navigation: %s, %v", u.page, u.rows)
	}
}

func BenchmarkNativeRelatedSnapshotCached(b *testing.B) {
	u := &ui{}
	cur := song{ID: "current", Artist: "Artist", Available: true}
	u.library.Tracks = make([]song, 10000)
	u.library.Tracks[9999] = song{ID: "last", Artist: "Artist", Available: true}
	u.nativeRelatedSnapshot(cur)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if u.nativeRelatedSnapshot(cur).count != 1 {
			b.Fatal("invalid cache")
		}
	}
}

func TestNativeRelatedFillsNormalSidebarWithoutStretchedRows(t *testing.T) {
	bounds := image.Rect(0, 0, 334, 723)
	details := image.Rect(0, 0, 334, 478)
	l := nativeRelatedGeometry(bounds, details, 7)
	if l.count != 4 || l.card.Max.Y != bounds.Max.Y {
		t.Fatalf("unfilled normal panel: %+v", l)
	}
	for _, row := range l.rows[:l.count] {
		if row.Dy() < 44 || row.Dy() > 60 {
			t.Fatalf("unbalanced row %v", row)
		}
	}
	small := nativeRelatedGeometry(bounds, details, 3)
	if small.count != 3 || bounds.Max.Y-small.card.Max.Y > 9 {
		t.Fatalf("three available songs should use almost all space: %+v", small)
	}
	tall := nativeRelatedGeometry(image.Rect(0, 0, 334, 1200), details, 1)
	if tall.count != 1 || tall.rows[0].Dy() > 60 {
		t.Fatalf("do not stretch a lone song: %+v", tall)
	}
}
