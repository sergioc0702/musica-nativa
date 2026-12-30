package session

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"testing"

	"gioui.org/op/paint"

	"musica-nativa/internal/domain/library"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
)

func TestNativeArtworkBatchDecodesEachOriginalOnce(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 768, 512))
	im.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	calls := map[string]int{}
	source := func(_ context.Context, id string) (library.Artwork, error) {
		calls[id]++
		if id == "missing" {
			return library.Artwork{}, fmt.Errorf("missing")
		}
		return library.Artwork{ID: id, MIME: "image/png", Data: buf.Bytes()}, nil
	}
	keys := []CoverKey{{"cover", 64}, {"cover", 96}, {"other", 256}, {"cover", 256}, {"missing", 96}, {"cover", 640}, {"missing", 256}}
	result := map[CoverKey]Cover{}
	if !decodeNativeCovers(context.Background(), source, keys, func(c Cover) bool { result[c.Key] = c; return true }) {
		t.Fatal("batch stopped")
	}
	if calls["cover"] != 1 || calls["other"] != 1 || calls["missing"] != 1 {
		t.Fatalf("original loaded more than once: %v", calls)
	}
	if len(result) != len(keys) {
		t.Fatalf("lost results: %d", len(result))
	}
	for _, k := range keys {
		sz := result[k].Image.Size()
		if k.ID == "missing" {
			if sz != (image.Point{}) {
				t.Fatalf("missing image: %v", sz)
			}
			continue
		}
		if sz.X != k.Size || sz.Y != k.Size*2/3 {
			t.Fatalf("wrong aspect ratio: %v for %v", sz, k)
		}
		if (result[k].Image.Filter == paint.FilterNearest) != (k.Size == terminalgio.PixelBucket) {
			t.Fatalf("incorrect sampling filter for %v", k)
		}
	}
}
