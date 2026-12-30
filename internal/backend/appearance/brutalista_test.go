package appearance

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/domain/themes/standard"
)

func TestNativeBrutalistaPaletteCatalog(t *testing.T) {
	s, err := storage.OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	themes, err := s.Themes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	seen := map[string]bool{}
	for _, theme := range themes {
		if !strings.HasPrefix(theme.ID, "brutalista-") {
			continue
		}
		count++
		if !theme.BuiltIn || seen[theme.Accent] {
			t.Fatalf("invalid palette %+v", theme)
		}
		seen[theme.Accent] = true
		if err := s.DeleteTheme(ctx, theme.ID); err == nil {
			t.Fatal("built in deletable")
		}
	}
	if count != 6 {
		t.Fatalf("want 6 Brutalista palettes, got %d", count)
	}
	active, err := s.Preference(ctx, "activeTheme", "")
	if err != nil || active != standard.DefaultID {
		t.Fatalf("existing theme preference: %s, %v", active, err)
	}
}

// New layout metadata survives a copy, an update, and database reopen.
func TestBrutalistaDesignAndMotionPersist(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "library.db")
	s, err := storage.OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	theme := catalog.NativePalettes()[0]
	if theme.Design != brutalista.Design {
		t.Fatal("catalog design lost")
	}
	theme.ID = ""
	theme.Name = "Brutalista personalizada"
	theme.BuiltIn = false
	theme.Accent = "#abcdef"
	saved, err := s.SaveTheme(ctx, theme)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(s)
	if err = svc.ApplyTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	if err = svc.SetAnimationsDisabled(true); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = storage.OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	themes, err := s.Themes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, th := range themes {
		if th.ID == saved.ID {
			found = th.Design == brutalista.Design && th.Accent == "#abcdef" && !th.BuiltIn
		}
	}
	if !found {
		t.Fatal("custom style lost after reopen")
	}
	id, _ := s.Preference(ctx, "activeTheme", "")
	motion, _ := s.Preference(ctx, "animationsDisabled", "")
	if id != saved.ID || motion != "true" {
		t.Fatalf("preferences lost: %s %s", id, motion)
	}
}

func TestBrutalistaMigratesLegacyThemesWithoutChangingSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("CREATE TABLE themes (id TEXT PRIMARY KEY,name TEXT NOT NULL,background TEXT NOT NULL,accent TEXT NOT NULL,surface TEXT NOT NULL,text_color TEXT NOT NULL,muted TEXT NOT NULL,background_image TEXT NOT NULL DEFAULT '',built_in INTEGER NOT NULL DEFAULT 0,background_image_id TEXT NOT NULL DEFAULT ''); CREATE TABLE preferences(key TEXT PRIMARY KEY,value TEXT NOT NULL); INSERT INTO themes(id,name,background,accent,surface,text_color,muted) VALUES('mine','Mi tema','#111111','#987654','#222222','#ffffff','#bbbbbb'); INSERT INTO preferences VALUES('activeTheme','mine');")
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := storage.OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	active, _ := s.Preference(context.Background(), "activeTheme", "")
	themes, err := s.Themes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, th := range themes {
		if th.ID == "mine" {
			found = th.Design == "" && th.Accent == "#987654" && !th.BuiltIn
		}
	}
	if active != "mine" || !found || len(themes) != len(catalog.BuiltIn())+1 {
		t.Fatalf("migration: active %s custom %v themes %d", active, found, len(themes))
	}
}
