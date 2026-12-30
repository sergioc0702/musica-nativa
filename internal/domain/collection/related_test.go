package collection

import (
	"testing"

	"musica-nativa/internal/domain/library"
)

func TestNativeRelatedArtistAndAlbumFallback(t *testing.T) {
	cur := library.Track{ID: "current", Path: "current.wav", Artist: " Example ", Album: "Shared", AlbumArtist: "Various", Available: true}
	tracks := []library.Track{cur,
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
	result := Related(cur, tracks)
	if result.Album || result.Count != 6 || result.Tracks[0].ID != "a" || result.Tracks[1].ID != "b" || result.Tracks[2].ID != "c" || result.Tracks[5].ID != "f" {
		t.Fatalf("artist selection: %+v", result)
	}
	result = Related(cur, tracks[len(tracks)-2:])
	if !result.Album || result.Count != 1 || result.Tracks[0].ID != "album" {
		t.Fatalf("album fallback: %+v", result)
	}
	if result := Related(library.Track{ID: "unknown"}, tracks); result.Count != 0 {
		t.Fatal("unknown metadata should not be recommended")
	}
	if result := Related(library.Track{}, tracks); result.Count != 0 {
		t.Fatal("empty track should not be recommended")
	}
}
