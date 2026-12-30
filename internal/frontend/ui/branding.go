package ui

import (
	"bytes"
	"image"
	"image/png"
	"sync"

	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"musica-nativa/internal/branding"
	"musica-nativa/internal/frontend/lucideicons"
	visualid "musica-nativa/internal/frontend/themes/identity"
)

var nativeAndroidBrandPNG = branding.AndroidLauncherPNG

var nativeBrandCache struct {
	sync.Once
	image paint.ImageOp
}

func DrawBrand(g Context, x, y, size int) {
	nativeBrandCache.Do(func() {
		if im, err := png.Decode(bytes.NewReader(nativeAndroidBrandPNG)); err == nil {
			nativeBrandCache.image = paint.NewImageOp(im)
		}
	})
	if nativeBrandCache.image.Size().X == 0 {
		Box(g, x, y, size, size, RadiusLG, Coral)
		Icon(g, x+7, y+7, size-14, lucideicons.Music2, AccentOn())
		return
	}
	r := image.Rect(Px(g, x), Px(g, y), Px(g, x+size), Px(g, y+size))
	defer clip.UniformRRect(r, Px(g, CornerRadius(size, size, RadiusLG))).Push(g.Ops).Pop()
	DrawThemeImage(g, x, y, size, size, nativeBrandCache.image)
}

func IconLicense() string { return lucideicons.License + "\n\n" + visualid.Licenses() }
