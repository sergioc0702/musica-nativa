package appearance

import (
	"testing"

	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/domain/themes/mixtape"
	"musica-nativa/internal/domain/themes/terminal"
	"musica-nativa/internal/domain/themes/vaporwave"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeDesignPickerSeparatesPalettes(t *testing.T) {
	themes := catalog.BuiltIn()
	custom := Duplicate(themes[len(themes)-1])
	custom.ID = "custom"
	custom.Name = "Paleta propia"
	themes = append(themes, custom)
	families := DesignChoices(themes)
	if len(families) != 5 || families[0].ID != "" || families[1].ID != brutalista.Design {
		t.Fatalf("families %+v", families)
	}
	if families[0].Count != 4 || families[1].Count != 6 || families[2].Count != 6 || families[2].ID != mixtape.Design || families[3].Count != 6 || families[3].ID != terminal.Design || families[4].ID != vaporwave.Design || families[4].Count != 7 {
		t.Fatal(families)
	}
	for _, fam := range families {
		filtered := PalettesForDesign(themes, fam.ID)
		if len(filtered) != fam.Count {
			t.Fatal("incorrect palette count")
		}
		for _, p := range filtered {
			if p.Design != fam.ID {
				t.Fatalf("mixed family %+v", p)
			}
		}
	}
	if ui.PaletteName(themes[4]) != "Aurora industrial" {
		t.Fatal(ui.PaletteName(themes[4]))
	}
	if ui.PaletteName(custom) != "Paleta propia" {
		t.Fatal("renamed custom palette")
	}
}

func TestNativeNewPaletteInheritsDesign(t *testing.T) {
	th := catalog.BuiltIn()[4]
	u := &ui.State{Library: ui.AppState{Themes: []ui.Theme{th}, ActiveTheme: th.ID}}
	p := NewPaletteDraft(u)
	if p.Design != brutalista.Design || p.ID != "" || p.BuiltIn || p.Accent != th.Accent {
		t.Fatalf("bad draft: %+v", p)
	}
}
