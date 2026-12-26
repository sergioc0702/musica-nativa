//go:build gio

package gioapp

import (
	"fmt"
	"image"
	"math"
	geom "musica-nativa/internal/gioapp/geometry"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"musica-nativa/internal/core"
	icons "musica-nativa/internal/lucideicons"
)

func nativeUsesVaporwave(t Theme) bool { return t.Design == core.NativeVaporwaveDesign }
func nativeVaporwaveMotionAllowed(visible, playing, scene, disabled bool) bool {
	return visible && playing && scene && !disabled
}
func (u *ui) vaporwaveMotionActive(p PlaybackState) bool {
	on := u.page == "Escena" || (u.page == "Inicio" && u.homeList.Position.First == 0)
	return u.vaporwaveChrome && nativeVaporwaveMotionAllowed(u.windowActive, p.IsPlaying && p.Path != "", on && u.shell.top() < 0, u.library.AnimationsDisabled || u.animationSystemReduced)
}

// Keep the top-level navigation and content coordinates separate. The
// library views still own the same actions and vertical layout.
type nativeVaporwaveShellLayout struct{ Header, Nav, Body, Content, Detail, Player image.Rectangle }

func nativeVaporwaveShellGeometry(w, h, rightMode int) nativeVaporwaveShellLayout {
	const top = 62
	const nav = 44
	bottom := max(top+nav, h-geom.PlayerHeightForWidth(w))
	right := 0
	if (rightMode > 0 && w >= 920) || (rightMode == 0 && w >= 1130) {
		right = min(292, w/4)
	}
	pad := 18
	if w < 1000 {
		pad = 12
	}
	q := nativeVaporwaveShellLayout{
		Header: image.Rect(0, 0, w, top), Nav: image.Rect(0, top, w, top+nav),
		Body: image.Rect(0, nav, w, bottom), Content: image.Rect(pad, top, w-right-pad, bottom-nav),
		Player: image.Rect(0, bottom, w, h)}
	if right > 0 {
		q.Detail = image.Rect(w-right+5, top+5, w-5, bottom-nav-5)
	}
	return q
}
func (u *ui) drawVaporwaveShell(g ctx, w, h int) PlaybackState {
	paint.Fill(g.Ops, bg)
	u.drawNativeThemeBackground(g, 0, 0, w, h)
	if !u.libraryLoaded {
		u.sectionTitle(g, 18, 50, w-36, 48, "Abriendo biblioteca.")
		return PlaybackState{}
	}
	q := nativeVaporwaveShellGeometry(w, h, u.shell.rightMode)
	p, cur := u.nativePlaybackSnapshot()
	u.drawVaporwaveHeader(g, q.Header, !q.Detail.Empty())
	u.drawVaporwaveNav(g, q.Nav)
	area(g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), func(g ctx) {
		u.drawNativeContent(g, q.Content.Min.X, q.Content.Dx(), q.Content.Max.Y, p, cur)
		if !q.Detail.Empty() {
			u.drawNativeNowPlaying(g, q.Detail, p, cur)
		} else {
			u.nowPlayingMenuTrack = ""
		}
	})
	u.drawFloating(g, w, q.Player.Min.Y, p, cur)
	u.drawPlayerBar(g, w, q.Player.Min.Y, p, cur)
	return p
}
func (u *ui) drawVaporwaveHeader(g ctx, r image.Rectangle, right bool) {
	box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, panel)
	w := r.Dx()
	brandW := 180
	if w < 850 {
		brandW = 48
	}
	u.drawVaporwaveMark(g, 12, 12, 38)
	if brandW > 48 {
		u.text(g, 57, 5, brandW-57, 29, "Música Nativa", nativeTextStyle{Size: 16, Bold: true})
		u.vaporwaveVHS(g, image.Rect(57, 31, brandW, 52), "VAPORWAVE", 20, coral, text.Start)
	}
	end := w - 12
	if w >= 920 {
		if u.button(g, "now-playing-toggle", end-36, 11, 36, 40, icons.Disc3, "", line, "Mostrar u ocultar detalles") {
			if right {
				u.shell.rightMode = -1
			} else {
				u.shell.rightMode = 1
			}
		}
		end -= 42
	}
	pw := min(168, max(40, w/6))
	pl := ""
	if pw >= 165 {
		pl = nativePaletteName(u.activeNativeTheme())
	} else if pw >= 87 {
		pl = "Paleta"
	}
	if u.button(g, "vapor:palette", end-pw, 11, pw, 40, icons.Palette, pl, line, "Paleta de Vaporwave · "+nativePaletteName(u.activeNativeTheme())) {
		u.navigate("Temas")
	}
	end -= pw + 8
	aw := 40
	add := ""
	if w >= 800 {
		aw = 116
		add = "Añadir"
	}
	if u.button(g, "add", end-aw, 11, aw, 40, icons.Plus, add, coral, "Añadir música") {
		u.chooseFolder()
	}
	end -= aw + 8
	sx := brandW + 10
	if sw := end - sx; sw >= 74 {
		u.inputField(g, sx, 11, sw, 40, 40, &u.search, "Buscar en tu biblioteca", typeBody)
		icon(g, sx+12, 22, 18, icons.Search, muted)
		if u.search.Text() != "" {
			if u.button(g, "search-clear", end-33, 15, 29, 31, icons.X, "", ink{}, "Limpiar búsqueda") {
				u.search.SetText("")
			}
		}
		if u.search.Text() == "" && sw > 260 {
			u.caption(g, end-62, 11, 57, 40, "Ctrl K", muted)
		}
	}
	if u.search.Text() != u.query {
		if u.page == "Inicio" || u.page == "Escena" {
			u.navigate("Canciones")
		}
		u.filter()
	}
	divider(g, 0, r.Max.Y-1, w)
}
func (u *ui) drawVaporwaveNav(g ctx, r image.Rectangle) {
	box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, bg)
	chosen := nativeSidebarPage(u.page, u.groupAlbum)
	total := min(r.Dx()-12, 1040)
	start := r.Min.X + (r.Dx()-total)/2
	for i := 0; i < 8; i++ {
		item := nativeNavItem{}
		if i < 6 {
			item = nativeNavItems[i]
		} else if i == 6 {
			item = nativeNavItem{"Escena", icons.ChartNoAxesColumnIncreasing}
		} else {
			item = nativeNavItem{"Ajustes", icons.Settings}
		}
		x, end := start+i*total/8, start+(i+1)*total/8
		width := end - x
		selected := item.page == chosen
		tone := muted
		if selected {
			tone = fg
			box(g, x+2, r.Min.Y+3, width-4, r.Dy()-5, 5, blendTheme(bg, coral, 13))
		}
		if u.button(g, "vapor:nav:"+item.page, x, r.Min.Y, width, r.Dy()-2, nil, "", ink{}, item.page) {
			u.navigate(item.page)
		}
		if width >= 124 {
			icon(g, x+10, r.Min.Y+13, 18, item.icon, tone)
			u.text(g, x+34, r.Min.Y, width-37, r.Dy()-3, item.page, nativeTextStyle{Size: 14, Color: tone, Bold: selected})
		} else if width >= 76 {
			u.playbackAlignedText(g, x+2, r.Min.Y, width-4, r.Dy()-3, item.page, nativeTextStyle{Size: 12, Color: tone, Bold: selected, Align: text.Middle})
		} else {
			icon(g, x+(width-18)/2, r.Min.Y+13, 18, item.icon, tone)
		}
		if selected {
			rawBox(g, x+4, r.Max.Y-3, width-8, 3, 1, coral)
		}
		if i == 7 {
			v := nativeUpdateUI.snapshot()
			if !v.Busy && v.Version != "" {
				rawBox(g, end-9, r.Min.Y+5, 6, 6, 3, coral)
			}
		}
	}
	vaporwaveRule(g, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), u.vaporwaveSkin)
}
func vaporwaveGradient(g ctx, r image.Rectangle, a, b ink, horizontal bool) {
	if r.Empty() {
		return
	}
	q := image.Rect(px(g, r.Min.X), px(g, r.Min.Y), px(g, r.Max.X), px(g, r.Max.Y))
	defer clip.Rect(q).Push(g.Ops).Pop()
	p1 := f32.Pt(float32(q.Min.X), float32(q.Min.Y))
	p2 := f32.Pt(float32(q.Min.X), float32(q.Max.Y))
	if horizontal {
		p2 = f32.Pt(float32(q.Max.X), float32(q.Min.Y))
	}
	paint.LinearGradientOp{Stop1: p1, Stop2: p2, Color1: a, Color2: b}.Add(g.Ops)
	paint.PaintOp{}.Add(g.Ops)
}
func vaporwaveRule(g ctx, r image.Rectangle, c nativeVaporwaveSkin) {
	vaporwaveGradient(g, r, c.chromaA, c.chromaB, true)
}
func (u *ui) vaporwaveVHS(g ctx, r image.Rectangle, s string, size int, c ink, align text.Alignment) {
	if r.Empty() {
		return
	}
	area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ctx) {
		l := material.Label(u.th, unit.Sp(size), s)
		l.Font.Typeface = font.Typeface("VT323, Space Grotesk, Go")
		l.Font.Weight = font.Normal
		l.Color = c
		l.MaxLines = 1
		l.Alignment = align
		l.Truncator = "…"
		d := layout.W
		if align == text.End {
			d = layout.E
		} else if align == text.Middle {
			d = layout.Center
		}
		d.Layout(g, func(g ctx) dim { g.Constraints.Min = image.Point{}; return l.Layout(g) })
	})
}
func vaporwavePolygon(g ctx, col ink, points ...image.Point) {
	if len(points) < 3 {
		return
	}
	var path clip.Path
	path.Begin(g.Ops)
	path.MoveTo(f32.Pt(float32(px(g, points[0].X)), float32(px(g, points[0].Y))))
	for _, pt := range points[1:] {
		path.LineTo(f32.Pt(float32(px(g, pt.X)), float32(px(g, pt.Y))))
	}
	path.Close()
	paint.FillShape(g.Ops, col, clip.Outline{Path: path.End()}.Op())
}
func vaporwaveLine(g ctx, x, y, x2, y2 int, c ink) {
	var p clip.Path
	p.Begin(g.Ops)
	p.MoveTo(f32.Pt(float32(px(g, x)), float32(px(g, y))))
	p.LineTo(f32.Pt(float32(px(g, x2)), float32(px(g, y2))))
	paint.FillShape(g.Ops, c, clip.Stroke{Path: p.End(), Width: float32(max(1, px(g, 1)))}.Op())
}
func vaporwaveSun(g ctx, cy, cx, r int, c nativeVaporwaveSkin) {
	if r < 4 {
		return
	}
	q := image.Rect(cx-r, cy-r, cx+r, cy+r)
	phys := image.Rect(px(g, q.Min.X), px(g, q.Min.Y), px(g, q.Max.X), px(g, q.Max.Y))
	defer clip.Ellipse(phys).Push(g.Ops).Pop()
	vaporwaveGradient(g, q, c.sun1, c.sun2, false)
	for i := 0; i < 5; i++ {
		yy := cy + r*(21+i*14)/100
		rawBox(g, q.Min.X, yy, q.Dx(), max(1, r*(4+i*2)/100), 0, c.sky2)
	}
}
func (u *ui) drawVaporwaveMark(g ctx, x, y, n int) {
	c := u.vaporwaveSkin
	rawBox(g, x, y, n, n, 7, c.sky1)
	vaporwaveSun(g, y+n/2, x+n/2, n*2/5, c)
	rawBox(g, x, y+n*7/10, n, n*3/10, 3, c.floor)
	for i := 0; i < 3; i++ {
		rawBox(g, x+3, y+n*7/10+i*4, n-6, 1, 0, c.grid)
	}
}
func vaporwavePalm(g ctx, x, y, h int, c ink) {
	if h < 18 {
		return
	}
	p := func(a, b int) image.Point { return image.Pt(x+a*h/100, y+b*h/100) }
	q := func(a, b int) f32.Point { v := p(a, b); return f32.Pt(float32(px(g, v.X)), float32(px(g, v.Y))) }
	vaporwavePolygon(g, c, p(-3, 100), p(-5, 58), p(0, 18), p(5, 18), p(2, 59), p(4, 100))
	// Curved leaves are small fixed native Bezier outlines, not raster assets.
	var path clip.Path
	path.Begin(g.Ops)
	leaves := [6][6]image.Point{
		{{-8, -5}, {-37, -5}, {-55, 16}, {-33, 7}, {-18, 15}, {2, 20}},
		{{0, -12}, {-16, -23}, {-28, -18}, {-16, -9}, {-8, 7}, {2, 20}},
		{{17, -12}, {41, -6}, {58, 12}, {38, 4}, {21, 10}, {2, 20}},
		{{25, 9}, {43, 24}, {55, 44}, {36, 27}, {19, 23}, {2, 20}},
		{{-19, 14}, {-42, 29}, {-48, 53}, {-31, 36}, {-12, 25}, {2, 20}},
		{{10, -16}, {27, -23}, {34, -15}, {19, -8}, {14, 8}, {2, 20}},
	}
	for _, l := range leaves {
		path.MoveTo(q(2, 20))
		path.CubeTo(q(l[0].X, l[0].Y), q(l[1].X, l[1].Y), q(l[2].X, l[2].Y))
		path.CubeTo(q(l[3].X, l[3].Y), q(l[4].X, l[4].Y), q(l[5].X, l[5].Y))
		path.Close()
	}
	paint.FillShape(g.Ops, c, clip.Outline{Path: path.End()}.Op())
}

// Bounded vector operations: no animation textures or frame timer.
// Only phase-dependent horizontal lines and star tint change with playback.
func drawVaporwaveLandscape(g ctx, r image.Rectangle, c nativeVaporwaveSkin, phase float64, scene bool) {
	if r.Empty() {
		return
	}
	w, h := r.Dx(), r.Dy()
	physical := image.Rect(px(g, r.Min.X), px(g, r.Min.Y), px(g, r.Max.X), px(g, r.Max.Y))
	defer clip.UniformRRect(physical, px(g, 8)).Push(g.Ops).Pop()
	horizon := r.Min.Y + h*66/100
	if !scene {
		horizon = r.Min.Y + h*72/100
	}
	vaporwaveGradient(g, image.Rect(r.Min.X, r.Min.Y, r.Max.X, horizon+2), c.sky1, c.sky2, false)
	for i := 0; i < 18; i++ {
		x := r.Min.X + 8 + (i*71+13)%max(1, w-16)
		y := r.Min.Y + 5 + (i*39)%max(1, h*43/100)
		size := 1 + i%2
		t := int(42 + 30*math.Sin(phase+float64(i)*.82))
		rawBox(g, x, y, size, size, size, blendTheme(c.sky1, c.sun1, t))
	}
	sr := min(w/7, h*42/100)
	cx := r.Min.X + w*68/100
	cy := r.Min.Y + sr + 7
	vaporwaveSun(g, cy, cx, sr, c)
	ridge := []image.Point{{r.Min.X, horizon}, {r.Min.X, horizon - h/16}, {r.Min.X + w*12/100, horizon - h/6}, {r.Min.X + w*23/100, horizon - h/14}, {r.Min.X + w*34/100, horizon - h/8}, {r.Min.X + w*48/100, horizon - h/38}, {r.Min.X + w*65/100, horizon - h/12}, {r.Min.X + w*75/100, horizon - h/24}, {r.Min.X + w*89/100, horizon - h/7}, {r.Max.X, horizon - h/13}, {r.Max.X, horizon}}
	vaporwavePolygon(g, c.floor, ridge...)
	rawBox(g, r.Min.X, horizon, w, r.Max.Y-horizon, 0, c.floor)
	grid := blendTheme(c.floor, c.grid, 56)
	vx := r.Min.X + w*59/100
	for i := 0; i <= 14; i++ {
		x := r.Min.X - w + (i*3*w)/14
		vaporwaveLine(g, vx, horizon, x, r.Max.Y, grid)
	}
	depth := r.Max.Y - horizon
	for i := 0; i < 8; i++ {
		f := math.Mod(float64(i)/8+phase/15, 1)
		if f < 0 {
			f += 1
		}
		yy := horizon + int(float64(depth)*f*f)
		rawBox(g, r.Min.X, yy, w, 1, 0, grid)
	}
	rawBox(g, r.Min.X, horizon, w, 2, 0, c.grid)
	ph := h * 48 / 100
	vaporwavePalm(g, r.Min.X+w*91/100, horizon-ph+8, ph, c.palm)
	vaporwavePalm(g, r.Min.X+w*80/100, horizon-ph*3/4+6, ph*3/4, c.palm)
	if scene {
		vaporwavePalm(g, r.Min.X+w/9, horizon-ph+8, ph, c.palm)
	}
}
func (u *ui) vaporwaveLandscape(g ctx, r image.Rectangle, p PlaybackState, scene bool) {
	if u.vaporwaveMotionActive(p) {
		u.vaporwavePhase = float64(p.PositionMs%60000) / 2000
	}
	u.drawCachedVaporwaveLandscape(g, r, scene)
}

type nativeVaporwaveHeroLayout struct{ Card, Eyebrow, Title, Detail, Action, Counter, Status image.Rectangle }

func nativeVaporwaveHeroGeometry(w int) nativeVaporwaveHeroLayout {
	w = max(280, w)
	h := 218
	if w >= 1050 {
		h = 252
	}
	if w < 950 {
		h = 176
	}
	x := 15
	end := max(x+140, w*62/100)
	return nativeVaporwaveHeroLayout{image.Rect(0, 0, w, h), image.Rect(x, 11, min(end, w-122), 36), image.Rect(x, 36, end, h-83),
		image.Rect(x, h-82, end, h-46), image.Rect(x, h-43, min(end, x+170), h-7), image.Rect(w-100, h-39, w-9, h-8), image.Rect(w-117, 9, w-9, 36)}
}
func vaporwaveClock(ms int64) string {
	s := max(0, int(ms/1000))
	return fmt.Sprintf("0:%02d:%02d", s/60, s%60)
}
func (u *ui) drawVaporwaveHomeHero(g ctx, w int, p PlaybackState, cur song, m *nativeHomeOverview) int {
	q := nativeVaporwaveHeroGeometry(w)
	_, title, detail, _ := u.nativeHomeHeroCopy(p, cur, m)
	u.vaporwaveLandscape(g, q.Card, p, false)
	// Contrast zone on the left; all six palettes use explicit light ink
	// over the dark text backing, including the light Cromo palette.
	dark := rgb(0x10091e)
	vaporwaveGradient(g, image.Rect(0, 0, q.Card.Dx()*60/100, q.Card.Dy()), withAlpha(dark, 236), withAlpha(dark, 175), true)
	vaporwaveGradient(g, image.Rect(q.Card.Dx()*60/100, 0, q.Card.Dx()*82/100, q.Card.Dy()), withAlpha(dark, 175), withAlpha(dark, 0), true)
	white := rgb(0xfff0fb)
	u.vaporwaveVHS(g, q.Eyebrow, "AHORA EN TU REPRODUCTOR", 21, white, text.Start)
	u.drawNativeFittedTitle(g, q.Title, title, min(45, max(23, q.Title.Dx()/12)), white)
	u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: typeUI, Color: rgb(0xeee2fa), Lines: 1})
	if u.button(g, "vapor:scene", q.Action.Min.X, q.Action.Min.Y, q.Action.Dx(), q.Action.Dy(), nil, "Explorar escena", coral, "Abrir escena") {
		u.navigate("Escena")
	}
	rawBox(g, q.Counter.Min.X, q.Counter.Min.Y, q.Counter.Dx(), q.Counter.Dy(), 4, withAlpha(dark, 220))
	u.vaporwaveVHS(g, q.Counter, vaporwaveClock(p.PositionMs), 22, white, text.Middle)
	rawBox(g, q.Status.Min.X, q.Status.Min.Y, q.Status.Dx(), q.Status.Dy(), 4, withAlpha(dark, 220))
	status := "PAUSE"
	if p.IsPlaying {
		status = "● PLAY"
	}
	u.vaporwaveVHS(g, q.Status, status+" / VHS", 19, white, text.Middle)

	return q.Card.Dy() + spaceLG
}
func (u *ui) drawVaporwaveScene(g ctx, x, y, w, h int, p PlaybackState, cur song) {
	if w < 250 || h < 170 {
		return
	}
	u.pageTitle(g, x, y, w, 43, "Escena / atardecer")
	r := image.Rect(x, y+48, x+w, y+min(h, 490))
	u.vaporwaveLandscape(g, r, p, true)
	dark := rgb(0x10091e)
	white := rgb(0xfff0fb)
	shade := image.Rect(r.Min.X, r.Max.Y-min(145, r.Dy()/2), r.Max.X, r.Max.Y)
	vaporwaveGradient(g, shade, withAlpha(dark, 130), withAlpha(dark, 246), false)
	title, detail := cur.Title, cur.Artist+" · "+cur.Album
	if cur.ID == "" {
		title = "En espera"
		detail = "Elige una canción"
	}
	ey := image.Rect(r.Min.X+16, shade.Min.Y+4, r.Max.X-112, shade.Min.Y+25)
	u.vaporwaveVHS(g, ey, "TRANSMISIÓN NOCTURNA", 21, white, text.Start)
	q := image.Rect(r.Min.X+15, ey.Max.Y, r.Max.X-104, r.Max.Y-34)
	u.drawNativeFittedTitle(g, q, title, min(48, max(23, q.Dy()/2)), white)
	u.text(g, q.Min.X, r.Max.Y-30, q.Dx(), 26, detail, nativeTextStyle{Size: typeUI, Color: white})
	count := image.Rect(r.Max.X-100, r.Max.Y-37, r.Max.X-9, r.Max.Y-8)
	rawBox(g, count.Min.X, count.Min.Y, count.Dx(), count.Dy(), 4, withAlpha(dark, 220))
	u.vaporwaveVHS(g, count, vaporwaveClock(p.PositionMs), 23, white, text.Middle)
	status := image.Rect(r.Max.X-118, r.Min.Y+9, r.Max.X-9, r.Min.Y+37)
	rawBox(g, status.Min.X, status.Min.Y, status.Dx(), status.Dy(), 4, withAlpha(dark, 220))
	s := "PAUSE"
	if p.IsPlaying {
		s = "● PLAY"
	}
	u.vaporwaveVHS(g, status, s+" / VHS", 19, white, text.Middle)
	if left := y + h - r.Max.Y; left >= 65 {
		u.drawNativeCompactQueue(g, image.Rect(x, r.Max.Y+9, x+w, y+h), p, "vapor-scene")
	}
}

func nativeVaporwaveTileGeometry(w int) geom.LibraryTileLayout {
	w = max(60, w)
	a := image.Rect(5, 17, w-5, w+7)
	return geom.LibraryTileLayout{Card: image.Rect(0, 0, w, w+73), Art: a, Title: image.Rect(3, w+12, w-3, w+47), Subtitle: image.Rect(3, w+47, w-3, w+68), Play: image.Rect(w-44, w-36, w-9, w-1)}
}
func (u *ui) drawVaporwaveGroupTile(g ctx, x, y, w int, group nativeGroup, album bool, id string, d geom.LibraryTileLayout, home bool, catalogNo int) {
	c := u.vaporwaveSkin
	if u.button(g, id, x, y, w, d.Card.Dy(), nil, "", ink{}, group.name) {
		u.openNativeGroup(group, album)
	}
	a := d.Art.Add(image.Pt(x, y))
	label := "CAT / ÁLBUM"
	if catalogNo > 0 {
		label = fmt.Sprintf("CAT / %02d", catalogNo)
	}
	if !album {
		label = "ART / " + fmt.Sprintf("%02d", catalogNo)
	}
	u.vaporwaveVHS(g, image.Rect(x+3, y, x+w-3, y+17), label, 16, muted, text.Start)
	hover := u.nativeShelfPlayEmphasized(g, id)
	frame := lineStrong()
	if hover {
		frame = coral
	}
	strokeBox(g, a.Min.X-3, a.Min.Y-3, a.Dx()+6, a.Dy()+6, 6, 1, frame)
	// A square frame with the source aspect ratio retained by artRounded.
	u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), nativeHomeCover(group), 96, 4)
	t := d.Title.Add(image.Pt(x, y))
	s := d.Subtitle.Add(image.Pt(x, y))
	vaporwaveRule(g, image.Rect(t.Min.X, t.Min.Y-4, t.Min.X+22, t.Min.Y-2), c)
	u.text(g, t.Min.X, t.Min.Y, t.Dx(), t.Dy(), group.name, nativeTextStyle{Size: 15, Bold: true, Lines: 2, Top: true, LineHeight: unit.Sp(17)})
	u.text(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), nativeGroupTileSubtitle(group, album, true), nativeTextStyle{Size: 13, Color: muted, Lines: 1})
	divider(g, x+3, y+d.Card.Dy()-1, w-6)
	if hover {
		p := d.Play.Add(image.Pt(x, y))
		if u.button(g, id+":play", p.Min.X, p.Min.Y, p.Dx(), p.Dy(), icons.PlayFilled, "", coral, "Reproducir "+group.name) {
			u.playNativeMix(group.tracks)
		}
	}
	if hover != u.nativeShelfPlayEmphasized(g, id) {
		g.Execute(op.InvalidateCmd{})
	}
}
func (u *ui) drawVaporwaveThemeSample(g ctx, r image.Rectangle, t Theme) {
	c := nativeVaporwaveSkinForTheme(t)
	q := r.Inset(6)
	if q.Dx() < 70 || q.Dy() < 40 {
		return
	}
	rawBox(g, q.Min.X, q.Min.Y, q.Dx(), 13, 3, c.deck)
	vaporwaveRule(g, image.Rect(q.Min.X, q.Min.Y+12, q.Max.X, q.Min.Y+14), c)
	landscape := image.Rect(q.Min.X, q.Min.Y+17, q.Max.X, q.Max.Y-19)
	drawVaporwaveLandscape(g, landscape, c, 0, false)
	u.text(g, q.Min.X+6, q.Min.Y+20, q.Dx()/2, 23, "Vaporwave", nativeTextStyle{Size: 12, Bold: true, Color: rgb(0xfff0fb)})
	rawBox(g, q.Min.X, q.Max.Y-15, q.Dx(), 15, 4, c.deck)
	vaporwaveRule(g, image.Rect(q.Min.X+9, q.Max.Y-8, q.Max.X-9, q.Max.Y-6), c)
}
