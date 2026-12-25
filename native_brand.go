//go:build gio

package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"sync"

	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"musica-nativa/internal/lucideicons"
)

// The original launcher asset is shared with Mi Música Android.
//
//go:embed build/branding/android-launcher.png
var nativeAndroidBrandPNG []byte

var nativeBrandCache struct {
	sync.Once
	image paint.ImageOp
}

func nativeDrawBrand(g ctx, x, y, size int) {
	nativeBrandCache.Do(func() {
		if im, err := png.Decode(bytes.NewReader(nativeAndroidBrandPNG)); err == nil {
			nativeBrandCache.image = paint.NewImageOp(im)
		}
	})
	if nativeBrandCache.image.Size().X == 0 {
		box(g, x, y, size, size, radiusLG, coral)
		icon(g, x+7, y+7, size-14, lucideicons.Music2, accentOn())
		return
	}
	r := image.Rect(px(g, x), px(g, y), px(g, x+size), px(g, y+size))
	defer clip.UniformRRect(r, px(g, nativeCornerRadius(size, size, radiusLG))).Push(g.Ops).Pop()
	drawNativeThemeImage(g, x, y, size, size, nativeBrandCache.image)
}

func nativeIconLicense() string { return lucideicons.License }
