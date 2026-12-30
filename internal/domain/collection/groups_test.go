package collection

import (
	"testing"

	"musica-nativa/internal/domain/library"
)

func TestNativeAlbumsKeepAlbumArtistAndDiscOrder(t *testing.T) {
	rows := []library.Track{
		{ID: "c", Album: "Disco", AlbumArtist: "Grupo", Artist: "Invitado", DiscNumber: 2, TrackNumber: 1},
		{ID: "z", Album: "Disco", AlbumArtist: "Otro", Artist: "Otro", DiscNumber: 1, TrackNumber: 1},
		{ID: "b", Album: "DISCO", AlbumArtist: "grupo", Artist: "Invitado", DiscNumber: 1, TrackNumber: 2},
		{ID: "a", Album: "Disco", AlbumArtist: "Grupo", Artist: "Grupo", DiscNumber: 1, TrackNumber: 1},
	}
	g := Groups(rows, true)
	if len(g) != 2 {
		t.Fatalf("expected 2 independent albums, got %+v", g)
	}
	for _, a := range g {
		if len(a.Tracks) == 3 {
			if a.Tracks[0].ID != "a" || a.Tracks[1].ID != "b" || a.Tracks[2].ID != "c" {
				t.Fatalf("disc order lost: %+v", a.Tracks)
			}
			return
		}
	}
	t.Fatal("album artist did not group featured artists")
}
