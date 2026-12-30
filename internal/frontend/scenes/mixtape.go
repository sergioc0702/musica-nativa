package scenes

import (
	"image"
	"math"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/collection"
	animation "musica-nativa/internal/frontend/animation"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	mixtapegio "musica-nativa/internal/frontend/themes/mixtape"
	"musica-nativa/internal/frontend/ui"
)

func MixtapeMotionActive(u *ui.State, p ui.PlaybackState) bool {
	visible := u.Page == "Escena" || (u.Page == "Inicio" && u.Home.List.Position.First == 0)
	return u.MixtapeChrome && animation.Allowed(u.WindowActive, p.IsPlaying && p.Path != "", visible && u.Shell.Top() < 0, u.Library.AnimationsDisabled || u.AnimationSystemReduced)
}

func MixtapeHand(u *ui.State, g ui.Context, r image.Rectangle, s string, size int, c ui.Ink) {
	if r.Empty() {
		return
	}
	ui.Area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ui.Context) {
		l := material.Label(u.Material, unit.Sp(size), s)
		l.Font.Typeface = font.Typeface("Reenie Beanie, Bricolage Grotesque, Go")
		l.Font.Weight = font.Normal
		l.Color = c
		l.MaxLines = 1
		l.Truncator = "…"
		layout.W.Layout(g, func(g ui.Context) ui.Dimensions { g.Constraints.Min.Y = 0; return l.Layout(g) })
	})
}

func DrawMixtapeBadge(u *ui.State, g ui.Context, x, y, n int) {
	c := u.MixtapeSkin
	ui.RawBox(g, x, y+4, n, n-8, 4, c.Paper)
	ui.RawBox(g, x, y+n-9, n, 5, 0, c.Stripe)
	ui.Icon(g, x+6, y+6, n-12, icons.Disc3, c.Ink)
}

func nativeMixtapeCircle(g ui.Context, x, y, r int, c ui.Ink) {
	if r > 0 {
		ui.RawBox(g, x-r, y-r, r*2, r*2, r, c)
	}
}

// Draw a physical cassette straight into Gio ops. No animated bitmap, image
// decode, GPU filters, permanent frame ticker, or detached worker.
func drawMixtapeCassette(g ui.Context, r image.Rectangle, c palette.MixtapeSkin, progress, phase float64) {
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
	put := func(x, y, a, b, rad int, col ui.Ink) {
		ui.RawBox(g, xx(x), yy(y), max(1, a*w/420), max(1, b*h/258), max(0, rad*w/420), col)
	}
	put(0, 0, 420, 258, 16, palette.BlendTheme(c.Shell, c.DeckInk, 25))
	put(2, 2, 416, 254, 15, c.Shell)
	put(15, 15, 390, 228, 11, palette.BlendTheme(c.Shell, c.Deck, 14))
	put(29, 29, 362, 158, 5, c.Paper)
	put(29, 53, 362, 6, 0, c.Stripe)
	put(29, 64, 362, 3, 0, c.Stripe)
	put(83, 82, 254, 77, 17, c.Glass)
	put(112, 100, 196, 40, 6, palette.RGB(0x38291e))
	for i, cx := range [2]int{126, 294} {
		x, y := xx(cx), yy(121)
		pack := progress
		if i == 0 {
			pack = 1 - progress
		}
		radius := max(4, int(float64(w)/420*(22+14*max(0, min(1, pack)))))
		nativeMixtapeCircle(g, x, y, radius, palette.RGB(0x38291e))
		hub := max(3, 20*w/420)
		nativeMixtapeCircle(g, x, y, hub, c.Paper)
		nativeMixtapeCircle(g, x, y, max(2, hub/2), c.Ink)
		angle := phase
		if i == 1 {
			angle *= 1.23
		}
		for j := 0; j < 6; j++ {
			a := angle + float64(j)*math.Pi/3
			sx := x + int(math.Round(float64(hub)*.73*math.Cos(a)))
			sy := y + int(math.Round(float64(hub)*.73*math.Sin(a)))
			nativeMixtapeCircle(g, sx, sy, max(1, hub/5), c.Ink)
		}
	}
	put(165, 94, 90, 54, 4, palette.BlendTheme(c.Glass, c.Paper, 45))
	put(173, 106, 74, 2, 0, c.Ink)
	put(173, 136, 74, 2, 0, c.Ink)
	for i := 0; i < 7; i++ {
		put(48, 171+i*2, 324, 1, 0, palette.BlendTheme(c.Paper, c.Ink, 12))
	}
	put(116, 201, 188, 42, 4, c.Deck)
	put(184, 213, 52, 14, 3, c.Ink)
	for _, pt := range [4]image.Point{{17, 18}, {403, 18}, {17, 237}, {403, 237}} {
		x, y := xx(pt.X), yy(pt.Y)
		n := max(1, w*5/420)
		nativeMixtapeCircle(g, x, y, n, c.Deck)
		ui.RawBox(g, x-n/2, y, max(1, n), 1, 0, c.Glass)
		ui.RawBox(g, x, y-n/2, 1, max(1, n), 0, c.Glass)
	}
}

func mixtapeCassette(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState) {
	ratio := 0.0
	if p.DurationMs > 0 {
		ratio = max(0, min(1, float64(p.PositionMs)/float64(p.DurationMs)))
	}
	// Reuse the playback snapshot's existing redraws (~4 Hz). Never
	// request another frame just for decorative motion. A small phase
	// increment makes reel movement legible even at the lower cadence.
	if MixtapeMotionActive(u, p) {
		u.MixtapePhase = float64(p.PositionMs%90000) * math.Pi / 3000
	}
	drawMixtapeCassette(g, r, u.MixtapeSkin, ratio, u.MixtapePhase)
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
		u.Text(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), "MIXTAPE / TYPE I", ui.TextStyle{Size: max(9, min(15, w/28)), Color: u.MixtapeSkin.Ink, Bold: true})
		a = rect(315, 30, 374, 53)
		u.Text(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), "A · 60", ui.TextStyle{Size: max(9, min(15, w/28)), Color: u.MixtapeSkin.Ink, Bold: true})
		a = rect(48, 157, 372, 184)
		MixtapeHand(u, g, a, "lado A · mi colección", max(14, min(28, w/17)), u.MixtapeSkin.Ink)
	}
}

func DrawMixtapeHomeHero(u *ui.State, g ui.Context, w int, p ui.PlaybackState, cur ui.Song, m *collection.Overview) int {
	q := mixtapegio.HeroGeometry(w)
	c := u.MixtapeSkin
	_, title, detail, _ := u.HomeHeroCopy(p, cur, m)
	ui.RawBox(g, 0, 0, w, q.Card.Dy(), 8, c.Deck)
	ui.RawBox(g, 8, 0, (w-16)/3, 3, 1, c.Stripe)
	ui.RawBox(g, 8+(w-16)/3, 0, (w-16)/3, 3, 0, c.Meter)
	ui.RawBox(g, 8+2*(w-16)/3, 0, (w-16)/3, 3, 0, c.Paper)
	u.Text(g, 12, 4, q.Deck.Dx(), 22, "STEREO / CASSETTE DECK", ui.TextStyle{Size: 12, Bold: true, Color: c.DeckInk})
	mixtapeCassette(u, g, q.Deck, p)
	u.Text(g, q.Copy.Min.X, 8, q.Copy.Dx(), 32, "En el tocacintas", ui.TextStyle{Size: 19, Color: c.DeckInk, Bold: true})
	u.DrawFittedTitle(g, q.Title, title, min(43, max(23, q.Title.Dx()/10)), c.DeckInk)
	u.Text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, ui.TextStyle{Size: ui.TypeUI, Lines: 2, Color: c.DeckInk})
	if u.Button(g, "mixtape:scene", q.Action.Min.X, q.Action.Min.Y, q.Action.Dx(), q.Action.Dy(), icons.Disc3, "Escena", c.Paper, "Ver escena") {
		u.Navigate("Escena")
	}
	if q.Counter.Dx() >= 50 {
		u.PlaybackAlignedText(g, q.Counter.Min.X, q.Counter.Min.Y, q.Counter.Dx(), q.Counter.Dy(), ui.Clock(int(p.PositionMs/1000)), ui.TextStyle{Size: 22, Color: c.DeckInk, Align: text.End, Bold: true})
	}
	return q.Card.Dy() + ui.SpaceLG
}

func DrawMixtapeScene(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, cur ui.Song) {
	if w < 260 || h < 160 {
		return
	}
	c := u.MixtapeSkin
	title, detail := cur.Title, cur.Artist+" · "+cur.Album
	if cur.ID == "" {
		title = "Elige una cinta"
		detail = "Tu biblioteca local"
	}
	u.Text(g, x, y, w, 43, "Lado A", ui.TextStyle{Size: 30, Bold: true, Color: ui.Foreground})
	r := image.Rect(x, y+44, x+w, y+min(h, 510))
	ui.RawBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 8, c.Deck)
	ui.RawBox(g, r.Min.X+9, r.Min.Y, r.Dx()-18, 3, 1, c.Stripe)
	u.Text(g, r.Min.X+12, r.Min.Y+7, r.Dx()-24, 22, "STEREO / REPRODUCCIÓN ANALÓGICA", ui.TextStyle{Size: 12, Color: c.DeckInk, Bold: true})
	cassette := image.Rect(r.Min.X+14, r.Min.Y+31, r.Max.X-14, r.Max.Y-105)
	mixtapeCassette(u, g, cassette, p)
	t := image.Rect(r.Min.X+15, r.Max.Y-100, r.Max.X-95, r.Max.Y-40)
	u.DrawFittedTitle(g, t, title, min(39, max(22, t.Dx()/12)), c.DeckInk)
	u.Text(g, t.Min.X, r.Max.Y-40, t.Dx(), 32, detail, ui.TextStyle{Size: ui.TypeUI, Color: c.DeckInk, Lines: 2})
	u.PlaybackAlignedText(g, r.Max.X-92, r.Max.Y-90, 78, 43, ui.Clock(int(p.PositionMs/1000)), ui.TextStyle{Size: 23, Bold: true, Color: c.DeckInk, Align: text.End})
	if left := y + h - r.Max.Y; left >= 85 {
		q := image.Rect(x, r.Max.Y+12, x+w, r.Max.Y+left)
		drawNativeCompactQueue(u, g, q, p, "mixtape-scene")
	}
}

func DrawMixtapeSleeve(u *ui.State, g ui.Context, r image.Rectangle, t ui.Song, size int) {
	if r.Dx() < 12 {
		return
	}
	c := u.MixtapeSkin
	ui.RawBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 4, c.Paper)
	pad := max(3, r.Dx()/25)
	u.ArtRounded(g, r.Min.X+pad, r.Min.Y+pad, r.Dx()-2*pad, t, size, 2)
	ui.RawBox(g, r.Min.X, r.Max.Y-3, r.Dx(), 3, 0, c.Stripe)
}

func DrawMixtapeRack(u *ui.State, g ui.Context, w int, title string, items []collection.Group) int {
	c := u.MixtapeSkin
	u.SectionTitle(g, 0, 0, w-100, 32, title)
	if u.Button(g, "mixtape:rack:all", w-95, 1, 95, 30, nil, "Ver todos", ui.Ink{}) {
		u.Navigate("Álbumes")
	}
	cols := min(3, max(1, w/245))
	width := (w - (cols-1)*10) / cols
	for i, a := range items[:min(cols, len(items))] {
		x := i * (width + 10)
		y := 35
		ui.RawBox(g, x, y, width, 94, 5, ui.Panel)
		ui.RawBox(g, x+6, y+6, width-12, 60, 3, c.Paper)
		ui.RawBox(g, x+6, y+6, 4, 60, 0, c.Stripe)
		u.ArtRounded(g, x+14, y+11, 50, ui.HomeCover(a), 96, 2)
		u.Text(g, x+72, y+9, width-84, 38, a.Name, ui.TextStyle{Size: 17, Bold: true, Color: c.Ink, Lines: 2})
		u.Text(g, x+72, y+46, width-84, 15, "TYPE I / A", ui.TextStyle{Size: 11, Color: c.Ink})
		u.Caption(g, x+10, y+67, width-48, 24, a.Artist, ui.Muted)
		if u.Button(g, "mixtape:rack:"+a.Key, x, y, width, 94, nil, "", ui.Ink{}, a.Name) {
			commands.OpenGroup(u, a, true)
		}
		if u.Button(g, "mixtape:rack:play:"+a.Key, x+width-33, y+66, 26, 24, icons.PlayFilled, "", ui.Ink{}, "Reproducir "+a.Name) {
			commands.PlayMix(u, a.Tracks, false)
		}
	}
	return 141
}

func DrawMixtapeGroupTile(u *ui.State, g ui.Context, x, y, w int, group collection.Group, album bool, id string, d geom.LibraryTileLayout, home bool) {
	c := u.MixtapeSkin
	ui.RawBox(g, x, y, w, d.Card.Dy(), 5, ui.Panel)
	a := d.Art.Add(image.Pt(x, y))
	DrawMixtapeSleeve(u, g, a, ui.HomeCover(group), 96)
	t := d.Title.Add(image.Pt(x, y))
	s := d.Subtitle.Add(image.Pt(x, y))
	u.Text(g, t.Min.X, t.Min.Y, t.Dx(), t.Dy(), group.Name, ui.TextStyle{Size: ui.TypeUI, Bold: true, Lines: 2, Top: true})
	u.Text(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), ui.GroupTileSubtitle(group, album, home), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Lines: 1})
	if u.Button(g, id, x, y, w, d.Card.Dy(), nil, "", ui.Ink{}, group.Name) {
		commands.OpenGroup(u, group, album)
	}
	p := d.Play.Add(image.Pt(x, y))
	if u.Button(g, id+":play", p.Min.X, p.Min.Y, p.Dx(), p.Dy(), icons.PlayFilled, "", c.Key, "Reproducir "+group.Name) {
		commands.PlayMix(u, group.Tracks, false)
	}
}

func MixtapeTrack(g ui.Context, x, y, w, h int, v float32) {
	if w < 4 || h < 4 {
		return
	}
	n := max(1, w-12)
	cy := y + h/2
	pos := x + 6 + int(float32(n)*max(0, min(1, v)))
	ui.RawBox(g, x+6, cy-3, n, 6, 2, ui.LineStrong())
	ui.RawBox(g, x+6, cy-3, pos-x-6, 6, 2, ui.Coral)
	ui.RawBox(g, pos-4, cy-6, 8, 12, 2, ui.Coral)
}

func DrawMixtapeThemeSample(u *ui.State, g ui.Context, r image.Rectangle, t ui.Theme) {
	c := palette.MixtapeSkinForTheme(t)
	q := r.Inset(7)
	left := max(24, q.Dx()/6)
	ui.RawBox(g, q.Min.X, q.Min.Y, left, q.Dy(), 2, c.Shell)
	for i := 0; i < 5; i++ {
		ui.RawBox(g, q.Min.X+5, q.Min.Y+8+i*10, left-10, 4, 1, c.Paper)
	}
	d := image.Rect(q.Min.X+left+6, q.Min.Y, q.Max.X, q.Max.Y-18)
	ui.RawBox(g, d.Min.X, d.Min.Y, d.Dx(), d.Dy(), 4, c.Deck)
	drawMixtapeCassette(g, image.Rect(d.Min.X+4, d.Min.Y+3, d.Min.X+d.Dx()*62/100, d.Max.Y-3), c, .35, 0)
	u.Text(g, d.Min.X+d.Dx()*63/100, d.Min.Y+5, d.Dx()*35/100, 20, "Mixtape", ui.TextStyle{Size: 12, Color: c.DeckInk, Bold: true})
	ui.RawBox(g, q.Min.X+left+6, q.Max.Y-14, q.Dx()-left-6, 14, 2, c.Deck)
	for i := 0; i < 5; i++ {
		ui.RawBox(g, q.Min.X+left+12+i*13, q.Max.Y-11, 10, 8, 2, c.Paper)
	}

}
