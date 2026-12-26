//go:build !wails

package gioapp

import (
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
