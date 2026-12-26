//go:build gio

package gioapp

import (
	"image"
	"math"
	geom "musica-nativa/internal/gioapp/geometry"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"musica-nativa/internal/core"
	icons "musica-nativa/internal/lucideicons"
)

func nativeUsesMixtape(t Theme) bool { return t.Design == core.NativeMixtapeDesign }

func nativeMixtapeMotionAllowed(visible, playing, scene, disabled bool) bool {
	return visible && playing && scene && !disabled
}
func (u *ui) mixtapeMotionActive(p PlaybackState) bool {
	visible := u.page == "Escena" || (u.page == "Inicio" && u.homeList.Position.First == 0)
	return u.mixtapeChrome && nativeMixtapeMotionAllowed(u.windowActive, p.IsPlaying && p.Path != "", visible && u.shell.top() < 0, u.library.AnimationsDisabled || u.animationSystemReduced)
}

func nativeMixtapeChromeGeometry(w, h int, collapsed bool, rightMode int) geom.ChromeLayout {
	left := min(196, w/5)
	if collapsed || w < 1130 {
		left = 64
	}
	right := 0
	if rightMode > 0 || (rightMode == 0 && w >= 1130) {
		right = min(270, w/4, w-left-500)
		if right < 212 {
			right = 0
		}
	}
	bottom := h - geom.PlayerHeightForWidth(w)
	x, end := left+18, w-right-18
	c := geom.ChromeLayout{Sidebar: image.Rect(5, 5, left-5, bottom-5), Header: image.Rect(x, 0, end, 64), Content: image.Rect(x, 64, end, bottom), Player: image.Rect(0, bottom, w, h), LeftWidth: left, RightWidth: right}
	if right > 0 {
		c.NowPlaying = image.Rect(w-right+5, 5, w-5, bottom-5)
	}
	return c
}

type nativeMixtapeHeroLayout struct{ Card, Deck, Copy, Title, Detail, Action, Counter image.Rectangle }

func nativeMixtapeHeroGeometry(w int) nativeMixtapeHeroLayout {
	w = max(300, w)
	h := 224
	if w >= 850 {
		h = 264
	}
	if w < 580 {
		h = 190
	}
	split := w * 54 / 100
	x := split + 10
	end := w - 12
	return nativeMixtapeHeroLayout{image.Rect(0, 0, w, h), image.Rect(12, 25, split-8, h-12), image.Rect(x, 11, end, h-10),
		image.Rect(x, 40, end, h-96), image.Rect(x, h-96, end, h-62), image.Rect(x, h-56, min(end-55, x+136), h-22), image.Rect(min(end-50, x+145), h-52, end, h-22)}
}
func nativeMixtapeDetailsGeometry(r image.Rectangle) geom.NowPlayingLayout {
	n := geom.NowPlayingGeometry(r)
	s := min(n.Artwork.Dx(), 216, max(72, r.Dy()-208))
	delta := n.Artwork.Dx() - s
	n.Artwork = image.Rect(n.Artwork.Min.X+delta/2, n.Artwork.Min.Y, n.Artwork.Min.X+delta/2+s, n.Artwork.Min.Y+s)
	n.Metadata = n.Metadata.Add(image.Pt(0, -delta))
	n.FileInfo = n.FileInfo.Add(image.Pt(0, -delta))
	n.Card.Max.Y = min(n.Card.Max.Y, n.FileInfo.Max.Y+12)
	return n
}
func (u *ui) mixtapeHand(g ctx, r image.Rectangle, s string, size int, c ink) {
	if r.Empty() {
		return
	}
	area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ctx) {
		l := material.Label(u.th, unit.Sp(size), s)
		l.Font.Typeface = font.Typeface("Reenie Beanie, Bricolage Grotesque, Go")
		l.Font.Weight = font.Normal
		l.Color = c
		l.MaxLines = 1
		l.Truncator = "…"
		layout.W.Layout(g, func(g ctx) dim { g.Constraints.Min.Y = 0; return l.Layout(g) })
	})
}
func (u *ui) drawMixtapeBadge(g ctx, x, y, n int) {
	c := u.mixtapeSkin
	rawBox(g, x, y+4, n, n-8, 4, c.paper)
	rawBox(g, x, y+n-9, n, 5, 0, c.stripe)
	icon(g, x+6, y+6, n-12, icons.Disc3, c.ink)
}
func nativeMixtapeCircle(g ctx, x, y, r int, c ink) {
	if r > 0 {
		rawBox(g, x-r, y-r, r*2, r*2, r, c)
	}
}

// Draw a physical cassette straight into Gio ops. No animated bitmap, image
// decode, GPU filters, permanent frame ticker, or detached worker.
func drawMixtapeCassette(g ctx, r image.Rectangle, c nativeMixtapeSkin, progress, phase float64) {
	if r.Empty() {
		return
	}
	w := min(r.Dx(), r.Dy()*420/258)
	h := w * 258 / 420
	if w < 24 || h < 16 {
		return
	}
	ox, oy := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	xx := func(v int) int { return ox + v*w/420 }
	yy := func(v int) int { return oy + v*h/258 }
	put := func(x, y, a, b, rad int, col ink) {
		rawBox(g, xx(x), yy(y), max(1, a*w/420), max(1, b*h/258), max(0, rad*w/420), col)
	}
	put(0, 0, 420, 258, 16, blendTheme(c.shell, c.deckInk, 25))
	put(2, 2, 416, 254, 15, c.shell)
	put(15, 15, 390, 228, 11, blendTheme(c.shell, c.deck, 14))
	put(29, 29, 362, 158, 5, c.paper)
	put(29, 53, 362, 6, 0, c.stripe)
	put(29, 64, 362, 3, 0, c.stripe)
	put(83, 82, 254, 77, 17, c.glass)
	put(112, 100, 196, 40, 6, rgb(0x38291e))
	for i, cx := range [2]int{126, 294} {
		x, y := xx(cx), yy(121)
		pack := progress
		if i == 0 {
			pack = 1 - progress
		}
		radius := max(4, int(float64(w)/420*(22+14*max(0, min(1, pack)))))
		nativeMixtapeCircle(g, x, y, radius, rgb(0x38291e))
		hub := max(3, 20*w/420)
		nativeMixtapeCircle(g, x, y, hub, c.paper)
		nativeMixtapeCircle(g, x, y, max(2, hub/2), c.ink)
		angle := phase
		if i == 1 {
			angle *= 1.23
		}
		for j := 0; j < 6; j++ {
			a := angle + float64(j)*math.Pi/3
			sx := x + int(math.Round(float64(hub)*.73*math.Cos(a)))
			sy := y + int(math.Round(float64(hub)*.73*math.Sin(a)))
			nativeMixtapeCircle(g, sx, sy, max(1, hub/5), c.ink)
		}
	}
	put(165, 94, 90, 54, 4, blendTheme(c.glass, c.paper, 45))
	put(173, 106, 74, 2, 0, c.ink)
	put(173, 136, 74, 2, 0, c.ink)
	for i := 0; i < 7; i++ {
		put(48, 171+i*2, 324, 1, 0, blendTheme(c.paper, c.ink, 12))
	}
	put(116, 201, 188, 42, 4, c.deck)
	put(184, 213, 52, 14, 3, c.ink)
	for _, pt := range [4]image.Point{{17, 18}, {403, 18}, {17, 237}, {403, 237}} {
		x, y := xx(pt.X), yy(pt.Y)
		n := max(1, w*5/420)
		nativeMixtapeCircle(g, x, y, n, c.deck)
		rawBox(g, x-n/2, y, max(1, n), 1, 0, c.glass)
		rawBox(g, x, y-n/2, 1, max(1, n), 0, c.glass)
	}
}
func (u *ui) mixtapeCassette(g ctx, r image.Rectangle, p PlaybackState) {
	ratio := 0.0
	if p.DurationMs > 0 {
		ratio = max(0, min(1, float64(p.PositionMs)/float64(p.DurationMs)))
	}
	// Reuse the playback snapshot's existing redraws (~4 Hz). Never
	// request another frame just for decorative motion. A small phase
	// increment makes reel movement legible even at the lower cadence.
	if u.mixtapeMotionActive(p) {
		u.mixtapePhase = float64(p.PositionMs%90000) * math.Pi / 3000
	}
	drawMixtapeCassette(g, r, u.mixtapeSkin, ratio, u.mixtapePhase)
	// The printing is separate from the moving hubs, and uses the same
	// physical bounds as the cassette. Tiny theme previews omit text.
	w := min(r.Dx(), r.Dy()*420/258)
	h := w * 258 / 420
	if w >= 215 {
		ox, oy := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
		rect := func(x, y, x2, y2 int) image.Rectangle {
			return image.Rect(ox+x*w/420, oy+y*h/258, ox+x2*w/420, oy+y2*h/258)
		}
		a := rect(43, 30, 285, 53)
		u.text(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), "MIXTAPE / TYPE I", nativeTextStyle{Size: max(9, min(15, w/28)), Color: u.mixtapeSkin.ink, Bold: true})
		a = rect(315, 30, 374, 53)
		u.text(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), "A · 60", nativeTextStyle{Size: max(9, min(15, w/28)), Color: u.mixtapeSkin.ink, Bold: true})
		a = rect(48, 157, 372, 184)
		u.mixtapeHand(g, a, "lado A · mi colección", max(14, min(28, w/17)), u.mixtapeSkin.ink)
	}
}
func (u *ui) drawMixtapeHomeHero(g ctx, w int, p PlaybackState, cur song, m *nativeHomeOverview) int {
	q := nativeMixtapeHeroGeometry(w)
	c := u.mixtapeSkin
	_, title, detail, _ := u.nativeHomeHeroCopy(p, cur, m)
	rawBox(g, 0, 0, w, q.Card.Dy(), 8, c.deck)
	rawBox(g, 8, 0, (w-16)/3, 3, 1, c.stripe)
	rawBox(g, 8+(w-16)/3, 0, (w-16)/3, 3, 0, c.meter)
	rawBox(g, 8+2*(w-16)/3, 0, (w-16)/3, 3, 0, c.paper)
	u.text(g, 12, 4, q.Deck.Dx(), 22, "STEREO / CASSETTE DECK", nativeTextStyle{Size: 12, Bold: true, Color: c.deckInk})
	u.mixtapeCassette(g, q.Deck, p)
	u.text(g, q.Copy.Min.X, 8, q.Copy.Dx(), 32, "En el tocacintas", nativeTextStyle{Size: 19, Color: c.deckInk, Bold: true})
	u.drawNativeFittedTitle(g, q.Title, title, min(43, max(23, q.Title.Dx()/10)), c.deckInk)
	u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: typeUI, Lines: 2, Color: c.deckInk})
	if u.button(g, "mixtape:scene", q.Action.Min.X, q.Action.Min.Y, q.Action.Dx(), q.Action.Dy(), icons.Disc3, "Escena", c.paper, "Ver escena") {
		u.navigate("Escena")
	}
	if q.Counter.Dx() >= 50 {
		u.playbackAlignedText(g, q.Counter.Min.X, q.Counter.Min.Y, q.Counter.Dx(), q.Counter.Dy(), clock(int(p.PositionMs/1000)), nativeTextStyle{Size: 22, Color: c.deckInk, Align: text.End, Bold: true})
	}
	return q.Card.Dy() + spaceLG
}
func (u *ui) drawMixtapeScene(g ctx, x, y, w, h int, p PlaybackState, cur song) {
	if w < 260 || h < 160 {
		return
	}
	c := u.mixtapeSkin
	title, detail := cur.Title, cur.Artist+" · "+cur.Album
	if cur.ID == "" {
		title = "Elige una cinta"
		detail = "Tu biblioteca local"
	}
	u.text(g, x, y, w, 43, "Lado A", nativeTextStyle{Size: 30, Bold: true, Color: fg})
	r := image.Rect(x, y+44, x+w, y+min(h, 510))
	rawBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 8, c.deck)
	rawBox(g, r.Min.X+9, r.Min.Y, r.Dx()-18, 3, 1, c.stripe)
	u.text(g, r.Min.X+12, r.Min.Y+7, r.Dx()-24, 22, "STEREO / REPRODUCCIÓN ANALÓGICA", nativeTextStyle{Size: 12, Color: c.deckInk, Bold: true})
	cassette := image.Rect(r.Min.X+14, r.Min.Y+31, r.Max.X-14, r.Max.Y-105)
	u.mixtapeCassette(g, cassette, p)
	t := image.Rect(r.Min.X+15, r.Max.Y-100, r.Max.X-95, r.Max.Y-40)
	u.drawNativeFittedTitle(g, t, title, min(39, max(22, t.Dx()/12)), c.deckInk)
	u.text(g, t.Min.X, r.Max.Y-40, t.Dx(), 32, detail, nativeTextStyle{Size: typeUI, Color: c.deckInk, Lines: 2})
	u.playbackAlignedText(g, r.Max.X-92, r.Max.Y-90, 78, 43, clock(int(p.PositionMs/1000)), nativeTextStyle{Size: 23, Bold: true, Color: c.deckInk, Align: text.End})
	if left := y + h - r.Max.Y; left >= 85 {
		q := image.Rect(x, r.Max.Y+12, x+w, r.Max.Y+left)
		u.drawNativeCompactQueue(g, q, p, "mixtape-scene")
	}
}
func (u *ui) drawMixtapeSleeve(g ctx, r image.Rectangle, t song, size int) {
	if r.Dx() < 12 {
		return
	}
	c := u.mixtapeSkin
	rawBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 4, c.paper)
	pad := max(3, r.Dx()/25)
	u.artRounded(g, r.Min.X+pad, r.Min.Y+pad, r.Dx()-2*pad, t, size, 2)
	rawBox(g, r.Min.X, r.Max.Y-3, r.Dx(), 3, 0, c.stripe)
}
func (u *ui) drawMixtapeRack(g ctx, w int, title string, items []nativeGroup) int {
	c := u.mixtapeSkin
	u.sectionTitle(g, 0, 0, w-100, 32, title)
	if u.button(g, "mixtape:rack:all", w-95, 1, 95, 30, nil, "Ver todos", ink{}) {
		u.navigate("Álbumes")
	}
	cols := min(3, max(1, w/245))
	width := (w - (cols-1)*10) / cols
	for i, a := range items[:min(cols, len(items))] {
		x := i * (width + 10)
		y := 35
		rawBox(g, x, y, width, 94, 5, panel)
		rawBox(g, x+6, y+6, width-12, 60, 3, c.paper)
		rawBox(g, x+6, y+6, 4, 60, 0, c.stripe)
		u.artRounded(g, x+14, y+11, 50, nativeHomeCover(a), 96, 2)
		u.text(g, x+72, y+9, width-84, 38, a.name, nativeTextStyle{Size: 17, Bold: true, Color: c.ink, Lines: 2})
		u.text(g, x+72, y+46, width-84, 15, "TYPE I / A", nativeTextStyle{Size: 11, Color: c.ink})
		u.caption(g, x+10, y+67, width-48, 24, a.artist, muted)
		if u.button(g, "mixtape:rack:"+a.key, x, y, width, 94, nil, "", ink{}, a.name) {
			u.openNativeGroup(a, true)
		}
		if u.button(g, "mixtape:rack:play:"+a.key, x+width-33, y+66, 26, 24, icons.PlayFilled, "", ink{}, "Reproducir "+a.name) {
			u.playNativeMix(a.tracks)
		}
	}
	return 141
}
func (u *ui) drawMixtapeGroupTile(g ctx, x, y, w int, group nativeGroup, album bool, id string, d geom.LibraryTileLayout, home bool) {
	c := u.mixtapeSkin
	rawBox(g, x, y, w, d.Card.Dy(), 5, panel)
	a := d.Art.Add(image.Pt(x, y))
	u.drawMixtapeSleeve(g, a, nativeHomeCover(group), 96)
	t := d.Title.Add(image.Pt(x, y))
	s := d.Subtitle.Add(image.Pt(x, y))
	u.text(g, t.Min.X, t.Min.Y, t.Dx(), t.Dy(), group.name, nativeTextStyle{Size: typeUI, Bold: true, Lines: 2, Top: true})
	u.text(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), nativeGroupTileSubtitle(group, album, home), nativeTextStyle{Size: typeCaption, Color: muted, Lines: 1})
	if u.button(g, id, x, y, w, d.Card.Dy(), nil, "", ink{}, group.name) {
		u.openNativeGroup(group, album)
	}
	p := d.Play.Add(image.Pt(x, y))
	if u.button(g, id+":play", p.Min.X, p.Min.Y, p.Dx(), p.Dy(), icons.PlayFilled, "", c.key, "Reproducir "+group.name) {
		u.playNativeMix(group.tracks)
	}
}
func nativeMixtapeTrack(g ctx, x, y, w, h int, v float32) {
	if w < 4 || h < 4 {
		return
	}
	n := max(1, w-12)
	cy := y + h/2
	pos := x + 6 + int(float32(n)*max(0, min(1, v)))
	rawBox(g, x+6, cy-3, n, 6, 2, lineStrong())
	rawBox(g, x+6, cy-3, pos-x-6, 6, 2, coral)
	rawBox(g, pos-4, cy-6, 8, 12, 2, coral)
}
func (u *ui) drawMixtapeThemeSample(g ctx, r image.Rectangle, t Theme) {
	c := nativeMixtapeSkinForTheme(t)
	q := r.Inset(7)
	left := max(24, q.Dx()/6)
	rawBox(g, q.Min.X, q.Min.Y, left, q.Dy(), 2, c.shell)
	for i := 0; i < 5; i++ {
		rawBox(g, q.Min.X+5, q.Min.Y+8+i*10, left-10, 4, 1, c.paper)
	}
	d := image.Rect(q.Min.X+left+6, q.Min.Y, q.Max.X, q.Max.Y-18)
	rawBox(g, d.Min.X, d.Min.Y, d.Dx(), d.Dy(), 4, c.deck)
	drawMixtapeCassette(g, image.Rect(d.Min.X+4, d.Min.Y+3, d.Min.X+d.Dx()*62/100, d.Max.Y-3), c, .35, 0)
	u.text(g, d.Min.X+d.Dx()*63/100, d.Min.Y+5, d.Dx()*35/100, 20, "Mixtape", nativeTextStyle{Size: 12, Color: c.deckInk, Bold: true})
	rawBox(g, q.Min.X+left+6, q.Max.Y-14, q.Dx()-left-6, 14, 2, c.deck)
	for i := 0; i < 5; i++ {
		rawBox(g, q.Min.X+left+12+i*13, q.Max.Y-11, 10, 8, 2, c.paper)
	}

}
