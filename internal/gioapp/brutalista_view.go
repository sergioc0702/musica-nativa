//go:build gio

package gioapp

import (
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	icons "musica-nativa/internal/lucideicons"
)

func nativeBrutalistaDetailsGeometry(r image.Rectangle) nativeNowPlayingLayout {
	n := nativeNowPlayingGeometry(r)
	size := min(168, n.Artwork.Dx())
	delta := n.Artwork.Dx() - size
	n.Artwork = image.Rect(n.Artwork.Min.X+delta/2, n.Artwork.Min.Y, n.Artwork.Min.X+delta/2+size, n.Artwork.Min.Y+size)
	off := image.Pt(0, -delta)
	n.Metadata = n.Metadata.Add(off)
	n.FileInfo = n.FileInfo.Add(off)
	n.FileInfo.Max.Y = n.FileInfo.Min.Y + 66
	n.Card.Max.Y = min(r.Max.Y, n.FileInfo.Max.Y+12)
	return n
}

// The now-playing cache intentionally holds only one large cover. Scene and
// the side sheet MUST request the very same bucket on high-DPI monitors,
// otherwise the two visible views would keep evicting each other's cover.
func nativeBrutalistaCoverBucket(page string, metric unit.Metric) int {
	size := 168
	if page == "Escena" {
		size = 298
	}
	return nativeNowPlayingBucket(metric.Dp(unit.Dp(size)))
}

func (u *ui) brutalistaTrackInfo(g ctx, r image.Rectangle, t song, p PlaybackState) {
	format := strings.ToUpper(strings.TrimPrefix(t.Format, "."))
	if format == "" {
		format = "—"
	}
	duration := t.DurationSeconds
	if p.Path == t.Path && p.DurationMs > 0 {
		duration = int(p.DurationMs / 1000)
	}
	length := "—"
	if duration > 0 {
		length = clock(duration)
	}
	year, size := "—", "—"
	if t.Year > 0 {
		year = fmt.Sprint(t.Year)
	}
	if t.SizeBytes > 0 {
		size = fmt.Sprintf("%.1f MiB", float64(t.SizeBytes)/(1<<20))
	}
	keys := [4]string{"FORMATO", "DURACIÓN", "AÑO", "TAMAÑO"}
	vals := [4]string{format, length, year, size}
	for i := range keys {
		col, row := i%2, i/2
		x := r.Min.X + col*(r.Dx()/2+2)
		y := r.Min.Y + row*34
		w := r.Dx()/2 - 2
		framedBox(g, x, y, w, 30, 0, 1, bg, lineStrong())
		u.text(g, x+5, y, w-10, 13, keys[i], nativeTextStyle{Size: 10, Color: muted})
		u.text(g, x+5, y+12, w-10, 17, vals[i], nativeTextStyle{Size: typeCaption, Color: fg, Bold: true})
	}
}

func (u *ui) brutalistaMotionFooter(g ctx, r image.Rectangle, p PlaybackState) {
	framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, bg, lineStrong())
	box(g, r.Min.X, r.Min.Y, 3, r.Dy(), 0, coral)
	u.text(g, r.Min.X+10, r.Min.Y+5, r.Dx()-20, 21, "MOVIMIENTO · BRUTALISTA", nativeTextStyle{Size: typeMicro, Color: coral, Bold: true})
	status := "En reposo"
	if u.library.AnimationsDisabled {
		status = "Modo estático"
	} else if u.animationSystemReduced {
		status = "Movimiento reducido"
	} else if u.brutalistaSignalActive(p) {
		status = "Señal activa"
	}
	u.caption(g, r.Min.X+10, r.Min.Y+30, r.Dx()-106, 32, status, muted)
	label := "Desactivar"
	if u.library.AnimationsDisabled {
		label = "Activar"
	}
	if u.button(g, "brutalista:motion-footer", r.Max.X-94, r.Min.Y+29, 84, 34, nil, label, line, "Activar o desactivar animaciones") {
		u.setNativeAnimationsDisabled(!u.library.AnimationsDisabled)
	}
}

func (u *ui) setNativeAnimationsDisabled(disabled bool) {
	if u.library.AnimationsDisabled == disabled {
		return
	}
	u.changeLibrary(func(s *LibraryService) error { return s.NativeSetAnimationsDisabled(disabled) })
}
func (u *ui) brutalistaSignalActive(p PlaybackState) bool {
	scene := u.page == "Escena" || (u.page == "Inicio" && u.homeList.Position.First == 0)
	return nativeBrutalistaMotionAllowed(u.brutalistaChrome, u.windowActive,
		p.IsPlaying && p.Path != "", scene, u.library.AnimationsDisabled || u.animationSystemReduced)
}

// A single bounded collection of rectangles is drawn only on the scene or
// the home hero. No extra worker, timer, decoded frames, or image textures.
func (u *ui) drawBrutalistaSignal(g ctx, r image.Rectangle, p PlaybackState, count int) {
	if r.Empty() {
		return
	}
	on := u.brutalistaSignalActive(p)
	interval := nativeBrutalistaFrameInterval
	if u.page == "Inicio" {
		interval = nativeBrutalistaHomeInterval
	}
	phase := 0.0
	if on {
		phase = float64((g.Now.UnixNano()/int64(interval))%240) * .23
		g.Execute(op.InvalidateCmd{At: g.Now.Add(interval)})
	}
	count = max(1, min(count, r.Dx()/3))
	w := r.Dx()
	for i := 0; i < count; i++ {
		x := r.Min.X + i*w/count
		end := r.Min.X + (i+1)*w/count
		height := .18 + .52*math.Abs(math.Sin(float64(i)*.73))
		if on {
			height = .14 + .78*math.Abs(math.Sin(phase+float64(i)*.67)*math.Cos(phase*.3+float64(i)*.23))
		}
		bh := max(2, int(float64(r.Dy()-2)*height))
		c := coral
		if i%3 == 0 {
			c = blendTheme(coral, rgb(0x8edaad), 58)
		}
		box(g, x, r.Min.Y+(r.Dy()-bh)/2, max(1, end-x-3), bh, 0, c)
	}
}

// A short cover-edge transition shares the signal's existing frame cadence.
// It never makes its own redraw requests, and expires after 150 ms.
func (u *ui) brutalistaCoverSweep(g ctx, r image.Rectangle, p PlaybackState, track song) {
	if !u.brutalistaSignalActive(p) {
		u.brutalistaMotionKey = ""
		return
	}
	key := u.page + "\x00" + track.ID
	if key != u.brutalistaMotionKey {
		u.brutalistaMotionKey = key
		u.brutalistaMotionStart = g.Now
	}
	const duration = 150 * time.Millisecond
	elapsed := g.Now.Sub(u.brutalistaMotionStart)
	if elapsed < 0 || elapsed >= duration {
		return
	}
	width := max(2, int(float64(r.Dx())*float64(elapsed)/float64(duration)))
	box(g, r.Min.X, r.Max.Y-4, min(width, r.Dx()), 4, 0, coral)
}

// Local, inexpensive diagonal styling without filters, textures or blur.
func brutalistaStage(g ctx, r image.Rectangle) {
	framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, bg, lineStrong())
	for x := r.Min.X + 8; x < r.Max.X-2; x += 24 {
		box(g, x, r.Min.Y+5, 1, max(1, r.Dy()-10), 0, blendTheme(bg, line, 46))
	}
	for y := r.Min.Y + 14; y < r.Max.Y-2; y += 30 {
		box(g, r.Min.X+3, y, max(1, r.Dx()-6), 1, 0, blendTheme(bg, line, 28))
	}
}

func (u *ui) drawBrutalistaHomeHero(g ctx, w int, p PlaybackState, cur song, m *nativeHomeOverview) int {
	q := nativeBrutalistaHeroGeometry(w)
	track, title, detail, eyebrow := u.nativeHomeHeroCopy(p, cur, m)
	// Bound to the scrolling list cell. Standard remains on its original path.
	framedBox(g, 0, 0, w, q.Card.Dy(), 0, 2, bg, coral)
	box(g, q.Copy.Min.X+2, q.Copy.Min.Y+2, q.Copy.Dx()-2, q.Copy.Dy()-4, 0, coral)
	brutalistaStage(g, q.Stage.Inset(2))
	on := accentOn()
	box(g, q.Eyebrow.Min.X, q.Eyebrow.Min.Y, min(q.Eyebrow.Dx(), 230), 25, 0, blendTheme(coral, on, 9))
	u.text(g, q.Eyebrow.Min.X+7, q.Eyebrow.Min.Y, min(q.Eyebrow.Dx(), 230)-12, 25, eyebrow,
		nativeTextStyle{Size: typeMicro - 1, Bold: true, Color: on})
	titleSize := 34
	if q.Title.Dx() < 280 {
		titleSize = 26
	}
	if q.Title.Dx() > 460 {
		titleSize = 42
	}
	u.text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), strings.ToUpper(title),
		nativeTextStyle{Size: titleSize, Color: on, Bold: true, Lines: 2, LineHeight: unit.Sp(titleSize - 2)})
	u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: typeUI, Color: on, Lines: 2})
	a := q.Art
	box(g, a.Min.X+4, a.Min.Y+4, a.Dx(), a.Dy(), 0, blendTheme(panel, coral, 24))
	u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), track, 256, 0)
	strokeBox(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), 0, 1, withAlpha(coral, 180))
	u.brutalistaCoverSweep(g, a, p, track)
	// Playback uses exactly the shared native actions.
	label, ic := "Continuar", icons.PlayFilled
	if p.IsPlaying {
		label, ic = "Pausar", icons.PauseFilled
	}
	if q.Play.Dx() < 116 {
		label = ""
	}
	if u.button(g, "resume", q.Play.Min.X, q.Play.Min.Y, q.Play.Dx(), q.Play.Dy(), ic, label, on, "Continuar o pausar") {
		u.nativeHomeHeroAction(p, m)
	}
	if u.button(g, "brutalista:scene", q.Scene.Min.X, q.Scene.Min.Y, q.Scene.Dx(), q.Scene.Dy(), nil, "Escena", on, "Modo escena") {
		u.navigate("Escena")
	}
	u.drawBrutalistaSignal(g, q.Signal, p, 22)
	return q.Card.Dy() + spaceLG
}

func (u *ui) drawBrutalistaScene(g ctx, x, y, w, h int, p PlaybackState, cur song) {
	if w < 320 || h < 260 {
		return
	}
	if p.Path == "" || cur.Path != p.Path {
		cur = song{}
	}
	q := nativeBrutalistaSceneGeometry(w, h)
	area(g, x, y, q.Card.Dx(), q.Card.Dy(), func(g ctx) {
		framedBox(g, 0, 0, w, q.Card.Dy(), 0, 2, panel, coral)
		box(g, q.Header.Min.X, q.Header.Min.Y, q.Header.Dx(), q.Header.Dy(), 0, coral)
		on := accentOn()
		u.text(g, 12, 0, max(1, w-180), 32, "SESIÓN / BRUTALISTA", nativeTextStyle{Size: typeMicro, Color: on, Bold: true})
		label := "EN REPOSO"
		if p.IsPlaying && p.Path != "" {
			label = "REPRODUCIENDO"
		}
		u.playbackAlignedText(g, w-160, 0, 145, 32, label, nativeTextStyle{Size: typeMicro, Color: on, Bold: true, Align: text.End})
		stage := image.Rect(1, q.Header.Max.Y, q.Copy.Min.X, q.Signal.Min.Y-7)
		brutalistaStage(g, stage)
		a := q.Art
		box(g, a.Min.X+5, a.Min.Y+5, a.Dx(), a.Dy(), 0, blendTheme(panel, coral, 30))
		if cur.ID != "" {
			u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, nativeBrutalistaCoverBucket(u.page, g.Metric), 0)
		} else {
			box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), 0, surfaceRaised())
			icon(g, a.Min.X+(a.Dx()-40)/2, a.Min.Y+(a.Dy()-40)/2, 40, icons.Music2, muted)
		}
		strokeBox(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), 0, 2, coral)
		u.brutalistaCoverSweep(g, a, p, cur)
		count := "— / —"
		if u.currentQueueIndex >= 0 && u.currentQueueIndex < len(u.queue) && p.Path != "" {
			count = fmt.Sprintf("%02d / %02d", u.currentQueueIndex+1, len(u.queue))
		}
		u.text(g, q.Count.Min.X, q.Count.Min.Y, q.Count.Dx(), q.Count.Dy(), count, nativeTextStyle{Size: min(54, max(25, q.Count.Dy()-8)), Color: coral, Bold: true})
		title, detail := cur.Title, cur.Artist+" · "+cur.Album
		if cur.ID == "" {
			title = "Nada en reproducción"
			detail = "Elige una canción desde la biblioteca."
		}
		size := min(40, max(22, q.Title.Dy()/2))
		u.text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), strings.ToUpper(title), nativeTextStyle{Size: size, Bold: true, Lines: 2, LineHeight: unit.Sp(size)})
		u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: typeUI, Color: muted, Lines: 2})
		u.text(g, q.Time.Min.X, q.Time.Min.Y, q.Time.Dx(), q.Time.Dy(), clock(int(p.PositionMs/1000))+"  /  "+clock(int(p.DurationMs/1000)), nativeTextStyle{Size: min(28, q.Time.Dy()-4), Color: coral, Bold: true})
		divider(g, 0, q.Signal.Min.Y-7, w)
		signal := q.Signal
		buttonW := min(122, signal.Dx()/3)
		b := image.Rect(signal.Max.X-buttonW, signal.Min.Y, signal.Max.X, signal.Max.Y)
		label = "Movimiento"
		tone := line
		if u.library.AnimationsDisabled {
			label = "Estático"
		} else {
			tone = active
		}
		if u.button(g, "brutalista:motion", b.Min.X, b.Min.Y, b.Dx(), b.Dy(), nil, label, tone, "Activar o desactivar animación") {
			u.setNativeAnimationsDisabled(!u.library.AnimationsDisabled)
		}
		signal.Max.X = b.Min.X - 12
		textW := min(110, signal.Dx()/3)
		u.text(g, signal.Min.X, signal.Min.Y, textW, signal.Dy(), "SEÑAL VISUAL", nativeTextStyle{Size: typeMicro - 1, Bold: true, Color: muted})
		signal.Min.X += textW + 6
		u.drawBrutalistaSignal(g, signal, p, 28)
	})
}

func (u *ui) brutalistaCollectionStats(g ctx, w int, m *nativeHomeOverview) int {
	const h = 58
	framedBox(g, 0, 0, w, h, 0, 1, panel, lineStrong())
	vals := [4]string{fmt.Sprint(m.songCount), fmt.Sprint(m.albumCount), fmt.Sprint(m.artistCount), nativeLibraryDuration(m.seconds)}
	names := [4]string{"CANCIONES", "ÁLBUMES", "ARTISTAS", "DURACIÓN"}
	n := 4
	if w < 620 {
		n = 3
	}
	for i := 0; i < n; i++ {
		x := i * w / n
		end := (i + 1) * w / n
		if i > 0 {
			box(g, x, 0, 1, h, 0, lineStrong())
		}
		u.text(g, x+10, 4, end-x-20, 27, vals[i], nativeTextStyle{Size: typeSection, Color: coral, Bold: true})
		u.caption(g, x+10, 31, end-x-20, 20, names[i], muted)
	}
	return h + spaceMD
}
