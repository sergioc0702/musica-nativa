package scenes

import (
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/commands"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	brutalistagio "musica-nativa/internal/frontend/themes/brutalista"
	"musica-nativa/internal/frontend/ui"
)

// The now-playing cache intentionally holds only one large cover. Scene and
// the side sheet MUST request the very same bucket on high-DPI monitors,
// otherwise the two visible views would keep evicting each other's cover.
func BrutalistaCoverBucket(page string, metric unit.Metric) int {
	size := 168
	if page == "Escena" {
		size = 298
	}
	return ui.NowPlayingBucket(metric.Dp(unit.Dp(size)))
}

func BrutalistaTrackInfo(u *ui.State, g ui.Context, r image.Rectangle, t ui.Song, p ui.PlaybackState) {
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
		length = ui.Clock(duration)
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
		ui.FramedBox(g, x, y, w, 30, 0, 1, ui.Background, ui.LineStrong())
		u.Text(g, x+5, y, w-10, 13, keys[i], ui.TextStyle{Size: 10, Color: ui.Muted})
		u.Text(g, x+5, y+12, w-10, 17, vals[i], ui.TextStyle{Size: ui.TypeCaption, Color: ui.Foreground, Bold: true})
	}
}

func BrutalistaMotionFooter(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState) {
	ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, ui.Background, ui.LineStrong())
	ui.Box(g, r.Min.X, r.Min.Y, 3, r.Dy(), 0, ui.Coral)
	u.Text(g, r.Min.X+10, r.Min.Y+5, r.Dx()-20, 21, "MOVIMIENTO · BRUTALISTA", ui.TextStyle{Size: ui.TypeMicro, Color: ui.Coral, Bold: true})
	status := "En reposo"
	if u.Library.AnimationsDisabled {
		status = "Modo estático"
	} else if u.AnimationSystemReduced {
		status = "Movimiento reducido"
	} else if BrutalistaSignalActive(u, p) {
		status = "Señal activa"
	}
	u.Caption(g, r.Min.X+10, r.Min.Y+30, r.Dx()-106, 32, status, ui.Muted)
	label := "Apagar"
	if u.Library.AnimationsDisabled {
		label = "Activar"
	}
	if u.Button(g, "brutalista:motion-footer", r.Max.X-94, r.Min.Y+29, 84, 34, nil, label, ui.Line, "Activar o desactivar animaciones") {
		commands.SetAnimationsDisabled(u, !u.Library.AnimationsDisabled)
	}
}

func BrutalistaSignalActive(u *ui.State, p ui.PlaybackState) bool {
	scene := u.Page == "Escena" || (u.Page == "Inicio" && u.Home.List.Position.First == 0)
	return ui.BrutalistaMotionAllowed(u.BrutalistaChrome, u.WindowActive,
		p.IsPlaying && p.Path != "", scene, u.Library.AnimationsDisabled || u.AnimationSystemReduced)
}

// A single bounded collection of rectangles is drawn only on the scene or
// the home hero. No extra worker, timer, decoded frames, or image textures.
func DrawBrutalistaSignal(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState, count int) {
	if r.Empty() {
		return
	}
	on := BrutalistaSignalActive(u, p)
	interval := ui.BrutalistaFrameInterval
	if u.Page == "Inicio" {
		interval = ui.BrutalistaHomeInterval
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
		c := ui.Coral
		if i%3 == 0 {
			c = palette.BlendTheme(ui.Coral, palette.RGB(0x8edaad), 58)
		}
		ui.Box(g, x, r.Min.Y+(r.Dy()-bh)/2, max(1, end-x-3), bh, 0, c)
	}
}

// A short cover-edge transition shares the signal's existing frame cadence.
// It never makes its own redraw requests, and expires after 150 ms.
func brutalistaCoverSweep(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState, track ui.Song) {
	if !BrutalistaSignalActive(u, p) {
		u.BrutalistaMotionKey = ""
		return
	}
	key := u.Page + "\x00" + track.ID
	if key != u.BrutalistaMotionKey {
		u.BrutalistaMotionKey = key
		u.BrutalistaMotionStart = g.Now
	}
	const duration = 150 * time.Millisecond
	elapsed := g.Now.Sub(u.BrutalistaMotionStart)
	if elapsed < 0 || elapsed >= duration {
		return
	}
	width := max(2, int(float64(r.Dx())*float64(elapsed)/float64(duration)))
	ui.Box(g, r.Min.X, r.Max.Y-4, min(width, r.Dx()), 4, 0, ui.Coral)
}

// Local, inexpensive diagonal styling without filters, textures or blur.
func brutalistaStage(g ui.Context, r image.Rectangle) {
	ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, ui.Background, ui.LineStrong())
	for x := r.Min.X + 8; x < r.Max.X-2; x += 24 {
		ui.Box(g, x, r.Min.Y+5, 1, max(1, r.Dy()-10), 0, palette.BlendTheme(ui.Background, ui.Line, 46))
	}
	for y := r.Min.Y + 14; y < r.Max.Y-2; y += 30 {
		ui.Box(g, r.Min.X+3, y, max(1, r.Dx()-6), 1, 0, palette.BlendTheme(ui.Background, ui.Line, 28))
	}
}

func DrawBrutalistaHomeHero(u *ui.State, g ui.Context, w int, p ui.PlaybackState, cur ui.Song, m *collection.Overview) int {
	q := brutalistagio.HeroGeometry(w)
	track, title, detail, eyebrow := u.HomeHeroCopy(p, cur, m)
	// Bound to the scrolling list cell. Standard remains on its original path.
	ui.FramedBox(g, 0, 0, w, q.Card.Dy(), 0, 2, ui.Background, ui.Coral)
	ui.Box(g, q.Copy.Min.X+2, q.Copy.Min.Y+2, q.Copy.Dx()-2, q.Copy.Dy()-4, 0, ui.Coral)
	brutalistaStage(g, q.Stage.Inset(2))
	on := ui.AccentOn()
	ui.Box(g, q.Eyebrow.Min.X, q.Eyebrow.Min.Y, min(q.Eyebrow.Dx(), 230), 25, 0, palette.BlendTheme(ui.Coral, on, 9))
	u.Text(g, q.Eyebrow.Min.X+7, q.Eyebrow.Min.Y, min(q.Eyebrow.Dx(), 230)-12, 25, eyebrow,
		ui.TextStyle{Size: ui.TypeMicro - 1, Bold: true, Color: on})
	titleSize := 34
	if q.Title.Dx() < 280 {
		titleSize = 26
	}
	if q.Title.Dx() > 460 {
		titleSize = 42
	}
	u.DrawFittedTitle(g, q.Title, strings.ToUpper(title), titleSize, on)
	u.Text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, ui.TextStyle{Size: ui.TypeUI, Color: on, Lines: 2})
	a := q.Art
	ui.Box(g, a.Min.X+4, a.Min.Y+4, a.Dx(), a.Dy(), 0, palette.BlendTheme(ui.Panel, ui.Coral, 24))
	u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), track, 256, 0)
	ui.StrokeBox(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), 0, 1, ui.WithAlpha(ui.Coral, 180))
	brutalistaCoverSweep(u, g, a, p, track)
	// Playback uses exactly the shared native actions.
	label, ic := "Continuar", icons.PlayFilled
	if p.IsPlaying {
		label, ic = "Pausar", icons.PauseFilled
	}
	if q.Play.Dx() < 116 {
		label = ""
	}
	if u.Button(g, "resume", q.Play.Min.X, q.Play.Min.Y, q.Play.Dx(), q.Play.Dy(), ic, label, on, "Continuar o pausar") {
		commands.HomeHeroAction(u, p, m)
	}
	if u.Button(g, "brutalista:scene", q.Scene.Min.X, q.Scene.Min.Y, q.Scene.Dx(), q.Scene.Dy(), nil, "Escena", on, "Modo escena") {
		u.Navigate("Escena")
	}
	DrawBrutalistaSignal(u, g, q.Signal, p, 22)
	return q.Card.Dy() + ui.SpaceLG
}

func DrawBrutalistaScene(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, cur ui.Song) {
	if w < 320 || h < 260 {
		return
	}
	if p.Path == "" || cur.Path != p.Path {
		cur = ui.Song{}
	}
	q := brutalistagio.SceneGeometry(w, h)
	ui.Area(g, x, y, q.Card.Dx(), q.Card.Dy(), func(g ui.Context) {
		ui.FramedBox(g, 0, 0, w, q.Card.Dy(), 0, 2, ui.Panel, ui.Coral)
		ui.Box(g, q.Header.Min.X, q.Header.Min.Y, q.Header.Dx(), q.Header.Dy(), 0, ui.Coral)
		on := ui.AccentOn()
		u.Text(g, 12, 0, max(1, w-180), 32, "SESIÓN / BRUTALISTA", ui.TextStyle{Size: ui.TypeMicro, Color: on, Bold: true})
		label := "EN REPOSO"
		if p.IsPlaying && p.Path != "" {
			label = "REPRODUCIENDO"
		}
		u.PlaybackAlignedText(g, w-160, 0, 145, 32, label, ui.TextStyle{Size: ui.TypeMicro, Color: on, Bold: true, Align: text.End})
		stage := image.Rect(1, q.Header.Max.Y, q.Copy.Min.X, q.Signal.Min.Y-7)
		brutalistaStage(g, stage)
		a := q.Art
		ui.Box(g, a.Min.X+5, a.Min.Y+5, a.Dx(), a.Dy(), 0, palette.BlendTheme(ui.Panel, ui.Coral, 30))
		if cur.ID != "" {
			u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, BrutalistaCoverBucket(u.Page, g.Metric), 0)
		} else {
			ui.Box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), 0, ui.SurfaceRaised())
			ui.Icon(g, a.Min.X+(a.Dx()-40)/2, a.Min.Y+(a.Dy()-40)/2, 40, icons.Music2, ui.Muted)
		}
		ui.StrokeBox(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), 0, 2, ui.Coral)
		brutalistaCoverSweep(u, g, a, p, cur)
		count := "— / —"
		if u.CurrentQueueIndex >= 0 && u.CurrentQueueIndex < len(u.Queue) && p.Path != "" {
			count = fmt.Sprintf("%02d / %02d", u.CurrentQueueIndex+1, len(u.Queue))
		}
		u.Text(g, q.Count.Min.X, q.Count.Min.Y, q.Count.Dx(), q.Count.Dy(), count, ui.TextStyle{Size: min(54, max(25, q.Count.Dy()-8)), Color: ui.Coral, Bold: true})
		title, detail := cur.Title, cur.Artist+" · "+cur.Album
		if cur.ID == "" {
			title = "Nada en reproducción"
			detail = "Elige una canción desde la biblioteca."
		}
		size := min(40, max(22, q.Title.Dy()/2))
		u.DrawFittedTitle(g, q.Title, strings.ToUpper(title), size, ui.Foreground)
		u.Text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, ui.TextStyle{Size: ui.TypeUI, Color: ui.Muted, Lines: 2})
		u.Text(g, q.Time.Min.X, q.Time.Min.Y, q.Time.Dx(), q.Time.Dy(), ui.Clock(int(p.PositionMs/1000))+"  /  "+ui.Clock(int(p.DurationMs/1000)), ui.TextStyle{Size: min(28, q.Time.Dy()-4), Color: ui.Coral, Bold: true})
		ui.Divider(g, 0, q.Signal.Min.Y-7, w)
		signal := q.Signal
		buttonW := min(122, signal.Dx()/3)
		b := image.Rect(signal.Max.X-buttonW, signal.Min.Y, signal.Max.X, signal.Max.Y)
		label = "Movimiento"
		tone := ui.Line
		if u.Library.AnimationsDisabled {
			label = "Estático"
		} else {
			tone = ui.Active
		}
		if u.Button(g, "brutalista:motion", b.Min.X, b.Min.Y, b.Dx(), b.Dy(), nil, label, tone, "Activar o desactivar animación") {
			commands.SetAnimationsDisabled(u, !u.Library.AnimationsDisabled)
		}
		signal.Max.X = b.Min.X - 12
		textW := min(110, signal.Dx()/3)
		u.Text(g, signal.Min.X, signal.Min.Y, textW, signal.Dy(), "SEÑAL VISUAL", ui.TextStyle{Size: ui.TypeMicro - 1, Bold: true, Color: ui.Muted})
		signal.Min.X += textW + 6
		DrawBrutalistaSignal(u, g, signal, p, 28)
	})
}

func BrutalistaCollectionStats(u *ui.State, g ui.Context, w int, m *collection.Overview) int {
	const h = 58
	ui.FramedBox(g, 0, 0, w, h, 0, 1, ui.Panel, ui.LineStrong())
	vals := [4]string{fmt.Sprint(m.SongCount), fmt.Sprint(m.AlbumCount), fmt.Sprint(m.ArtistCount), ui.LibraryDuration(m.Seconds)}
	names := [4]string{"CANCIONES", "ÁLBUMES", "ARTISTAS", "DURACIÓN"}
	n := 4
	if w < 620 {
		n = 3
	}
	for i := 0; i < n; i++ {
		x := i * w / n
		end := (i + 1) * w / n
		if i > 0 {
			ui.Box(g, x, 0, 1, h, 0, ui.LineStrong())
		}
		u.Text(g, x+10, 4, end-x-20, 27, vals[i], ui.TextStyle{Size: ui.TypeSection, Color: ui.Coral, Bold: true})
		u.Caption(g, x+10, 31, end-x-20, 20, names[i], ui.Muted)
	}
	return h + ui.SpaceMD
}
