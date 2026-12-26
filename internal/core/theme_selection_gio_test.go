//go:build !wails

package core

import (
	"context"
	"path/filepath"
	"testing"
)

func TestDesignPalettePreferenceStoredOnApply(t *testing.T) {
	ctx := context.Background()
	s, err := OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := NewLibraryService(s, NewAudioPlayer())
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
	s, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewLibraryService(s, NewAudioPlayer())
	// Existing settings predate the per-design preference.
	if err = s.SetPreference(ctx, "activeTheme", "cobalto"); err != nil {
		t.Fatal(err)
	}
	if err = svc.NativeApplyDesign(NativeBrutalistaDesign); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != NativeBrutalistaDefaultID {
		t.Fatal(got)
	}
	if err = svc.ApplyTheme("brutalista-grafito"); err != nil {
		t.Fatal(err)
	}
	if err = svc.NativeApplyDesign(""); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != "cobalto" {
		t.Fatal(got)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc = NewLibraryService(s, NewAudioPlayer())
	if err = svc.NativeApplyDesign(NativeBrutalistaDesign); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != "brutalista-grafito" {
		t.Fatal(got)
	}
	custom := nativeDesignThemes()[0]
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
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != NativeBrutalistaDefaultID {
		t.Fatalf("deletion switched design: %s", got)
	}
	if err = svc.NativeApplyDesign("unavailable"); err == nil {
		t.Fatal("unknown design applied")
	}
}
