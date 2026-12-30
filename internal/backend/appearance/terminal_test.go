package appearance

import (
	"context"
	"path/filepath"
	"testing"

	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/terminal"
)

func TestTerminalThemePersistsIndependentPalette(t *testing.T) {
	ctx := context.Background()
	s, err := storage.OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := New(s)
	if err = svc.ApplyDesign(terminal.Design); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != terminal.DefaultID {
		t.Fatal(got)
	}
	if err = svc.ApplyTheme("terminal-purpura"); err != nil {
		t.Fatal(err)
	}
	if err = svc.ApplyDesign(brutalista.Design); err != nil {
		t.Fatal(err)
	}
	if err = svc.ApplyDesign(terminal.Design); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Preference(ctx, "activeTheme", ""); got != "terminal-purpura" {
		t.Fatal(got)
	}
	if err = s.DeleteTheme(ctx, "terminal-purpura"); err == nil {
		t.Fatal("built in can be deleted")
	}
}
