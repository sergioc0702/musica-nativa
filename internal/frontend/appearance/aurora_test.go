package appearance

import (
	"image"
	"testing"

	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/platform"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeAuroraGradientGeometry(t *testing.T) {
	for _, size := range []image.Point{image.Pt(1600, 82), image.Pt(208, 790), image.Pt(900, 560), image.Pt(2, 2)} {
		r := image.Rectangle{Min: image.Pt(7, 11), Max: image.Pt(7+size.X, 11+size.Y)}
		for _, horizontal := range []bool{true, false} {
			a, b := scenes.AuroraSplit(r, horizontal)
			if a.Empty() || b.Empty() || !a.In(r) || !b.In(r) || a.Overlaps(b) || a.Union(b) != r {
				t.Fatalf("gradient slices %v %v %v", r, a, b)
			}
			if horizontal && a.Max.X != b.Min.X {
				t.Fatal("horizontal seam")
			}
			if !horizontal && a.Max.Y != b.Min.Y {
				t.Fatal("vertical seam")
			}
		}
	}
}

func TestNativeAuroraStyleAndContrast(t *testing.T) {
	var preset ui.Theme
	for _, th := range catalog.BuiltIn() {
		if th.ID == "aurora-desktop" {
			preset = th
		} else if ui.UsesAurora(th) {
			t.Fatalf("old theme changed: %s", th.ID)
		}
	}
	if !ui.UsesAurora(preset) || !ui.UsesAurora(Duplicate(preset)) {
		t.Fatal("desktop style missing or lost on copy")
	}
	clone := Duplicate(preset)
	clone.Accent = "#ff7a59"
	if ui.UsesAurora(clone) {
		t.Fatal("fixed gradient ignored a changed custom palette")
	}
	_, _, text, subtle, accent := palette.ThemePalette(preset)
	for _, colors := range [][3]ui.Ink{scenes.AuroraPanel, scenes.AuroraDock, scenes.AuroraHero, scenes.AuroraBackdrop} {
		for _, c := range colors {
			if platform.ContrastRatio(text, c) < 7 || platform.ContrastRatio(subtle, c) < 4.5 || platform.ContrastRatio(accent, c) < 3 {
				t.Fatalf("insufficient contrast on %v", c)
			}
		}
	}
}
