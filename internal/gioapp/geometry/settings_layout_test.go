//go:build !wails

package geometry

import (
	"image"
	"testing"
)

func TestNativeSettingsGeometry(t *testing.T) {
	for _, w := range []int{340, 500, 778, 958, 1400} {
		q := SettingsRowGeometry(w)
		if !q.Icon.In(q.Card) || !q.Copy.In(q.Card) || !q.Action.In(q.Card) || q.Icon.Overlaps(q.Copy) || q.Copy.Overlaps(q.Action) || q.Copy.Dx() < 100 {
			t.Fatalf("row %d: %+v", w, q)
		}
	}
}

func TestNativeThemeGalleryGeometry(t *testing.T) {
	for _, w := range []int{340, 500, 619, 620, 778, 958, 1400} {
		cols, cw := ThemeGridGeometry(w)
		if cols < 1 || cols*cw+(cols-1)*SpaceMD > w || cw < 300 {
			t.Fatalf("grid %d: %d %d", w, cols, cw)
		}
		for _, custom := range []bool{true, false} {
			q := ThemeCardGeometry(cw, custom)
			all := append([]image.Rectangle{q.Preview, q.Copy}, q.Actions...)
			for i, r := range all {
				if !r.In(q.Card) || r.Empty() {
					t.Fatalf("outside %+v", q)
				}
				for _, other := range all[:i] {
					if r.Overlaps(other) {
						t.Fatalf("overlap %+v", q)
					}
				}
			}
		}
	}
}

func TestNativeSettingsBandsResponsive(t *testing.T) {
	for _, width := range []int{320, 420, 700, 879, 880, 1024, 1400} {
		bands := SettingsBands(width)
		if width < 880 && len(bands) != 6 || width >= 880 && len(bands) != 3 {
			t.Fatalf("width %d: %v", width, bands)
		}
		seen := map[int]bool{}
		for _, band := range bands {
			for i, idx := range band {
				if seen[idx] {
					t.Fatal("duplicate section", idx)
				}
				seen[idx] = true
				r := SettingsSectionGeometry(width, len(band), i)
				if !r.In(image.Rect(0, 0, width, 1)) || r.Dx() < 320 {
					t.Fatalf("bad section width %d: %v", width, r)
				}
				if i > 0 && r.Overlaps(SettingsSectionGeometry(width, len(band), i-1)) {
					t.Fatal("overlap")
				}
			}
		}
		if len(seen) != 6 {
			t.Fatal("section missing")
		}
	}
}
