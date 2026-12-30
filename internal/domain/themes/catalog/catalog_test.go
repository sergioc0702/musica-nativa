package catalog

import (
	"testing"

	"musica-nativa/internal/domain/themes/standard"
)

func TestCatalogKeepsUniqueStableFamiliesAndPalettes(t *testing.T) {
	palettes := append(standard.Palettes(), NativePalettes()...)
	expected := map[string]int{"": 4, "brutalista": 6, "terminal": 6, "mixtape": 6, "vaporwave": 6}
	seen := map[string]bool{}
	for _, p := range palettes {
		if p.ID == "" || seen[p.ID] || !p.BuiltIn {
			t.Fatalf("invalid palette %+v", p)
		}
		seen[p.ID] = true
		expected[p.Design]--
	}
	for key, left := range expected {
		if left != 0 {
			t.Fatalf("family %q missing/extra %d", key, left)
		}
	}
	for _, id := range []string{"aurora-desktop", "brutalista-aurora", "terminal-fosforo", "mixtape-ahumado", "vaporwave-atardecer-rosa"} {
		if !seen[id] {
			t.Fatal("missing default", id)
		}
	}
	a := NativePalettes()
	a[0].ID = "changed"
	if NativePalettes()[0].ID == "changed" {
		t.Fatal("catalog exposed mutable shared palette")
	}
}
