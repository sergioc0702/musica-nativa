//go:build !wails

package gioapp

import (
	"bytes"
	"context"
	"gioui.org/op/paint"
	"image"
	"image/color"
	"image/png"
	"musica-nativa/internal/core"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeThemeDraftAndValidation(t *testing.T) {
	base := core.NativeBuiltInThemes()[0]
	d := duplicateNativeTheme(base)
	if d.ID != "" || d.BuiltIn || d.Name == base.Name || d.Background != base.Background {
		t.Fatalf("duplicate would overwrite included theme: %+v", d)
	}
	d.Name = "  Mi prueba   "
	d.Accent = "#AABBCC"
	valid, err := validateNativeTheme(d)
	if err != nil || valid.Name != "Mi prueba" || valid.Accent != "#aabbcc" {
		t.Fatalf("validation: %+v %v", valid, err)
	}
	for _, bad := range []string{"", "gg0000", "#123", "#1234567", "#ffffzz", "#12345g"} {
		d.Background = bad
		if _, err := validateNativeTheme(d); err == nil {
			t.Fatalf("accepted color %q", bad)
		}
	}
	if _, err := validateNativeTheme(base); err == nil {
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
	data, format, im, err := readNativeThemeImage(path)
	if err != nil || format != "png" || len(data) == 0 || im.Bounds().Dx() != 24 {
		t.Fatalf("native image: %s %v", format, err)
	}
	corrupt := filepath.Join(dir, "broken.png")
	os.WriteFile(corrupt, []byte("not an image"), 0600)
	if _, _, _, err := readNativeThemeImage(corrupt); err == nil {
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
	if _, _, _, err := readNativeThemeImage(large); err == nil {
		t.Fatal("accepted oversized image")
	}
	store := openTestStore(t)
	s := core.NewLibraryService(store, nil)
	draft := newNativeThemeDraft()
	saved, err := persistNativeTheme(s, draft, path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" || saved.BuiltIn || nativeThemeImageID(saved.BackgroundImage) == "" {
		t.Fatalf("bad saved theme: %+v", saved)
	}
	if err := s.ApplyTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	active, err := store.Preference(context.Background(), "activeTheme", "")
	if err != nil || active != saved.ID {
		t.Fatalf("bad active %s %v", active, err)
	}
	duplicate := duplicateNativeTheme(saved)
	dupe, err := persistNativeTheme(s, duplicate, "")
	if err != nil || dupe.ID == saved.ID || dupe.BackgroundImage != saved.BackgroundImage {
		t.Fatalf("duplicate %+v %v", dupe, err)
	}
	saved.BackgroundImage = ""
	cleared, err := persistNativeTheme(s, saved, "")
	if err != nil || cleared.BackgroundImage != "" {
		t.Fatalf("clear %+v %v", cleared, err)
	}
	if _, err := s.DeleteTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	active, err = store.Preference(context.Background(), "activeTheme", "")
	if err != nil || active != "nocturno" {
		t.Fatalf("fallback %s %v", active, err)
	}
	if _, err := s.DeleteTheme("nocturno"); err == nil {
		t.Fatal("included theme deleted")
	}
}

func TestNativeThemeHandlerSavesDraft(t *testing.T) {
	store := openTestStore(t)
	s := core.NewLibraryService(store, nil)
	u := &ui{bridge: &bridge{jobs: make(chan command, 1), refresh: make(chan bool, 1), stop: make(chan struct{})}}
	u.themeUI.init()
	u.openNativeTheme(newNativeThemeDraft())
	u.themeUI.fields[0].SetText("Prueba del editor")
	u.themeUI.fields[2].SetText("#0077aa")
	u.saveNativeTheme()
	// The real worker executes exactly this UI handler's job.
	if err := (<-u.jobs)(s); err != nil {
		t.Fatal(err)
	}
	r := <-u.themeUI.results
	u.acceptNativeThemeResult(r)
	if r.err != nil || r.theme.ID == "" || u.page != "Temas" || u.themeUI.busy {
		t.Fatalf("save handler: %+v page=%s", r, u.page)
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
	prevBG, prevPanel, prevFG, prevMuted, prevCoral, prevLine, prevActive := bg, panel, fg, muted, coral, line, active
	t.Cleanup(func() {
		bg, panel, fg, muted, coral, line, active = prevBG, prevPanel, prevFG, prevMuted, prevCoral, prevLine, prevActive
	})
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	ta, tb := newNativeThemeDraft(), newNativeThemeDraft()
	ta.ID, ta.BackgroundImage = "a", core.NativeArtworkURL(a)
	tb.ID, tb.BackgroundImage = "b", core.NativeArtworkURL(b)
	u := ui{library: AppState{Themes: []Theme{ta, tb}, ActiveTheme: "a"}, cache: map[coverKey]paint.ImageOp{}}
	ka, kb := coverKey{a, nativeThemeBackgroundSize}, coverKey{b, nativeThemeBackgroundSize}
	u.remember(cover{key: ka})
	if len(u.cache) != 1 {
		t.Fatal("active background wasn't cached")
	}
	u.remember(cover{key: kb})
	if len(u.cache) != 1 {
		t.Fatal("stale background cached")
	}
	u.library.ActiveTheme = "b"
	u.refreshNativeThemePalette()
	if len(u.cache) != 0 {
		t.Fatal("old background wasn't released")
	}
	u.remember(cover{key: ka})
	u.remember(cover{key: kb})
	if len(u.cache) != 1 {
		t.Fatal("background bound exceeded")
	}
	if _, ok := u.cache[kb]; !ok {
		t.Fatal("new active background missing")
	}
}
