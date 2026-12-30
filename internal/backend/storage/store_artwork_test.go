package storage

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"musica-nativa/internal/domain/library"
)

func TestArtworkRoundTripAndDeduplication(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	art := library.Artwork{ID: "cover", MIME: "image/png", Data: []byte{1, 2, 3, 4}}
	if err := store.SaveArtwork(ctx, art); err != nil {
		t.Fatal(err)
	}
	// La misma clave conserva la primera imagen guardada.
	if err := store.SaveArtwork(ctx, library.Artwork{ID: art.ID, MIME: "image/jpeg", Data: []byte{9}}); err != nil {
		t.Fatal(err)
	}
	got, err := store.Artwork(ctx, art.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MIME != art.MIME || !bytes.Equal(got.Data, art.Data) {
		t.Fatalf("carátula leída = (%q, %v); se esperaba (%q, %v)", got.MIME, got.Data, art.MIME, art.Data)
	}
}

func TestRemoveUnusedArtworkKeepsTrackAndThemeImages(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	for _, id := range []string{"track-cover", "theme-background", "orphan"} {
		if err := store.SaveArtwork(ctx, library.Artwork{ID: id, MIME: "image/png", Data: []byte(id)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO tracks(id,path,title,artist,album,album_artist,format,cover_id) VALUES(?,?,?,?,?,?,?,?)`, "track", "/track.mp3", "Track", "", "", "", "MP3", "track-cover"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO themes(id,name,background,accent,surface,text_color,muted,background_image_id) VALUES(?,?,?,?,?,?,?,?)`, "theme", "Theme", "#000", "#fff", "#111", "#fff", "#888", "theme-background"); err != nil {
		t.Fatal(err)
	}
	if err := store.RemoveUnusedArtwork(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"track-cover", "theme-background"} {
		if _, err := store.Artwork(ctx, id); err != nil {
			t.Errorf("imagen referenciada %q no se conservó: %v", id, err)
		}
	}
	if _, err := store.Artwork(ctx, "orphan"); err == nil {
		t.Fatal("la imagen sin referencias siguió en la base")
	}
}
