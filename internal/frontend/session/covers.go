package session

import (
	"bytes"
	"context"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"

	"gioui.org/op/paint"
	"github.com/nfnt/resize"
	_ "golang.org/x/image/webp"

	"musica-nativa/internal/domain/artwork"
	"musica-nativa/internal/domain/library"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
)

type CoverKey struct {
	ID   string
	Size int
}

type Cover struct {
	Key   CoverKey
	Image paint.ImageOp
	Tint  color.NRGBA
}

type nativeArtworkSource func(context.Context, string) (library.Artwork, error)

// A bounded batch shares one decoded original across the requested resolutions.
// Only that original and the currently produced thumbnail need be live together.
func decodeNativeCovers(ctx context.Context, source nativeArtworkSource, keys []CoverKey, emit func(Cover) bool) bool {
	groups := make(map[string][]CoverKey, len(keys))
	order := make([]string, 0, len(keys))
	for _, k := range keys {
		if _, ok := groups[k.ID]; !ok {
			order = append(order, k.ID)
		}
		groups[k.ID] = append(groups[k.ID], k)
	}
	for _, id := range order {
		if ctx.Err() != nil {
			return false
		}
		im := decodeNativeArtwork(ctx, source, id)
		for _, k := range groups[id] {
			if ctx.Err() != nil {
				return false
			}
			c := Cover{Key: k}
			if im != nil {
				thumb := im
				if max(im.Bounds().Dx(), im.Bounds().Dy()) > k.Size {
					thumb = resize.Thumbnail(uint(k.Size), uint(k.Size), im, resize.Bilinear)
				}
				if k.Size == 96 {
					c.Tint = CoverTint(thumb)
				}
				c.Image = paint.NewImageOp(thumb)
				if k.Size == terminalgio.PixelBucket {
					c.Image.Filter = paint.FilterNearest
				}
			}
			if !emit(c) {
				return false
			}
		}
	}
	return true
}

func decodeNativeArtwork(ctx context.Context, source nativeArtworkSource, id string) image.Image {
	a, err := source(ctx, id)
	if err != nil {
		return nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(a.Data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > artwork.MaxThumbnailPixels/cfg.Height {
		return nil
	}
	im, _, err := image.Decode(bytes.NewReader(a.Data))
	if err != nil {
		return nil
	}
	return im
}

// One worker keeps only one decoded original alive. The resizer already
// distributes its work across cores.
func (b *Bridge) loadCovers(ctx context.Context, source nativeArtworkSource) {
	for {
		select {
		case <-ctx.Done():
			return
		case first := <-b.Images:
			if !decodeNativeCovers(ctx, source, b.coverBatch(first), func(c Cover) bool {
				select {
				case b.Results <- c:
					b.Invalidate()
					return true
				case <-ctx.Done():
					return false
				}
			}) {
				return
			}
		}
	}
}

func (b *Bridge) coverBatch(first CoverKey) []CoverKey {
	keys := make([]CoverKey, 1, 32)
	keys[0] = first
	for len(keys) < cap(keys) {
		select {
		case key := <-b.Images:
			keys = append(keys, key)
		default:
			return keys
		}
	}
	return keys
}

// Extract only a representative color from an already decoded cover. This
// bounded grid does not retain pixels or introduce another image allocation.
func CoverTint(im image.Image) color.NRGBA {
	if im == nil {
		return color.NRGBA{}
	}
	b := im.Bounds()
	if b.Empty() {
		return color.NRGBA{}
	}
	var r, g, bb, n uint64
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			rr, gg, bl, a := im.At(b.Min.X+(2*x+1)*b.Dx()/16, b.Min.Y+(2*y+1)*b.Dy()/16).RGBA()
			if a < 32768 {
				continue
			}
			r += uint64(rr >> 8)
			g += uint64(gg >> 8)
			bb += uint64(bl >> 8)
			n++
		}
	}
	if n == 0 {
		return color.NRGBA{}
	}
	return color.NRGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(bb / n), A: 255}
}
