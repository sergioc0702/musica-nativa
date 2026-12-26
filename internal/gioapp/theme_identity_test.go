//go:build !wails

package gioapp

import (
	"gioui.org/font"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"musica-nativa/internal/core"
	icons "musica-nativa/internal/lucideicons"
	visualid "musica-nativa/internal/themes/identity"
	"testing"
)

func TestNativeIdentitySwitchesWithDesignNotPalette(t *testing.T) {
	previous := nativeActiveDesign
	defer func() { nativeActiveDesign = previous }()
	u := &ui{th: material.NewTheme()}
	u.library.Themes = core.NativeBuiltInThemes()
	u.library.ActiveTheme = auroraDesktopThemeID
	u.refreshNativeThemePalette()
	standardFace := u.th.Face
	standardIcon := nativeIconVariant(icons.House, 20, rgb(0xffffff))
	u.library.ActiveTheme = "brutalista-aurora"
	u.refreshNativeThemePalette()
	if u.th.Face == standardFace {
		t.Fatal("Brutalista must select its own body typeface")
	}
	brutalShaper := u.th.Shaper
	brutalIcon := nativeIconVariant(icons.House, 20, rgb(0xffffff))
	if brutalIcon == nil || brutalIcon == standardIcon {
		t.Fatal("Brutalista must use a different navigation icon")
	}
	u.library.ActiveTheme = "brutalista-hielo"
	u.refreshNativeThemePalette()
	if u.th.Shaper != brutalShaper {
		t.Fatal("palette switch must not recreate the shaper")
	}
	if nativeIconVariant(icons.House, 20, rgb(0xffffff)) != brutalIcon {
		t.Fatal("palette switch must retain icon identity")
	}
	u.library.ActiveTheme = auroraDesktopThemeID
	u.refreshNativeThemePalette()
	if u.th.Face != standardFace || nativeIconVariant(icons.House, 20, rgb(0xffffff)) != standardIcon {
		t.Fatal("returning to Standard must restore original identity")
	}
}

func TestNativeBrutalistaIdentityRoles(t *testing.T) {
	previous := nativeActiveDesign
	defer func() { nativeActiveDesign = previous }()
	u := &ui{th: material.NewTheme()}
	u.applyNativeIdentity(core.NativeBrutalistaDesign)
	heading := u.nativeIdentityFont(font.Font{Typeface: u.th.Face, Weight: font.Bold}, typePageTitle, true)
	if heading.Typeface != "Anton, Archivo, Go" || heading.Weight != font.Normal {
		t.Fatalf("unexpected headline font: %v", heading)
	}
	body := u.nativeIdentityFont(font.Font{Typeface: u.th.Face}, typeBody, false)
	if body.Typeface != "Archivo, Go" || body.Weight != font.SemiBold {
		t.Fatalf("unexpected body font: %v", body)
	}
	for original, data := range visualid.ForDesign("brutalista").Glyphs() {
		if len(data) == 0 || &data[0] == original {
			t.Fatal("expected distinct glyph for every mapped role")
		}
		if _, err := widget.NewIcon(data); err != nil {
			t.Fatalf("invalid vector glyph: %v", err)
		}
	}
	if len(visualid.ForDesign("brutalista").Glyphs()) != 48 {
		t.Fatalf("expected all 48 shared glyph roles, got %d", len(visualid.ForDesign("brutalista").Glyphs()))
	}
	if got := visualid.Glyph("future", icons.House); &got[0] != &icons.House[0] {
		t.Fatal("unknown designs must fall back to standard glyphs")
	}
	if visualid.Glyph("brutalista", nil) != nil {
		t.Fatal("nil icon must remain nil")
	}
	if &visualid.Glyph("brutalista", icons.Heart)[0] == &visualid.Glyph("brutalista", icons.HeartFilled)[0] {
		t.Fatal("favorite state must remain distinguishable")
	}
}
