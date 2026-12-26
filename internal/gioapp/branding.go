//go:build !wails

package gioapp

import (
	"bytes"
	"image"
	"image/png"
	visualid "musica-nativa/internal/themes/identity"
	"sync"

	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"musica-nativa/internal/branding"
	"musica-nativa/internal/lucideicons"
)

var nativeAndroidBrandPNG = branding.AndroidLauncherPNG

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

func nativeIconLicense() string { return lucideicons.License + "\n\n" + visualid.Licenses() }
