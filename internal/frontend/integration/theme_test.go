package integration

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gioui.org/op/paint"

	"musica-nativa/internal/backend"
	"musica-nativa/internal/backend/themeimage"
	"musica-nativa/internal/domain/artwork"
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/frontend/appearance"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeThemeDraftAndValidation(t *testing.T) {
	base := catalog.BuiltIn()[0]
	d := appearance.Duplicate(base)
	if d.ID != "" || d.BuiltIn || d.Name == base.Name || d.Background != base.Background {
		t.Fatalf("duplicate would overwrite included theme: %+v", d)
	}
	d.Name = "  Mi prueba   "
	d.Accent = "#AABBCC"
	valid, err := themes.ValidateDraft(d)
	if err != nil || valid.Name != "Mi prueba" || valid.Accent != "#aabbcc" {
		t.Fatalf("validation: %+v %v", valid, err)
	}
	for _, bad := range []string{"", "gg0000", "#123", "#1234567", "#ffffzz", "#12345g"} {
		d.Background = bad
		if _, err := themes.ValidateDraft(d); err == nil {
			t.Fatalf("accepted color %q", bad)
		}
	}
	if _, err := themes.ValidateDraft(base); err == nil {
		t.Fatal("included theme edit allowed")
	}
}

func syntheticThemePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 24, 14))
	for y := 0; y < 14; y++ {
		for x := 0; x < 24; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 11), B: 20, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestNativeThemeImageAndPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "abstract.png")
	syntheticThemePNG(t, path)
	data, format, im, err := themeimage.Read(path)
	if err != nil || format != "png" || len(data) == 0 || im.Bounds().Dx() != 24 {
		t.Fatalf("native image: %s %v", format, err)
	}
	corrupt := filepath.Join(dir, "broken.png")
	os.WriteFile(corrupt, []byte("not an image"), 0600)
	if _, _, _, err := themeimage.Read(corrupt); err == nil {
		t.Fatal("accepted corrupt image")
	}
	large := filepath.Join(dir, "too-large.png")
	f, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(9 * 1024 * 1024); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, _, _, err := themeimage.Read(large); err == nil {
		t.Fatal("accepted oversized image")
	}
	store := openTestStore(t)
	s := backend.NewLibraryService(store, nil)
	draft := appearance.NewDraft()
	saved, err := s.SaveThemeDraft(draft, path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" || saved.BuiltIn || ui.ThemeImageID(saved.BackgroundImage) == "" {
		t.Fatalf("bad saved theme: %+v", saved)
	}
	if err := s.ApplyTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	active, err := store.Preference(context.Background(), "activeTheme", "")
	if err != nil || active != saved.ID {
		t.Fatalf("bad active %s %v", active, err)
	}
	duplicate := appearance.Duplicate(saved)
	dupe, err := s.SaveThemeDraft(duplicate, "")
	if err != nil || dupe.ID == saved.ID || dupe.BackgroundImage != saved.BackgroundImage {
		t.Fatalf("duplicate %+v %v", dupe, err)
	}
	saved.BackgroundImage = ""
	cleared, err := s.SaveThemeDraft(saved, "")
	if err != nil || cleared.BackgroundImage != "" {
		t.Fatalf("clear %+v %v", cleared, err)
	}
	if err := s.DeleteTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	active, err = store.Preference(context.Background(), "activeTheme", "")
	if err != nil || active != "nocturno" {
		t.Fatalf("fallback %s %v", active, err)
	}
	if err := s.DeleteTheme("nocturno"); err == nil {
		t.Fatal("included theme deleted")
	}
}

func TestNativeThemeHandlerSavesDraft(t *testing.T) {
	store := openTestStore(t)
	s := backend.NewLibraryService(store, nil)
	u := &ui.State{Bridge: &session.Bridge{Jobs: make(chan session.Command, 1), Refresh: make(chan bool, 1), Stop: make(chan struct{})}}
	u.ThemeUI.Init()
	appearance.Open(u, appearance.NewDraft())
	u.ThemeUI.Fields[0].SetText("Prueba del editor")
	u.ThemeUI.Fields[2].SetText("#0077aa")
	appearance.Save(u)
	// The real worker executes exactly this UI handler's job.
	if err := (<-u.Jobs)(s); err != nil {
		t.Fatal(err)
	}
	r := <-u.ThemeUI.Results
	appearance.AcceptResult(u, r)
	if r.Err != nil || r.Theme.ID == "" || u.Page != "Temas" || u.ThemeUI.Busy {
		t.Fatalf("save handler: %+v page=%s", r, u.Page)
	}
	themes, err := store.Themes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, theme := range themes {
		if theme.Name == "Prueba del editor" && theme.Accent == "#0077aa" {
			return
		}
	}
	t.Fatal("theme was not persisted")
}

func TestNativeThemeBackdropCacheBounded(t *testing.T) {
	prevBG, prevPanel, prevFG, prevMuted, prevCoral, prevLine, prevActive := ui.Background, ui.Panel, ui.Foreground, ui.Muted, ui.Coral, ui.Line, ui.Active
	t.Cleanup(func() {
		ui.Background, ui.Panel, ui.Foreground, ui.Muted, ui.Coral, ui.Line, ui.Active = prevBG, prevPanel, prevFG, prevMuted, prevCoral, prevLine, prevActive
	})
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	ta, tb := appearance.NewDraft(), appearance.NewDraft()
	ta.ID, ta.BackgroundImage = "a", artwork.URL(a)
	tb.ID, tb.BackgroundImage = "b", artwork.URL(b)
	u := &ui.State{Library: ui.AppState{Themes: []ui.Theme{ta, tb}, ActiveTheme: "a"}, Cache: map[session.CoverKey]paint.ImageOp{}}
	ka, kb := session.CoverKey{ID: a, Size: ui.ThemeBackgroundSize}, session.CoverKey{ID: b, Size: ui.ThemeBackgroundSize}
	u.Remember(session.Cover{Key: ka})
	if len(u.Cache) != 1 {
		t.Fatal("active background wasn't cached")
	}
	u.Remember(session.Cover{Key: kb})
	if len(u.Cache) != 1 {
		t.Fatal("stale background cached")
	}
	u.Library.ActiveTheme = "b"
	u.RefreshThemePalette()
	if len(u.Cache) != 0 {
		t.Fatal("old background wasn't released")
	}
	u.Remember(session.Cover{Key: ka})
	u.Remember(session.Cover{Key: kb})
	if len(u.Cache) != 1 {
		t.Fatal("background bound exceeded")
	}
	if _, ok := u.Cache[kb]; !ok {
		t.Fatal("new active background missing")
	}
}

func TestRejectedThemeJobsPreserveState(t *testing.T) {
	u := &ui.State{Bridge: &session.Bridge{Jobs: make(chan session.Command)}}
	u.ThemeUI.Init()
	appearance.Open(u, appearance.NewDraft())
	appearance.Save(u)
	if u.ThemeUI.Busy || u.Message == "" || u.Page != "Editar tema" {
		t.Fatal("rejected save left the editor waiting")
	}
	rejected := u.Message
	u.Library.Themes = []ui.Theme{{ID: "custom"}}
	u.ThemeUI.DeleteID = "custom"
	appearance.DeleteTheme(u, "custom")
	if u.ThemeUI.DeleteID != "custom" || u.Message != rejected {
		t.Fatal("rejected delete lost its confirmation or reported success")
	}
}
