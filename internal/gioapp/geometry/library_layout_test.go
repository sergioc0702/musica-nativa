//go:build !wails

package geometry

import (
	"image"
	"testing"
)

func TestNativeLibraryToolbarNoOverlap(t *testing.T) {
	for _, w := range []int{450, 500, 560, 680, 900, 1400} {
		for _, remove := range []bool{false, true} {
			g := LibraryToolbarGeometry(w, remove)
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
			c := LibraryTrackColumns(w, favorite)
			frame := image.Rect(0, 0, w, LibraryRowHeight)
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
		h := HomeHeroGeometry(w)
		if h.Feature.Overlaps(h.Stats) || h.Feature.Empty() || h.Feature.Max.X > w || h.Stats.Max.X > w {
			t.Fatalf("invalid home layout %+v", h)
		}
		if w >= 760 && h.Stats.Empty() {
			t.Fatal("wide layout missing stats")
		}
		d := LibraryDetailGeometry(w)
		if d.Art.Overlaps(d.Copy) || d.Art.Overlaps(d.Back) || d.Copy.Overlaps(d.Back) || !d.Art.In(d.Hero) || !d.Copy.In(d.Hero) || !d.Back.In(d.Hero) {
			t.Fatalf("detail overlap %+v", d)
		}
	}
}

func TestNativeGroupTileGeometry(t *testing.T) {
	for _, w := range []int{132, 160, 180, 240} {
		a := LibraryTileGeometry(w)
		if !a.Art.In(a.Card) || !a.Title.In(a.Card) || !a.Subtitle.In(a.Card) || !a.Play.In(a.Card) || a.Title.Overlaps(a.Play) || a.Subtitle.Overlaps(a.Play) || a.Art.Overlaps(a.Title) {
			t.Fatalf("tile overflow %+v", a)
		}
	}
}
