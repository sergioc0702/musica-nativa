package appearance

import (
	"testing"

	"musica-nativa/internal/backend/internal/testkit"
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/catalog"
)

func TestDeleteThemeReportsRemainingThemesAndActiveTheme(t *testing.T) {
	store := testkit.OpenStore(t)
	service := New(store)
	saved, err := service.SaveTheme(themes.Theme{Name: "Temporal", Background: "#101010", Accent: "#ff0000", Surface: "#202020", Text: "#ffffff", Muted: "#999999"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ApplyTheme(saved.Theme.ID); err != nil {
		t.Fatal(err)
	}
	result, err := service.DeleteTheme(saved.Theme.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.ActiveTheme != "nocturno" {
		t.Fatalf("active theme after delete = %q; want nocturno", result.ActiveTheme)
	}
	for _, theme := range result.Themes {
		if theme.ID == saved.Theme.ID {
			t.Fatalf("deleted theme is still listed: %+v", result.Themes)
		}
	}
	if len(result.Themes) != len(catalog.BuiltIn()) {
		t.Fatalf("remaining themes = %d; want all included themes", len(result.Themes))
	}
	if _, err := service.DeleteTheme("nocturno"); err == nil {
		t.Fatal("expected deleting an included theme to fail")
	}
}
