//go:build !wails

package gioapp

import (
	"image"
	"musica-nativa/internal/core"
	"testing"
)

func TestNativeAuroraGradientGeometry(t *testing.T) {
	for _, size := range []image.Point{image.Pt(1600, 82), image.Pt(208, 790), image.Pt(900, 560), image.Pt(2, 2)} {
		r := image.Rectangle{Min: image.Pt(7, 11), Max: image.Pt(7+size.X, 11+size.Y)}
		for _, horizontal := range []bool{true, false} {
			a, b := nativeAuroraSplit(r, horizontal)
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
	var preset Theme
	for _, th := range core.NativeBuiltInThemes() {
		if th.ID == "aurora-desktop" {
			preset = th
		} else if nativeUsesAurora(th) {
			t.Fatalf("old theme changed: %s", th.ID)
		}
	}
	if !nativeUsesAurora(preset) || !nativeUsesAurora(duplicateNativeTheme(preset)) {
		t.Fatal("desktop style missing or lost on copy")
	}
	clone := duplicateNativeTheme(preset)
	clone.Accent = "#ff7a59"
	if nativeUsesAurora(clone) {
		t.Fatal("fixed gradient ignored a changed custom palette")
	}
	_, _, text, subtle, accent := nativeThemePalette(preset)
	for _, colors := range [][3]ink{nativeAuroraPanel, nativeAuroraDock, nativeAuroraHero, nativeAuroraBackdrop} {
		for _, c := range colors {
			if contrastRatio(text, c) < 7 || contrastRatio(subtle, c) < 4.5 || contrastRatio(accent, c) < 3 {
				t.Fatalf("insufficient contrast on %v", c)
			}
		}
	}
}
