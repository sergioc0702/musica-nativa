//go:build gio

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
	"testing"
)

func TestNativeLibraryToolbarNoOverlap(t *testing.T) {
	for _, w := range []int{450, 500, 560, 680, 900, 1400} {
		for _, remove := range []bool{false, true} {
			g := nativeLibraryToolbarGeometry(w, remove)
			frame := image.Rect(0, 0, w, 42)
			controls := []image.Rectangle{g.Play, g.Shuffle, g.Sort, g.Remove}
			for i, r := range controls {
				if r.Empty() {
					continue
				}
				if !r.In(frame) || r.Dx() < 38 {
					t.Fatalf("toolbar width %d: %+v", w, g)
				}
				for _, other := range controls[:i] {
					if r.Overlaps(other) {
						t.Fatalf("toolbar overlap: %+v", g)
					}
				}
			}
		}
	}
}
func TestNativeTrackColumnsStayWithinRow(t *testing.T) {
	for _, w := range []int{430, 500, 560, 679, 680, 900, 1400} {
		for _, favorite := range []bool{true, false} {
			c := nativeLibraryTrackColumns(w, favorite)
			frame := image.Rect(0, 0, w, nativeLibraryRowHeight)
			rs := []image.Rectangle{c.Number, c.Cover, c.Title, c.Artist, c.Album, c.Duration, c.Favorite}
			for i, r := range rs {
				if r.Empty() {
					continue
				}
				if !r.In(frame) {
					t.Fatalf("column outside width %d: %+v", w, c)
				}
				for _, other := range rs[:i] {
					if r.Overlaps(other) {
						t.Fatalf("column overlap: %+v", c)
					}
				}
			}
			if c.Title.Dx() < 100 || c.Duration.Dx() < 36 || favorite && c.Favorite.Dx() < 32 {
				t.Fatalf("unusable columns %+v", c)
			}
			if w < 680 && !c.Artist.Empty() {
				t.Fatal("compact artist belongs to title region")
			}
		}
	}
}
func TestNativeLibraryHeroAndDetailGeometry(t *testing.T) {
	for _, w := range []int{450, 560, 759, 760, 900, 1400} {
		h := nativeHomeHeroGeometry(w)
		if h.Feature.Overlaps(h.Stats) || h.Feature.Empty() || h.Feature.Max.X > w || h.Stats.Max.X > w {
			t.Fatalf("invalid home layout %+v", h)
		}
		if w >= 760 && h.Stats.Empty() {
			t.Fatal("wide layout missing stats")
		}
		d := nativeLibraryDetailGeometry(w)
		if d.Art.Overlaps(d.Copy) || d.Art.Overlaps(d.Back) || d.Copy.Overlaps(d.Back) || !d.Art.In(d.Hero) || !d.Copy.In(d.Hero) || !d.Back.In(d.Hero) {
			t.Fatalf("detail overlap %+v", d)
		}
	}
}
func TestNativeGroupTileGeometry(t *testing.T) {
	for _, w := range []int{132, 160, 180, 240} {
		a := nativeLibraryTileGeometry(w)
		if !a.Art.In(a.Card) || !a.Title.In(a.Card) || !a.Subtitle.In(a.Card) || !a.Play.In(a.Card) || a.Title.Overlaps(a.Play) || a.Subtitle.Overlaps(a.Play) || a.Art.Overlaps(a.Title) {
			t.Fatalf("tile overflow %+v", a)
		}
	}
}

func TestNativeLibraryTrackSummary(t *testing.T) {
	s := nativeLibraryTrackSummary([]song{{ID: "a", DurationSeconds: 61, Available: true, Favorite: true}, {ID: "b", DurationSeconds: 120, Available: false}, {ID: "c", DurationSeconds: -5, Available: true}})
	if s.Count != 3 || s.Available != 2 || s.Seconds != 181 || s.Favorites != 1 {
		t.Fatalf("unexpected summary %+v", s)
	}
	if got := nativeLibraryDuration(s.Seconds); got != "3 min" {
		t.Fatalf("duration %q", got)
	}
}

func TestNativeGroupPlayDoesNotOpenDetail(t *testing.T) {
	for _, home := range []bool{false, true} {
		var router input.Router
		var ops op.Ops
		track := song{ID: "a", Title: "Prueba", Album: "A", Available: true}
		u := &ui{th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}, page: "Álbumes"}
		u.library.Tracks = []song{track}
		group := nativeGroups(u.library.Tracks, true)[0]
		geometry := nativeLibraryTileGeometry(200)
		if home {
			geometry = nativeHomeShelfTileGeometry(200)
		}
		frame := func() {
			ops.Reset()
			u.drawNativeGroupTileLayout(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(240, 320))}, 0, 0, 200, group, true, "test-group", geometry, home)
			router.Frame(&ops)
		}
		frame()
		play := geometry.Play
		pos := f32.Pt(float32(play.Min.X+15), float32(play.Min.Y+15))
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		if u.page != "Álbumes" || len(u.jobs) != 1 || !u.queueDirty {
			t.Fatalf("play collided with detail: page=%s jobs=%d", u.page, len(u.jobs))
		}
	}
}

func TestNativeTrackFavoriteDoesNotPlayRow(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}, page: "Canciones", libraryLoaded: true, rows: []song{{ID: "a", Title: "Primera", Available: true}, {ID: "b", Title: "Segunda", Available: true}}}
	c := nativeLibraryTrackColumns(550, true)
	frame := func() {
		ops.Reset()
		u.drawNativeTrackRow(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(550, 54))}, c, 550, 1, PlaybackState{})
		router.Frame(&ops)
	}
	frame()
	r := c.Favorite
	pos := f32.Pt(float32(r.Min.X+10), float32(r.Min.Y+10))
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	if u.selected != 0 || u.queueDirty || len(u.jobs) != 1 {
		t.Fatalf("favorite collided with play: selected=%d jobs=%d dirty=%v", u.selected, len(u.jobs), u.queueDirty)
	}
}

func TestNativeCollectionOriginalOrderAndExplicitSort(t *testing.T) {
	rows := []song{{ID: "z", Title: "Zeta"}, {ID: "a", Title: "Alfa"}, {ID: "m", Title: "Música"}}
	for _, page := range []string{"Grupo", "Lista"} {
		original := nativeLibraryRows(rows, "", page, false, 0, false)
		if original[0].ID != "z" || original[1].ID != "a" {
			t.Fatal("original collection order changed")
		}
		explicit := nativeLibraryRows(rows, "", page, true, 0, false)
		if explicit[0].ID != "a" || explicit[2].ID != "z" {
			t.Fatal("explicit title sorting ignored")
		}
		filtered := nativeLibraryRows(rows, "a", page, false, 0, false)
		if len(filtered) != 3 || filtered[0].ID != "z" {
			t.Fatal("search changed original sequence")
		}
	}
	if got := nativeLibraryRows(rows, "", "Cola", true, 0, false); got[0].ID != "z" {
		t.Fatal("queue must preserve play order")
	}
}

func TestNativePlaylistDeleteNeedsSecondClick(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}, page: "Playlists"}
	pl := Playlist{ID: "test", Name: "Prueba", TrackCount: 1}
	frame := func() {
		ops.Reset()
		u.drawNativePlaylistTile(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(240, 250))}, 0, 0, 220, 134, pl)
		router.Frame(&ops)
	}
	frame()
	pos := f32.Pt(165, 205)
	click := func() {
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
	}
	click()
	if len(u.jobs) != 0 || !u.confirmPlaylistDelete || u.playlistID != pl.ID {
		t.Fatal("playlist deleted without confirmation")
	}
	click()
	if len(u.jobs) != 1 || u.confirmPlaylistDelete {
		t.Fatal("confirmation did not submit exactly one deletion")
	}
}

func TestNativeEmptyFavoritesSearchIsNotAnEmptyCollection(t *testing.T) {
	h, _ := nativeLibraryEmptyCopy("Favoritos", "sin coincidencia", 300)
	if h != "No encontramos canciones" {
		t.Fatalf("search empty state: %q", h)
	}
	h, _ = nativeLibraryEmptyCopy("Favoritos", "", 300)
	if h != "Aquí viven tus favoritas" {
		t.Fatalf("favorites empty state: %q", h)
	}
}
func TestNativeFavoriteIndicatorOnlyPaintsWhenRelevant(t *testing.T) {
	if nativeFavoriteIndicatorVisible(false, false, false, false, false, false) {
		t.Fatal("idle nonfavorite should not paint")
	}
	for i := 0; i < 6; i++ {
		a := [6]bool{}
		a[i] = true
		if !nativeFavoriteIndicatorVisible(a[0], a[1], a[2], a[3], a[4], a[5]) {
			t.Fatalf("visible condition %d ignored", i)
		}
	}
}

func TestNativeHomeShelfHoverEmphasis(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{th: material.NewTheme(), bridge: &bridge{jobs: make(chan command, 8)}, page: "Inicio"}
	group := nativeGroups([]song{{ID: "a", Title: "Prueba", Album: "Álbum", Available: true}}, true)[0]
	layoutTile := nativeHomeShelfTileGeometry(200)
	frame := func() bool {
		ops.Reset()
		g := layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(240, 320))}
		u.drawNativeGroupTileLayout(g, 0, 0, 200, group, true, "hover-test", layoutTile, true)
		router.Frame(&ops)
		return u.nativeShelfPlayEmphasized(g, "hover-test")
	}
	if frame() {
		t.Fatal("resting card emphasized")
	}
	move := func(x, y float32) bool {
		router.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(x, y)})
		return frame()
	}
	if !move(80, 80) {
		t.Fatal("hover over cover not highlighted")
	}
	if !move(170, 170) {
		t.Fatal("hover over play lost its highlight")
	}
	if move(230, 300) {
		t.Fatal("hover remained after leaving card")
	}
	if len(u.jobs) != 0 {
		t.Fatal("hover started playback")
	}
}

func TestNativeTrackHeaderAlignsWithRows(t *testing.T) {
	for _, w := range []int{430, 550, 679, 680, 900, 1400} {
		for _, favorite := range []bool{true, false} {
			c := nativeLibraryTrackColumns(w, favorite)
			header := nativeTrackHeaderCells(c)
			want := []image.Rectangle{c.Title, c.Artist, c.Album, c.Duration}
			for i, r := range header {
				if want[i].Empty() {
					if !r.Empty() {
						t.Fatal("phantom header")
					}
					continue
				}
				if r.Min.X != want[i].Min.X || r.Max.X != want[i].Max.X || r.Dy() != 36 {
					t.Fatalf("header mismatch %d: %v vs %v", w, r, want[i])
				}
			}
		}
	}
	if h := nativeTrackTableHeight(700, 1); h != 40+nativeLibraryRowHeight+4 {
		t.Fatalf("single track surface %d", h)
	}
	if h := nativeTrackTableHeight(300, 177); h != 300 {
		t.Fatalf("scrolling table overflow %d", h)
	}
}

func TestNativeTrackHeaderClickSort(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{th: material.NewTheme(), page: "Canciones", all: []song{
		{ID: "a", Title: "A", Artist: "Z", Available: true},
		{ID: "b", Title: "B", Artist: "A", Available: true},
	}}
	u.filter()
	u.list.Axis = layout.Vertical
	const w = 900
	frame := func() {
		ops.Reset()
		u.table(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(w, 320))}, 0, 0, w, 320, PlaybackState{})
		router.Frame(&ops)
	}
	frame()
	c := nativeLibraryTrackColumns(w-14, true)
	pos := f32.Pt(float32(c.Artist.Min.X+20), 18)
	click := func() {
		router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
		frame()
		router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
		frame()
	}
	click()
	if u.col != 1 || u.desc || u.rows[0].ID != "b" {
		t.Fatalf("artist ordering not applied: %d %t", u.col, u.desc)
	}
	click()
	if u.col != 1 || !u.desc || u.rows[0].ID != "a" {
		t.Fatal("second click did not reverse order")
	}
}
