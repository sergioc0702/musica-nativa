//go:build !wails

package gioapp

import (
	"context"
	"musica-nativa/internal/core"
	"musica-nativa/internal/core/storage"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeProfileImportCopiesAndProtectsOriginal(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Música Nativa", "library.db")
	dst := filepath.Join(dir, "Gio [prueba]", "library.db")
	source, err := core.OpenStore(src)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	ctx := context.Background()
	if err = source.SetPreference(ctx, "volume", "37"); err != nil {
		t.Fatal(err)
	}
	if _, err = source.CreatePlaylist(ctx, "Prueba"); err != nil {
		t.Fatal(err)
	}
	if err = storage.CopyProfile(src, dst); err != nil {
		t.Fatal(err)
	}
	target, err := core.OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	v, err := target.Preference(ctx, "volume", "")
	if err != nil || v != "37" {
		t.Fatalf("volume: %q %v", v, err)
	}
	playlists, err := target.Playlists(ctx)
	if err != nil || len(playlists) != 1 || playlists[0].Name != "Prueba" {
		t.Fatalf("playlists: %+v %v", playlists, err)
	}
	if err = target.SetPreference(ctx, "volume", "80"); err != nil {
		t.Fatal(err)
	}
	v, err = source.Preference(ctx, "volume", "")
	if err != nil || v != "37" {
		t.Fatalf("source modified: %q %v", v, err)
	}
	if err = storage.CopyProfile(src, dst); err == nil {
		t.Fatal("must not replace the target")
	}
	v, err = target.Preference(ctx, "volume", "")
	if err != nil || v != "80" {
		t.Fatalf("target overwritten: %q %v", v, err)
	}
}

func TestNativeProfileImportMissingDoesNotCreateSource(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "missing.db"), filepath.Join(dir, "new.db")
	if err := storage.CopyProfile(src, dst); err == nil {
		t.Fatal("expected missing source error")
	}
	for _, f := range []string{src, dst} {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("unexpected file: %s (%v)", f, err)
		}
	}
}
