package platform

import (
	"testing"

	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/domain/themes/standard"
	"musica-nativa/internal/frontend/palette"
)

func TestNativeCaptionMatchesTheme(t *testing.T) {
	a := standard.Default()
	_, surface, fg, _, _ := palette.ThemePalette(a)
	got := nativeCaptionForTheme(a)
	if got.background != nativeColorRef(surface) || got.text != nativeColorRef(fg) || !got.dark {
		t.Fatalf("Aurora caption doesn't match surface/text: %+v", got)
	}
	for _, theme := range catalog.BuiltIn() {
		_, s, _, _, _ := palette.ThemePalette(theme)
		if p := nativeCaptionForTheme(theme); p.background != nativeColorRef(s) {
			t.Errorf("caption for %s ignores surface", theme.ID)
		}
	}
	a.Surface, a.Text = "#ffffff", "#ffffff"
	light := nativeCaptionForTheme(a)
	if light.dark || light.text != nativeColorRef(palette.RGB(0x000000)) {
		t.Fatalf("unreadable light title bar: %+v", light)
	}
	if nativeColorRef(palette.RGB(0x123456)) != 0x563412 {
		t.Fatal("Windows COLORREF byte order")
	}
}

func TestNativeCaptionCacheSkipsUnchangedFrames(t *testing.T) {
	var c WindowChrome
	a := nativeCaptionForTheme(standard.Default())
	b := a
	b.background ^= 1
	n := 0
	fn := func(hwnd uintptr, p nativeCaptionStyle) { n++ }
	c.update(a, fn)
	if n != 0 {
		t.Fatal("attempted call without a window")
	}
	c.hwnd = 42
	c.update(a, fn)
	c.update(a, fn)
	c.update(b, fn)
	c.hwnd = 43
	c.update(b, fn)
	if n != 3 {
		t.Fatalf("expected 3 changes, got %d", n)
	}
}
