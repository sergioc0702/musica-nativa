package ui

import (
	"testing"

	"gioui.org/font"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/catalog"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	visualid "musica-nativa/internal/frontend/themes/identity"
)

func TestNativeIdentitySwitchesWithDesignNotPalette(t *testing.T) {
	previous := ActiveDesign
	defer func() { ActiveDesign = previous }()
	u := &State{Material: material.NewTheme()}
	u.Library.Themes = catalog.BuiltIn()
	u.Library.ActiveTheme = AuroraDesktopThemeID
	u.RefreshThemePalette()
	standardFace := u.Material.Face
	standardIcon := nativeIconVariant(icons.House, 20, palette.RGB(0xffffff))
	u.Library.ActiveTheme = "brutalista-aurora"
	u.RefreshThemePalette()
	if u.Material.Face == standardFace {
		t.Fatal("Brutalista must select its own body typeface")
	}
	brutalShaper := u.Material.Shaper
	brutalIcon := nativeIconVariant(icons.House, 20, palette.RGB(0xffffff))
	if brutalIcon == nil || brutalIcon == standardIcon {
		t.Fatal("Brutalista must use a different navigation icon")
	}
	u.Library.ActiveTheme = "brutalista-hielo"
	u.RefreshThemePalette()
	if u.Material.Shaper != brutalShaper {
		t.Fatal("palette switch must not recreate the shaper")
	}
	if nativeIconVariant(icons.House, 20, palette.RGB(0xffffff)) != brutalIcon {
		t.Fatal("palette switch must retain icon identity")
	}
	u.Library.ActiveTheme = AuroraDesktopThemeID
	u.RefreshThemePalette()
	if u.Material.Face != standardFace || nativeIconVariant(icons.House, 20, palette.RGB(0xffffff)) != standardIcon {
		t.Fatal("returning to Standard must restore original identity")
	}
}

func TestNativeBrutalistaIdentityRoles(t *testing.T) {
	previous := ActiveDesign
	defer func() { ActiveDesign = previous }()
	u := &State{Material: material.NewTheme()}
	u.ApplyIdentity(brutalista.Design)
	heading := u.nativeIdentityFont(font.Font{Typeface: u.Material.Face, Weight: font.Bold}, TypePageTitle, true)
	if heading.Typeface != "Anton, Archivo, Go" || heading.Weight != font.Normal {
		t.Fatalf("unexpected headline font: %v", heading)
	}
	body := u.nativeIdentityFont(font.Font{Typeface: u.Material.Face}, TypeBody, false)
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
