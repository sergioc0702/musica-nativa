package collection

import (
	"testing"
	"time"

	"musica-nativa/internal/domain/library"
)

func TestNativeHomeOverviewUsesHistoryAndAlbumIdentity(t *testing.T) {
	now := time.Date(2026, 12, 25, 11, 0, 0, 0, time.UTC)
	songs := []library.Track{
		{ID: "a", Album: "Same", Artist: "A", Available: true, Favorite: true, DurationSeconds: 60, ModifiedUnix: 10},
		{ID: "b", Album: "Same", Artist: "B", Available: true, DurationSeconds: 90, ModifiedUnix: 20},
		{ID: "c", Album: "Older", Artist: "B", Available: true, DurationSeconds: 30, ModifiedUnix: 5},
		{ID: "d", Album: "Offline", Artist: "C", Available: false, ModifiedUnix: 100},
	}
	hist := library.ListeningHistory{Recent: []string{"b", "b", "a"}, Top: []library.TrackPlays{{TrackID: "b", Plays: 4}}, LastPlayed: map[string]int64{"a": now.Unix(), "b": now.Unix()}}
	m := BuildOverview(songs, hist, now, 1)
	if m.SongCount != 4 || m.AlbumCount != 4 || m.ArtistCount != 3 || m.Seconds != 180 {
		t.Fatalf("incorrect stats: %+v", m)
	}
	if len(m.Recent) != 2 || m.Recent[0].Tracks[0].ID != "b" || m.Recent[1].Tracks[0].ID != "a" {
		t.Fatalf("recent albums wrong: %+v", m.Recent)
	}
	if len(m.Newest) != 4 || m.Newest[0].Tracks[0].ID != "d" {
		t.Fatalf("newest not sorted: %+v", m.Newest)
	}
	if len(m.Favorites) != 1 || m.Favorites[0].ID != "a" || len(m.Forgotten) != 1 || m.Forgotten[0].Tracks[0].ID != "c" {
		t.Fatalf("favorites or rediscovery wrong: %+v", m)
	}
	if len(m.Top) != 1 || m.Top[0].ID != "b" || m.Artists[0].Name != "B" {
		t.Fatalf("top listening data lost: %+v", m)
	}
}
