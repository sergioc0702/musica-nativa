package appearance

import (
	"context"
	"path/filepath"
	"testing"

	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/catalog"
)

func TestDesignPalettePreferenceStoredOnApply(t *testing.T) {
	ctx := context.Background()
	s, err := storage.OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := New(s)
	if err = svc.ApplyTheme("brutalista-hielo"); err != nil {
		t.Fatal(err)
	}
	if err = svc.ApplyTheme("cobalto"); err != nil {
		t.Fatal(err)
	}
	brute, _ := s.Preference(ctx, "themePalette:brutalista", "")
	standard, _ := s.Preference(ctx, "themePalette:standard", "")
	if brute != "brutalista-hielo" || standard != "cobalto" {
		t.Fatalf("independent choices lost: %q / %q", brute, standard)
	}
}

func TestNativeApplyDesignRestoresPaletteAndHandlesDeletion(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "library.db")
	s, err := storage.OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(s)
	// Existing settings predate the per-design preference.
	if err = s.SetPreference(ctx, "activeTheme", "cobalto"); err != nil {
		t.Fatal(err)
	}
	if err = svc.ApplyDesign(brutalista.Design); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != brutalista.DefaultID {
		t.Fatal(got)
	}
	if err = svc.ApplyTheme("brutalista-grafito"); err != nil {
		t.Fatal(err)
	}
	if err = svc.ApplyDesign(""); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != "cobalto" {
		t.Fatal(got)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = storage.OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc = New(s)
	if err = svc.ApplyDesign(brutalista.Design); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != "brutalista-grafito" {
		t.Fatal(got)
	}
	custom := catalog.NativePalettes()[0]
	custom.ID = ""
	custom.Name = "Mía"
	custom.BuiltIn = false
	saved, err := s.SaveTheme(ctx, custom)
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.ApplyTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteTheme(ctx, saved.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != brutalista.DefaultID {
		t.Fatalf("deletion switched design: %s", got)
	}
	if err = svc.ApplyDesign("unavailable"); err == nil {
		t.Fatal("unknown design applied")
	}
}
