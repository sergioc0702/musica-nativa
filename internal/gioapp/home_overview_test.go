//go:build gio

package gioapp

import (
	"image"
	"testing"
	"time"
)

func TestNativeHomeOverviewUsesHistoryAndAlbumIdentity(t *testing.T) {
	now := time.Date(2026, 12, 25, 11, 0, 0, 0, time.UTC)
	songs := []song{
		{ID: "a", Album: "Same", Artist: "A", Available: true, Favorite: true, DurationSeconds: 60, ModifiedUnix: 10},
		{ID: "b", Album: "Same", Artist: "B", Available: true, DurationSeconds: 90, ModifiedUnix: 20},
		{ID: "c", Album: "Older", Artist: "B", Available: true, DurationSeconds: 30, ModifiedUnix: 5},
		{ID: "d", Album: "Offline", Artist: "C", Available: false, ModifiedUnix: 100},
	}
	hist := ListeningHistory{Recent: []string{"b", "b", "a"}, Top: []TrackPlays{{TrackID: "b", Plays: 4}}, LastPlayed: map[string]int64{"a": now.Unix(), "b": now.Unix()}}
	m := buildNativeHomeOverview(songs, hist, now, 1)
	if m.songCount != 4 || m.albumCount != 4 || m.artistCount != 3 || m.seconds != 180 {
		t.Fatalf("incorrect stats: %+v", m)
	}
	if len(m.recent) != 2 || m.recent[0].tracks[0].ID != "b" || m.recent[1].tracks[0].ID != "a" {
		t.Fatalf("recent albums wrong: %+v", m.recent)
	}
	if len(m.newest) != 4 || m.newest[0].tracks[0].ID != "d" {
		t.Fatalf("newest not sorted: %+v", m.newest)
	}
	if len(m.favorites) != 1 || m.favorites[0].ID != "a" || len(m.forgotten) != 1 || m.forgotten[0].tracks[0].ID != "c" {
		t.Fatalf("favorites or rediscovery wrong: %+v", m)
	}
	if len(m.top) != 1 || m.top[0].ID != "b" || m.artists[0].name != "B" {
		t.Fatalf("top listening data lost: %+v", m)
	}
}
func TestNativeHomeGridFitsNarrowWidth(t *testing.T) {
	for _, w := range []int{1, 200, 320, 560, 960, 1600} {
		cols, tile := nativeHomeGrid(w, 6)
		if cols < 1 || tile < 1 || cols > 6 || cols*tile+(cols-1)*spaceMD > w {
			t.Fatalf("overflow width=%d, columns=%d tile=%d", w, cols, tile)
		}
	}
}

func TestNativeHomeMixGeometryKeepsCopyCentered(t *testing.T) {
	for _, w := range []int{180, 300, 480, 759, 760, 850, 958, 1400} {
		geo := nativeHomeMixGeometry(w)
		if geo.Height <= 36 {
			t.Fatal("missing mix section")
		}
		for i, card := range geo.Cards {
			if card.Min.X < 0 || card.Max.X > w || card.Min.Y < 36 || card.Max.Y > geo.Height {
				t.Fatalf("card outside section at width %d: %+v", w, card)
			}
			for _, prev := range geo.Cards[:i] {
				if prev.Overlaps(card) {
					t.Fatal("overlapping cards")
				}
			}
			for _, cover := range []bool{true, false} {
				c := nativeHomeMixCardGeometry(card, cover)
				if !c.Title.In(card) || !c.Subtitle.In(card) || c.Title.Overlaps(c.Subtitle) ||
					c.Title.Dx() < 100 || c.Title.Min.X != c.Subtitle.Min.X {
					t.Fatalf("invalid text layout at width %d: %+v", w, c)
				}
				center := (c.Title.Min.Y + c.Subtitle.Max.Y) / 2
				if center != (card.Min.Y+card.Max.Y)/2 {
					t.Fatalf("copy not centered in card: %+v", c)
				}
				for _, r := range []image.Rectangle{c.Icon, c.Art} {
					if !r.Empty() && (!r.In(card) || r.Overlaps(c.Title) || r.Overlaps(c.Subtitle)) {
						t.Fatalf("art or icon overlap at %d: %+v", w, c)
					}
				}
				if !cover && !c.Art.Empty() {
					t.Fatal("phantom cover space")
				}
			}
		}
		if w < 760 && geo.Cards[0].Max.Y >= geo.Cards[1].Max.Y {
			t.Fatalf("narrow geometry should stack: %+v", geo)
		}
		if w >= 760 && geo.Cards[0].Min.Y != geo.Cards[2].Min.Y {
			t.Fatalf("wide geometry should use one row: %+v", geo)
		}
	}
}

func TestNativeHomeHeroContentNoClipping(t *testing.T) {
	for _, w := range []int{330, 450, 530, 650, 760, 940, 1110, 1400} {
		outer := nativeHomeHeroGeometry(w)
		for _, duplicate := range []bool{false, true} {
			c := nativeHomeHeroContentGeometry(outer.Feature, duplicate)
			cells := []image.Rectangle{c.Eyebrow, c.Title, c.Detail, c.Action, c.Art}
			for i, r := range cells {
				if r.Empty() {
					continue
				}
				if !r.In(outer.Feature) {
					t.Fatalf("width %d outside feature: %+v", w, c)
				}
				for _, q := range cells[:i] {
					if r.Overlaps(q) {
						t.Fatalf("width %d overlap: %+v", w, c)
					}
				}
			}
			if c.Title.Dy() < 2*c.LineHeight || c.Title.Dx() < 150 || c.Action.Dx() < 100 {
				t.Fatalf("width %d title or action clipped: %+v", w, c)
			}
			if duplicate && !c.Art.Empty() {
				t.Fatal("duplicate cover retained")
			}
			if !outer.Stats.Empty() {
				for i := 0; i < 4; i++ {
					s := nativeHomeStatsRowGeometry(outer.Stats, i)
					if !s.Value.In(outer.Stats) || s.Value.Dx() < 105 || s.Label.Overlaps(s.Value) || s.Icon.Overlaps(s.Label) {
						t.Fatalf("stats clipped: %+v", s)
					}
				}
			}
		}
	}
}
func TestNativeHomeShelfFullTextWidth(t *testing.T) {
	for _, w := range []int{132, 144, 160, 200} {
		g := nativeHomeShelfTileGeometry(w)
		if !g.Play.In(g.Art) || g.Play.Overlaps(g.Title) || g.Play.Overlaps(g.Subtitle) || g.Title.Dx() < w-24 || g.Subtitle.Dx() < w-24 || g.Title.Overlaps(g.Subtitle) || !g.Subtitle.In(g.Card) {
			t.Fatalf("shelf tile %d: %+v", w, g)
		}
	}
}

func TestNativeHomeRankingGeometry(t *testing.T) {
	for _, w := range []int{280, 320, 480, 760, 950, 1400} {
		q := nativeHomeRankRowGeometry(w)
		cells := []image.Rectangle{q.Rank, q.Art, q.Title, q.Artist, q.Duration}
		for i, r := range cells {
			if r.Empty() || !r.In(q.Row) {
				t.Fatalf("outside %d: %+v", w, q)
			}
			for _, v := range cells[:i] {
				if r.Overlaps(v) {
					t.Fatalf("overlap %d: %+v", w, q)
				}
			}
		}
		if q.Title.Dx() < 100 || q.Artist.Dx() != q.Title.Dx() || q.Duration.Dx() < 48 {
			t.Fatalf("unreadable %d: %+v", w, q)
		}
	}
}

func TestNativeHomeShelfMinimalMetadata(t *testing.T) {
	group := nativeGroup{name: "Álbum", artist: "Artista de prueba", tracks: []song{{ID: "one"}}}
	if got := nativeGroupTileSubtitle(group, true, true); got != "Artista de prueba" {
		t.Fatalf("album metadata %q", got)
	}
	if got := nativeGroupTileSubtitle(group, false, true); got != "1 canción" {
		t.Fatalf("artist metadata %q", got)
	}
	if got := nativeGroupTileSubtitle(group, true, false); got != "Artista de prueba · 1 canción" {
		t.Fatalf("library metadata changed %q", got)
	}
}
