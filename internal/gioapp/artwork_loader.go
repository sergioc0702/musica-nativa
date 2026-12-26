package gioapp

import (
	"bytes"
	"context"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	terminalgio "musica-nativa/internal/themes/terminal/gio"

	"gioui.org/op/paint"
	"github.com/nfnt/resize"
	"musica-nativa/internal/library"
)

type nativeArtworkSource func(context.Context, string) (library.Artwork, error)

// A bounded batch shares one decoded original across the requested resolutions.
// Only that original and the currently produced thumbnail need be live together.
func decodeNativeCovers(ctx context.Context, source nativeArtworkSource, keys []coverKey, emit func(cover) bool) bool {
	groups := make(map[string][]coverKey, len(keys))
	order := make([]string, 0, len(keys))
	for _, k := range keys {
		if _, ok := groups[k.id]; !ok {
			order = append(order, k.id)
		}
		groups[k.id] = append(groups[k.id], k)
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
			c := cover{key: k}
			if im != nil {
				thumb := im
				if max(im.Bounds().Dx(), im.Bounds().Dy()) > k.size {
					thumb = resize.Thumbnail(uint(k.size), uint(k.size), im, resize.Bilinear)
				}
				if k.size == 96 {
					c.tint = nativeCoverTint(thumb)
				}
				c.img = paint.NewImageOp(thumb)
				if k.size == terminalgio.PixelBucket {
					c.img.Filter = paint.FilterNearest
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
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxArtworkThumbnailPixels/cfg.Height {
		return nil
	}
	im, _, err := image.Decode(bytes.NewReader(a.Data))
	if err != nil {
		return nil
	}
	return im
}
