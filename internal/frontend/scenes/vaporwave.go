package scenes

import (
	"fmt"
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/collection"
	animation "musica-nativa/internal/frontend/animation"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	vaporwavegio "musica-nativa/internal/frontend/themes/vaporwave"
	"musica-nativa/internal/frontend/ui"
)

func VaporwaveMotionActive(u *ui.State, p ui.PlaybackState) bool {
	on := u.Page == "Escena" || (u.Page == "Inicio" && u.Home.List.Position.First == 0)
	return u.VaporwaveChrome && animation.Allowed(u.WindowActive, p.IsPlaying && p.Path != "", on && u.Shell.Top() < 0, u.Library.AnimationsDisabled || u.AnimationSystemReduced)
}

// Keep the top-level navigation and content coordinates separate. The
// library views still own the same actions and vertical layout.

func vaporwaveGradient(g ui.Context, r image.Rectangle, a, b ui.Ink, horizontal bool) {
	if r.Empty() {
		return
	}
	q := image.Rect(ui.Px(g, r.Min.X), ui.Px(g, r.Min.Y), ui.Px(g, r.Max.X), ui.Px(g, r.Max.Y))
	defer clip.Rect(q).Push(g.Ops).Pop()
	p1 := f32.Pt(float32(q.Min.X), float32(q.Min.Y))
	p2 := f32.Pt(float32(q.Min.X), float32(q.Max.Y))
	if horizontal {
		p2 = f32.Pt(float32(q.Max.X), float32(q.Min.Y))
	}
	paint.LinearGradientOp{Stop1: p1, Stop2: p2, Color1: a, Color2: b}.Add(g.Ops)
	paint.PaintOp{}.Add(g.Ops)
}

func VaporwaveRule(g ui.Context, r image.Rectangle, c palette.VaporwaveSkin) {
	vaporwaveGradient(g, r, c.ChromaA, c.ChromaB, true)
}

func VaporwaveVHS(u *ui.State, g ui.Context, r image.Rectangle, s string, size int, c ui.Ink, align text.Alignment) {
	if r.Empty() {
		return
	}
	ui.Area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ui.Context) {
		l := material.Label(u.Material, unit.Sp(size), s)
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
		d.Layout(g, func(g ui.Context) ui.Dimensions { g.Constraints.Min = image.Point{}; return l.Layout(g) })
	})
}

func vaporwavePolygon(g ui.Context, col ui.Ink, points ...image.Point) {
	if len(points) < 3 {
		return
	}
	var path clip.Path
	path.Begin(g.Ops)
	path.MoveTo(f32.Pt(float32(ui.Px(g, points[0].X)), float32(ui.Px(g, points[0].Y))))
	for _, pt := range points[1:] {
		path.LineTo(f32.Pt(float32(ui.Px(g, pt.X)), float32(ui.Px(g, pt.Y))))
	}
	path.Close()
	paint.FillShape(g.Ops, col, clip.Outline{Path: path.End()}.Op())
}

func vaporwaveLine(g ui.Context, x, y, x2, y2 int, c ui.Ink) {
	var p clip.Path
	p.Begin(g.Ops)
	p.MoveTo(f32.Pt(float32(ui.Px(g, x)), float32(ui.Px(g, y))))
	p.LineTo(f32.Pt(float32(ui.Px(g, x2)), float32(ui.Px(g, y2))))
	paint.FillShape(g.Ops, c, clip.Stroke{Path: p.End(), Width: float32(max(1, ui.Px(g, 1)))}.Op())
}

func vaporwaveSun(g ui.Context, cy, cx, r int, c palette.VaporwaveSkin) {
	if r < 4 {
		return
	}
	q := image.Rect(cx-r, cy-r, cx+r, cy+r)
	phys := image.Rect(ui.Px(g, q.Min.X), ui.Px(g, q.Min.Y), ui.Px(g, q.Max.X), ui.Px(g, q.Max.Y))
	defer clip.Ellipse(phys).Push(g.Ops).Pop()
	vaporwaveGradient(g, q, c.Sun1, c.Sun2, false)
	for i := 0; i < 5; i++ {
		yy := cy + r*(21+i*14)/100
		ui.RawBox(g, q.Min.X, yy, q.Dx(), max(1, r*(4+i*2)/100), 0, c.Sky2)
	}
}

func DrawVaporwaveMark(u *ui.State, g ui.Context, x, y, n int) {
	c := u.VaporwaveSkin
	ui.RawBox(g, x, y, n, n, 7, c.Sky1)
	vaporwaveSun(g, y+n/2, x+n/2, n*2/5, c)
	ui.RawBox(g, x, y+n*7/10, n, n*3/10, 3, c.Floor)
	for i := 0; i < 3; i++ {
		ui.RawBox(g, x+3, y+n*7/10+i*4, n-6, 1, 0, c.Grid)
	}
}

// The live vector scene and the cached raster use the same Bézier curves.
var vaporwavePalmLeaves = [6][6]image.Point{
	{{-8, -5}, {-37, -5}, {-55, 16}, {-33, 7}, {-18, 15}, {2, 20}},
	{{0, -12}, {-16, -23}, {-28, -18}, {-16, -9}, {-8, 7}, {2, 20}},
	{{17, -12}, {41, -6}, {58, 12}, {38, 4}, {21, 10}, {2, 20}},
	{{25, 9}, {43, 24}, {55, 44}, {36, 27}, {19, 23}, {2, 20}},
	{{-19, 14}, {-42, 29}, {-48, 53}, {-31, 36}, {-12, 25}, {2, 20}},
	{{10, -16}, {27, -23}, {34, -15}, {19, -8}, {14, 8}, {2, 20}},
}

func vaporwavePalm(g ui.Context, x, y, h int, c ui.Ink) {
	if h < 18 {
		return
	}
	p := func(a, b int) image.Point { return image.Pt(x+a*h/100, y+b*h/100) }
	q := func(a, b int) f32.Point { v := p(a, b); return f32.Pt(float32(ui.Px(g, v.X)), float32(ui.Px(g, v.Y))) }
	vaporwavePolygon(g, c, p(-3, 100), p(-5, 58), p(0, 18), p(5, 18), p(2, 59), p(4, 100))
	var path clip.Path
	path.Begin(g.Ops)
	for _, l := range vaporwavePalmLeaves {
		path.MoveTo(q(2, 20))
		path.CubeTo(q(l[0].X, l[0].Y), q(l[1].X, l[1].Y), q(l[2].X, l[2].Y))
		path.CubeTo(q(l[3].X, l[3].Y), q(l[4].X, l[4].Y), q(l[5].X, l[5].Y))
		path.Close()
	}
	paint.FillShape(g.Ops, c, clip.Outline{Path: path.End()}.Op())
}

// Bounded vector operations: no animation textures or frame timer.
// Only phase-dependent horizontal lines and star tint change with playback.
func drawVaporwaveLandscape(g ui.Context, r image.Rectangle, c palette.VaporwaveSkin, phase float64, scene bool) {
	if r.Empty() {
		return
	}
	w, h := r.Dx(), r.Dy()
	physical := image.Rect(ui.Px(g, r.Min.X), ui.Px(g, r.Min.Y), ui.Px(g, r.Max.X), ui.Px(g, r.Max.Y))
	defer clip.UniformRRect(physical, ui.Px(g, 8)).Push(g.Ops).Pop()
	horizon := r.Min.Y + h*66/100
	if !scene {
		horizon = r.Min.Y + h*72/100
	}
	vaporwaveGradient(g, image.Rect(r.Min.X, r.Min.Y, r.Max.X, horizon+2), c.Sky1, c.Sky2, false)
	for i := 0; i < 18; i++ {
		x := r.Min.X + 8 + (i*71+13)%max(1, w-16)
		y := r.Min.Y + 5 + (i*39)%max(1, h*43/100)
		size := 1 + i%2
		t := int(42 + 30*math.Sin(phase+float64(i)*.82))
		ui.RawBox(g, x, y, size, size, size, palette.BlendTheme(c.Sky1, c.Sun1, t))
	}
	sr := min(w/7, h*42/100)
	cx := r.Min.X + w*68/100
	cy := r.Min.Y + sr + 7
	vaporwaveSun(g, cy, cx, sr, c)
	ridge := []image.Point{{r.Min.X, horizon}, {r.Min.X, horizon - h/16}, {r.Min.X + w*12/100, horizon - h/6}, {r.Min.X + w*23/100, horizon - h/14}, {r.Min.X + w*34/100, horizon - h/8}, {r.Min.X + w*48/100, horizon - h/38}, {r.Min.X + w*65/100, horizon - h/12}, {r.Min.X + w*75/100, horizon - h/24}, {r.Min.X + w*89/100, horizon - h/7}, {r.Max.X, horizon - h/13}, {r.Max.X, horizon}}
	vaporwavePolygon(g, c.Floor, ridge...)
	ui.RawBox(g, r.Min.X, horizon, w, r.Max.Y-horizon, 0, c.Floor)
	grid := palette.BlendTheme(c.Floor, c.Grid, 56)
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
		ui.RawBox(g, r.Min.X, yy, w, 1, 0, grid)
	}
	ui.RawBox(g, r.Min.X, horizon, w, 2, 0, c.Grid)
	ph := h * 48 / 100
	vaporwavePalm(g, r.Min.X+w*91/100, horizon-ph+8, ph, c.Palm)
	vaporwavePalm(g, r.Min.X+w*80/100, horizon-ph*3/4+6, ph*3/4, c.Palm)
	if scene {
		vaporwavePalm(g, r.Min.X+w/9, horizon-ph+8, ph, c.Palm)
	}
}

func VaporwaveLandscape(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState, scene bool) {
	if VaporwaveMotionActive(u, p) {
		u.VaporwavePhase = float64(p.PositionMs%60000) / 2000
	}
	drawCachedVaporwaveLandscape(u, g, r, scene)
}

func DrawVaporwaveHomeHero(u *ui.State, g ui.Context, w int, p ui.PlaybackState, cur ui.Song, m *collection.Overview) int {
	q := vaporwavegio.HeroGeometry(w)
	_, title, detail, _ := u.HomeHeroCopy(p, cur, m)
	VaporwaveLandscape(u, g, q.Card, p, false)
	// Contrast zone on the left; all six palettes use explicit light ink
	// over the dark text backing, including the light Cromo palette.
	dark := palette.RGB(0x10091e)
	vaporwaveGradient(g, image.Rect(0, 0, q.Card.Dx()*60/100, q.Card.Dy()), ui.WithAlpha(dark, 236), ui.WithAlpha(dark, 175), true)
	vaporwaveGradient(g, image.Rect(q.Card.Dx()*60/100, 0, q.Card.Dx()*82/100, q.Card.Dy()), ui.WithAlpha(dark, 175), ui.WithAlpha(dark, 0), true)
	white := palette.RGB(0xfff0fb)
	VaporwaveVHS(u, g, q.Eyebrow, "AHORA EN TU REPRODUCTOR", 21, white, text.Start)
	u.DrawFittedTitle(g, q.Title, title, min(45, max(23, q.Title.Dx()/12)), white)
	u.Text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, ui.TextStyle{Size: ui.TypeUI, Color: palette.RGB(0xeee2fa), Lines: 1})
	if u.Button(g, "vapor:scene", q.Action.Min.X, q.Action.Min.Y, q.Action.Dx(), q.Action.Dy(), nil, "Explorar escena", ui.Coral, "Abrir escena") {
		u.Navigate("Escena")
	}
	ui.RawBox(g, q.Counter.Min.X, q.Counter.Min.Y, q.Counter.Dx(), q.Counter.Dy(), 4, ui.WithAlpha(dark, 220))
	VaporwaveVHS(u, g, q.Counter, vaporwavegio.Clock(p.PositionMs), 22, white, text.Middle)
	ui.RawBox(g, q.Status.Min.X, q.Status.Min.Y, q.Status.Dx(), q.Status.Dy(), 4, ui.WithAlpha(dark, 220))
	status := "PAUSE"
	if p.IsPlaying {
		status = "● PLAY"
	}
	VaporwaveVHS(u, g, q.Status, status+" / VHS", 19, white, text.Middle)

	return q.Card.Dy() + ui.SpaceLG
}

func DrawVaporwaveScene(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, cur ui.Song) {
	if w < 250 || h < 170 {
		return
	}
	u.PageTitle(g, x, y, w, 43, "Escena / atardecer")
	r := image.Rect(x, y+48, x+w, y+min(h, 490))
	VaporwaveLandscape(u, g, r, p, true)
	dark := palette.RGB(0x10091e)
	white := palette.RGB(0xfff0fb)
	shade := image.Rect(r.Min.X, r.Max.Y-min(145, r.Dy()/2), r.Max.X, r.Max.Y)
	vaporwaveGradient(g, shade, ui.WithAlpha(dark, 130), ui.WithAlpha(dark, 246), false)
	title, detail := cur.Title, cur.Artist+" · "+cur.Album
	if cur.ID == "" {
		title = "En espera"
		detail = "Elige una canción"
	}
	ey := image.Rect(r.Min.X+16, shade.Min.Y+4, r.Max.X-112, shade.Min.Y+25)
	VaporwaveVHS(u, g, ey, "TRANSMISIÓN NOCTURNA", 21, white, text.Start)
	q := image.Rect(r.Min.X+15, ey.Max.Y, r.Max.X-104, r.Max.Y-34)
	u.DrawFittedTitle(g, q, title, min(48, max(23, q.Dy()/2)), white)
	u.Text(g, q.Min.X, r.Max.Y-30, q.Dx(), 26, detail, ui.TextStyle{Size: ui.TypeUI, Color: white})
	count := image.Rect(r.Max.X-100, r.Max.Y-37, r.Max.X-9, r.Max.Y-8)
	ui.RawBox(g, count.Min.X, count.Min.Y, count.Dx(), count.Dy(), 4, ui.WithAlpha(dark, 220))
	VaporwaveVHS(u, g, count, vaporwavegio.Clock(p.PositionMs), 23, white, text.Middle)
	status := image.Rect(r.Max.X-118, r.Min.Y+9, r.Max.X-9, r.Min.Y+37)
	ui.RawBox(g, status.Min.X, status.Min.Y, status.Dx(), status.Dy(), 4, ui.WithAlpha(dark, 220))
	s := "PAUSE"
	if p.IsPlaying {
		s = "● PLAY"
	}
	VaporwaveVHS(u, g, status, s+" / VHS", 19, white, text.Middle)
	if left := y + h - r.Max.Y; left >= 65 {
		drawNativeCompactQueue(u, g, image.Rect(x, r.Max.Y+9, x+w, y+h), p, "vapor-scene")
	}
}

func DrawVaporwaveGroupTile(u *ui.State, g ui.Context, x, y, w int, group collection.Group, album bool, id string, d geom.LibraryTileLayout, home bool, catalogNo int) {
	c := u.VaporwaveSkin
	if u.Button(g, id, x, y, w, d.Card.Dy(), nil, "", ui.Ink{}, group.Name) {
		commands.OpenGroup(u, group, album)
	}
	a := d.Art.Add(image.Pt(x, y))
	label := "CAT / ÁLBUM"
	if catalogNo > 0 {
		label = fmt.Sprintf("CAT / %02d", catalogNo)
	}
	if !album {
		label = "ART / " + fmt.Sprintf("%02d", catalogNo)
	}
	VaporwaveVHS(u, g, image.Rect(x+3, y, x+w-3, y+17), label, 16, ui.Muted, text.Start)
	hover := u.ShelfPlayEmphasized(g, id)
	frame := ui.LineStrong()
	if hover {
		frame = ui.Coral
	}
	ui.StrokeBox(g, a.Min.X-3, a.Min.Y-3, a.Dx()+6, a.Dy()+6, 6, 1, frame)
	// A square frame with the source aspect ratio retained by artRounded.
	u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), ui.HomeCover(group), 96, 4)
	t := d.Title.Add(image.Pt(x, y))
	s := d.Subtitle.Add(image.Pt(x, y))
	VaporwaveRule(g, image.Rect(t.Min.X, t.Min.Y-4, t.Min.X+22, t.Min.Y-2), c)
	u.Text(g, t.Min.X, t.Min.Y, t.Dx(), t.Dy(), group.Name, ui.TextStyle{Size: 15, Bold: true, Lines: 2, Top: true, LineHeight: unit.Sp(17)})
	u.Text(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), ui.GroupTileSubtitle(group, album, true), ui.TextStyle{Size: 13, Color: ui.Muted, Lines: 1})
	ui.Divider(g, x+3, y+d.Card.Dy()-1, w-6)
	if hover {
		p := d.Play.Add(image.Pt(x, y))
		if u.Button(g, id+":play", p.Min.X, p.Min.Y, p.Dx(), p.Dy(), icons.PlayFilled, "", ui.Coral, "Reproducir "+group.Name) {
			commands.PlayMix(u, group.Tracks, false)
		}
	}
	if hover != u.ShelfPlayEmphasized(g, id) {
		g.Execute(op.InvalidateCmd{})
	}
}

func DrawVaporwaveThemeSample(u *ui.State, g ui.Context, r image.Rectangle, t ui.Theme) {
	c := palette.VaporwaveSkinForTheme(t)
	q := r.Inset(6)
	if q.Dx() < 70 || q.Dy() < 40 {
		return
	}
	ui.RawBox(g, q.Min.X, q.Min.Y, q.Dx(), 13, 3, c.Deck)
	VaporwaveRule(g, image.Rect(q.Min.X, q.Min.Y+12, q.Max.X, q.Min.Y+14), c)
	landscape := image.Rect(q.Min.X, q.Min.Y+17, q.Max.X, q.Max.Y-19)
	drawVaporwaveLandscape(g, landscape, c, 0, false)
	u.Text(g, q.Min.X+6, q.Min.Y+20, q.Dx()/2, 23, "Vaporwave", ui.TextStyle{Size: 12, Bold: true, Color: palette.RGB(0xfff0fb)})
	ui.RawBox(g, q.Min.X, q.Max.Y-15, q.Dx(), 15, 4, c.Deck)
	VaporwaveRule(g, image.Rect(q.Min.X+9, q.Max.Y-8, q.Max.X-9, q.Max.Y-6), c)
}
