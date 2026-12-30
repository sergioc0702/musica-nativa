package appearance

import (
	"testing"

	"musica-nativa/internal/backend/internal/testkit"
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/catalog"
)

func TestDeleteThemeRestoresActivePaletteOnReload(t *testing.T) {
	store := testkit.OpenStore(t)
	service := New(store)
	saved, err := service.SaveThemeDraft(themes.Theme{Name: "Temporal", Background: "#101010", Accent: "#ff0000", Surface: "#202020", Text: "#ffffff", Muted: "#999999"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ApplyTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteTheme(saved.ID); err != nil {
		t.Fatal(err)
	}
	active, err := store.Preference(t.Context(), "activeTheme", "")
	if err != nil {
		t.Fatal(err)
	}
	if active != "nocturno" {
		t.Fatalf("active theme after delete = %q; want nocturno", active)
	}
	remaining, err := store.Themes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, theme := range remaining {
		if theme.ID == saved.ID {
			t.Fatalf("deleted theme is still listed: %+v", remaining)
		}
	}
	if len(remaining) != len(catalog.BuiltIn()) {
		t.Fatalf("remaining themes = %d; want all included themes", len(remaining))
	}
	if err := service.DeleteTheme("nocturno"); err == nil {
		t.Fatal("expected deleting an included theme to fail")
	}
}
