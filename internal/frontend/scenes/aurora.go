package scenes

import (
	"image"

	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

// Opaque equivalents of the Aurora desktop gradients (Windhawk's alpha
// values are deliberately not reproduced: no desktop blur or transparency).
var (
	AuroraPanel    = [3]ui.Ink{palette.RGB(0x2d2244), palette.RGB(0x1b2439), palette.RGB(0x342844)}
	AuroraDock     = [3]ui.Ink{palette.RGB(0x302246), palette.RGB(0x172035), palette.RGB(0x342340)}
	AuroraHero     = [3]ui.Ink{palette.RGB(0x3e335a), palette.RGB(0x27314a), palette.RGB(0x41304f)}
	AuroraBackdrop = [3]ui.Ink{palette.RGB(0x231a31), palette.RGB(0x151728), palette.RGB(0x251a30)}
)

func AuroraSplit(r image.Rectangle, horizontal bool) (image.Rectangle, image.Rectangle) {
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
func DrawAuroraGradient(g ui.Context, r image.Rectangle, radius int, horizontal bool, colors [3]ui.Ink) {
	if r.Empty() {
		return
	}
	physical := image.Rect(ui.Px(g, r.Min.X), ui.Px(g, r.Min.Y), ui.Px(g, r.Max.X), ui.Px(g, r.Max.Y))
	if physical.Empty() {
		return
	}
	defer clip.UniformRRect(physical, ui.Px(g, ui.CornerRadius(r.Dx(), r.Dy(), radius))).Push(g.Ops).Pop()
	a, b := AuroraSplit(physical, horizontal)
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

func nativeDrawAuroraSurface(g ui.Context, r image.Rectangle, radius int, horizontal bool, colors [3]ui.Ink, border bool) {
	if border && r.Dx() > 2 && r.Dy() > 2 {
		ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radius, palette.BlendTheme(colors[0], palette.RGB(0x8f80c9), 43))
		DrawAuroraGradient(g, r.Inset(1), max(0, radius-1), horizontal, colors)
	} else {
		DrawAuroraGradient(g, r, radius, horizontal, colors)
	}
}

func DrawThemeChrome(u *ui.State, g ui.Context, r image.Rectangle, normal ui.Ink, horizontal bool) {
	if u.VaporwaveChrome {
		ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 8, 1, normal, ui.LineStrong())
		if horizontal {
			VaporwaveRule(g, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+2), u.VaporwaveSkin)
		}
		return
	}
	if u.MixtapeChrome {
		ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 4, 1, normal, ui.LineStrong())
		if horizontal {
			ui.Box(g, r.Min.X+6, r.Min.Y, r.Dx()-12, 2, 0, u.MixtapeSkin.Stripe)
		}
		return
	}
	if u.TerminalChrome {
		ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, ui.Background)
		ui.Divider(g, r.Min.X, r.Min.Y, r.Dx())
		return
	}
	if u.HasScene() {
		ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, normal, ui.LineStrong())
		if horizontal {
			ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), 2, 0, ui.Coral)
		}
		return
	}
	if !u.AuroraChrome {
		ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusXL, normal)
		return
	}
	c := AuroraPanel
	if horizontal {
		c = AuroraDock
	}
	nativeDrawAuroraSurface(g, r, ui.RadiusXL, horizontal, c, true)
}

func DrawThemeHero(u *ui.State, g ui.Context, r image.Rectangle, tint ui.Ink) {
	if u.AuroraChrome {
		nativeDrawAuroraSurface(g, r, ui.RadiusXL, true, AuroraHero, true)
		return
	}
	nativeLibraryGradient(g, r, tint, ui.Panel)
}

// Single clipped gradient, using only the current theme and a cached cover tint.
func nativeLibraryGradient(g ui.Context, r image.Rectangle, a, b ui.Ink) {
	if r.Empty() {
		return
	}
	if ui.ActiveDesign == "terminal" {
		ui.Divider(g, r.Min.X, r.Max.Y-1, r.Dx())
		return
	}
	if ui.ActiveDesign == "brutalista" {
		ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, b, ui.LineStrong())
		ui.Box(g, r.Min.X, r.Min.Y, 4, r.Dy(), 0, ui.Coral)
		return
	}
	defer clip.UniformRRect(image.Rect(ui.Px(g, r.Min.X), ui.Px(g, r.Min.Y), ui.Px(g, r.Max.X), ui.Px(g, r.Max.Y)), ui.Px(g, ui.CornerRadius(r.Dx(), r.Dy(), ui.RadiusXL))).Push(g.Ops).Pop()
	paint.LinearGradientOp{Stop1: f32.Pt(float32(ui.Px(g, r.Min.X)), float32(ui.Px(g, r.Min.Y))), Stop2: f32.Pt(float32(ui.Px(g, r.Max.X)), float32(ui.Px(g, r.Max.Y))), Color1: a, Color2: b}.Add(g.Ops)
	paint.PaintOp{}.Add(g.Ops)
}
