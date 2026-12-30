package scenes

import (
	"image"

	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

// Fine registration marks, rather than a filled card or thick frame.
func TerminalRegistration(g ui.Context, r image.Rectangle) {
	if r.Dx() < 28 || r.Dy() < 28 {
		return
	}
	n := min(12, max(5, r.Dx()/10))
	for _, x := range [2]int{r.Min.X, r.Max.X - 1} {
		for _, y := range [2]int{r.Min.Y, r.Max.Y - 1} {
			xx, yy := x, y
			if x == r.Max.X-1 {
				xx -= n - 1
			}
			if y == r.Max.Y-1 {
				yy -= n - 1
			}
			ui.Box(g, xx, y, n, 1, 0, ui.Coral)
			ui.Box(g, x, yy, 1, n, 0, ui.Coral)
		}
	}
}

func FichaDrawRuler(g ui.Context, x, y, w, h int, value float32) {
	if w < 3 || h < 5 {
		return
	}
	value = max(0, min(1, value))
	cy := y + h/2
	ui.Box(g, x, cy, w, 2, 0, ui.LineStrong())
	n := min(20, max(2, w/25))
	for i := 0; i <= n; i++ {
		xx := x + i*(w-1)/n
		ui.Box(g, xx, cy-5, 1, 5, 0, ui.LineStrong())
	}
	at := min(w-2, int(float32(w)*value))
	ui.Box(g, x, cy, max(0, at), 2, 0, ui.Coral)
	ui.Box(g, x+at, cy-7, 2, 16, 0, ui.Coral)
}

// The tiny selector swatch follows the Ficha geometry even when another
// family is active. All colors come from the candidate palette.
func DrawFichaThemeSample(u *ui.State, g ui.Context, r image.Rectangle, b, s, f, m, a ui.Ink) {
	if r.Dx() < 90 || r.Dy() < 45 {
		return
	}
	r = r.Inset(6)
	w, h := r.Dx(), r.Dy()
	paintRect := func(x, y, ww, hh int, c ui.Ink) { ui.RawBox(g, r.Min.X+x, r.Min.Y+y, ww, hh, 0, c) }
	rule := palette.BlendTheme(s, f, 18)
	paintRect(0, 0, w, 14, s)
	paintRect(4, 4, 20, 5, a)
	for i := 0; i < 6; i++ {
		x := 32 + i*(w-36)/6
		paintRect(x, 5, max(2, (w-36)/6-6), 3, m)
	}
	paintRect(30, 12, max(4, (w-36)/6), 1, a)
	mainTop := 18
	mainEnd := h - 30
	split := w * 57 / 100
	paintRect(split, mainTop, 1, max(1, mainEnd-mainTop), rule)
	u.Text(g, r.Min.X+4, r.Min.Y+mainTop, max(1, split-12), 25, "Terminal", ui.TextStyle{Size: 12, Color: f, Bold: true})
	if mainEnd-mainTop >= 34 {
		paintRect(4, mainTop+27, max(1, split*2/3), 2, a)
	}
	n := max(1, min(w-split-14, mainEnd-mainTop-4))
	ax := split + (w-split-n)/2
	ay := mainTop + 2
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			c := [4]ui.Ink{s, m, a, palette.BlendTheme(a, f, 40)}[(3*i+j)%4]
			paintRect(ax+j*n/4, ay+i*n/4, (j+1)*n/4-j*n/4, (i+1)*n/4-i*n/4, c)
		}
	}
	paintRect(0, mainEnd, w, 1, rule)
	for i := 0; i < 3; i++ {
		x := i * w / 3
		if i > 0 {
			paintRect(x, mainEnd+1, 1, 14, rule)
		}
		paintRect(x+3, mainEnd+4, max(2, w/5), 3, m)
		paintRect(x+3, mainEnd+10, max(2, w/6), 2, palette.BlendTheme(s, f, 54))
	}
	paintRect(0, h-12, w, 1, rule)
	paintRect(3, h-9, 7, 7, a)
	paintRect(15, h-7, w/5, 3, f)
	paintRect(w/2, h-6, w/2-5, 2, rule)
	paintRect(w/2, h-6, w/6, 2, a)
}
