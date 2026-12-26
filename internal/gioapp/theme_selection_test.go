//go:build !wails

package gioapp

import (
	"musica-nativa/internal/core"
	"testing"
)

func TestNativeDesignPickerSeparatesPalettes(t *testing.T) {
	themes := core.NativeBuiltInThemes()
	custom := duplicateNativeTheme(themes[len(themes)-1])
	custom.ID = "custom"
	custom.Name = "Paleta propia"
	themes = append(themes, custom)
	families := nativeDesignChoices(themes)
	if len(families) != 5 || families[0].ID != "" || families[1].ID != core.NativeBrutalistaDesign {
		t.Fatalf("families %+v", families)
	}
	if families[0].Count != 4 || families[1].Count != 6 || families[2].Count != 6 || families[2].ID != core.NativeMixtapeDesign || families[3].Count != 6 || families[3].ID != core.NativeTerminalDesign || families[4].ID != core.NativeVaporwaveDesign || families[4].Count != 7 {
		t.Fatal(families)
	}
	for _, fam := range families {
		filtered := nativePalettesForDesign(themes, fam.ID)
		if len(filtered) != fam.Count {
			t.Fatal("incorrect palette count")
		}
		for _, p := range filtered {
			if p.Design != fam.ID {
				t.Fatalf("mixed family %+v", p)
			}
		}
	}
	if nativePaletteName(themes[4]) != "Aurora industrial" {
		t.Fatal(nativePaletteName(themes[4]))
	}
	if nativePaletteName(custom) != "Paleta propia" {
		t.Fatal("renamed custom palette")
	}
}
func TestNativeNewPaletteInheritsDesign(t *testing.T) {
	th := core.NativeBuiltInThemes()[4]
	u := ui{library: AppState{Themes: []Theme{th}, ActiveTheme: th.ID}}
	p := u.newNativePaletteDraft()
	if p.Design != core.NativeBrutalistaDesign || p.ID != "" || p.BuiltIn || p.Accent != th.Accent {
		t.Fatalf("bad draft: %+v", p)
	}
}
