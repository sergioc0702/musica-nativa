//go:build !wails

package gioapp

import (
	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"image"
	"musica-nativa/internal/core"
)

// Opaque equivalents of the Aurora desktop gradients (Windhawk's alpha
// values are deliberately not reproduced: no desktop blur or transparency).
var (
	nativeAuroraPanel    = [3]ink{rgb(0x2d2244), rgb(0x1b2439), rgb(0x342844)}
	nativeAuroraDock     = [3]ink{rgb(0x302246), rgb(0x172035), rgb(0x342340)}
	nativeAuroraHero     = [3]ink{rgb(0x3e335a), rgb(0x27314a), rgb(0x41304f)}
	nativeAuroraBackdrop = [3]ink{rgb(0x231a31), rgb(0x151728), rgb(0x251a30)}
)

// A copy of the unchanged palette retains its visual style; a custom palette
// with edits uses the regular components rather than ignoring the new colors.
func nativeUsesAurora(t Theme) bool {
	if nativeUsesBrutalista(t) || nativeUsesTerminal(t) || nativeUsesMixtape(t) || nativeUsesVaporwave(t) {
		return false
	}
	a := core.NativeAuroraTheme()
	return t.Background == a.Background && t.Surface == a.Surface && t.Accent == a.Accent && t.Text == a.Text && t.Muted == a.Muted
}

func nativeAuroraSplit(r image.Rectangle, horizontal bool) (image.Rectangle, image.Rectangle) {
	if horizontal {
		if r.Dx() < 2 {
			return r, image.Rectangle{}
		}
		middle := r.Min.X + max(1, min(r.Dx()-1, r.Dx()*48/100))
		return image.Rect(r.Min.X, r.Min.Y, middle, r.Max.Y), image.Rect(middle, r.Min.Y, r.Max.X, r.Max.Y)
	}
	if r.Dy() < 2 {
		return r, image.Rectangle{}
	}
	middle := r.Min.Y + max(1, min(r.Dy()-1, r.Dy()*48/100))
	return image.Rect(r.Min.X, r.Min.Y, r.Max.X, middle), image.Rect(r.Min.X, middle, r.Max.X, r.Max.Y)
}

// Two inexpensive linear-gradient ops share the desktop's 48% midpoint,
// clipped into a single rounded surface. No textures, animations or filters.
func nativeDrawAuroraGradient(g ctx, r image.Rectangle, radius int, horizontal bool, colors [3]ink) {
	if r.Empty() {
		return
	}
	physical := image.Rect(px(g, r.Min.X), px(g, r.Min.Y), px(g, r.Max.X), px(g, r.Max.Y))
	if physical.Empty() {
		return
	}
	defer clip.UniformRRect(physical, px(g, nativeCornerRadius(r.Dx(), r.Dy(), radius))).Push(g.Ops).Pop()
	a, b := nativeAuroraSplit(physical, horizontal)
	for i, q := range [2]image.Rectangle{a, b} {
		if q.Empty() {
			continue
		}
		func() {
			defer clip.Rect(q).Push(g.Ops).Pop()
			start, end := f32.Pt(float32(q.Min.X), float32(q.Min.Y)), f32.Pt(float32(q.Min.X), float32(q.Max.Y))
			if horizontal {
				end = f32.Pt(float32(q.Max.X), float32(q.Min.Y))
			}
			paint.LinearGradientOp{Stop1: start, Stop2: end, Color1: colors[i], Color2: colors[i+1]}.Add(g.Ops)
			paint.PaintOp{}.Add(g.Ops)
		}()
	}
}

func nativeDrawAuroraSurface(g ctx, r image.Rectangle, radius int, horizontal bool, colors [3]ink, border bool) {
	if border && r.Dx() > 2 && r.Dy() > 2 {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radius, blendTheme(colors[0], rgb(0x8f80c9), 43))
		nativeDrawAuroraGradient(g, r.Inset(1), max(0, radius-1), horizontal, colors)
	} else {
		nativeDrawAuroraGradient(g, r, radius, horizontal, colors)
	}
}

func (u *ui) drawThemeChrome(g ctx, r image.Rectangle, normal ink, horizontal bool) {
	if u.vaporwaveChrome {
		framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 8, 1, normal, lineStrong())
		if horizontal {
			vaporwaveRule(g, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+2), u.vaporwaveSkin)
		}
		return
	}
	if u.mixtapeChrome {
		framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 4, 1, normal, lineStrong())
		if horizontal {
			box(g, r.Min.X+6, r.Min.Y, r.Dx()-12, 2, 0, u.mixtapeSkin.Stripe)
		}
		return
	}
	if u.terminalChrome {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, bg)
		divider(g, r.Min.X, r.Min.Y, r.Dx())
		return
	}
	if u.hasNativeScene() {
		framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, normal, lineStrong())
		if horizontal {
			box(g, r.Min.X, r.Min.Y, r.Dx(), 2, 0, coral)
		}
		return
	}
	if !u.auroraChrome {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusXL, normal)
		return
	}
	c := nativeAuroraPanel
	if horizontal {
		c = nativeAuroraDock
	}
	nativeDrawAuroraSurface(g, r, radiusXL, horizontal, c, true)
}
func (u *ui) drawThemeHero(g ctx, r image.Rectangle, tint ink) {
	if u.auroraChrome {
		nativeDrawAuroraSurface(g, r, radiusXL, true, nativeAuroraHero, true)
		return
	}
	nativeLibraryGradient(g, r, tint, panel)
}
