package lucideicons

import (
	"image"
	"image/draw"
	"testing"

	"golang.org/x/exp/shiny/iconvg"
)

func inkedPixels(data []byte) (int, error) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	var r iconvg.Rasterizer
	r.SetDstImage(img, img.Bounds(), draw.Src)
	if err := iconvg.Decode(&r, data, nil); err != nil {
		return 0, err
	}
	n := 0
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if img.RGBAAt(x, y).A > 100 {
				n++
			}
		}
	}
	return n, nil
}

func TestAllLucideIconsAreDrawable(t *testing.T) {
	if len(all) < 48 {
		t.Fatalf("expected complete icon catalogue, got %d", len(all))
	}
	for name, v := range all {
		n, e := inkedPixels(v)
		if e != nil || n < 50 || n > 3900 {
			t.Errorf("%s: pixels=%d, error=%v", name, n, e)
		}
	}
}

func TestFavoriteStateIsDistinct(t *testing.T) {
	outline, _ := inkedPixels(Heart)
	filled, _ := inkedPixels(HeartFilled)
	if filled <= outline*2 {
		t.Fatalf("filled heart (%d) indistinct from outline (%d)", filled, outline)
	}
}
