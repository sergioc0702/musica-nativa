//go:build !wails

package core

import (
	"context"
	"path/filepath"
	"testing"
)

func TestTerminalThemePersistsIndependentPalette(t *testing.T) {
	ctx := context.Background()
	s, err := OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := NewLibraryService(s, NewAudioPlayer())
	if err = svc.NativeApplyDesign(NativeTerminalDesign); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != NativeTerminalDefaultID {
		t.Fatal(got)
	}
	if err = svc.ApplyTheme("terminal-purpura"); err != nil {
		t.Fatal(err)
	}
	if err = svc.NativeApplyDesign(NativeBrutalistaDesign); err != nil {
		t.Fatal(err)
	}
	if err = svc.NativeApplyDesign(NativeTerminalDesign); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != "terminal-purpura" {
		t.Fatal(got)
	}
	if err = s.DeleteTheme(ctx, "terminal-purpura"); err == nil {
		t.Fatal("built in can be deleted")
	}
}
