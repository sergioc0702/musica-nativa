package scenes

import (
	"fmt"
	"image"
	"time"

	"gioui.org/op"
	"gioui.org/text"

	"musica-nativa/internal/domain/collection"
	animation "musica-nativa/internal/frontend/animation"
	"musica-nativa/internal/frontend/commands"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/session"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
	"musica-nativa/internal/frontend/ui"
)

func terminalMotionActive(u *ui.State, p ui.PlaybackState) bool {
	return u.TerminalChrome && animation.Allowed(u.WindowActive, p.IsPlaying && p.Path != "", u.Page == "Escena" && u.Shell.Top() < 0, u.Library.AnimationsDisabled || u.AnimationSystemReduced)
}

// One short print/reveal on a new cover, never a continuous decorative ticker.
func terminalSceneCover(u *ui.State, g ui.Context, r image.Rectangle, t ui.Song, active bool) {
	u.ArtRounded(g, r.Min.X, r.Min.Y, r.Dx(), t, terminalgio.PixelBucket, 0)
	im, ready := u.Cache[session.CoverKey{ID: t.CoverID, Size: terminalgio.PixelBucket}]
	if t.CoverID != "" && ready && im.Size().X > 0 {
		if u.TerminalMotion.TrackID != t.ID || u.TerminalMotion.CoverID != t.CoverID {
			u.TerminalMotion.TrackID, u.TerminalMotion.CoverID = t.ID, t.CoverID
			u.TerminalMotion.Start = time.Time{}
			if active {
				u.TerminalMotion.Start = g.Now
			}
		}
		if !active {
			u.TerminalMotion.Start = time.Time{}
		}
		if !u.TerminalMotion.Start.IsZero() {
			visible := terminalgio.RevealHeight(r.Dy(), g.Now.Sub(u.TerminalMotion.Start))
			if visible < r.Dy() {
				ui.Box(g, r.Min.X, r.Min.Y+visible, r.Dx(), r.Dy()-visible, 0, ui.Background)
				ui.Box(g, r.Min.X, r.Min.Y+visible, r.Dx(), 1, 0, ui.Coral)
				g.Execute(op.InvalidateCmd{At: g.Now.Add(terminalgio.FrameInterval)})
			} else {
				u.TerminalMotion.Start = time.Time{}
			}
		}
	}
	TerminalRegistration(g, r)
}

func DrawTerminalHomeHero(u *ui.State, g ui.Context, w int, p ui.PlaybackState, cur ui.Song, m *collection.Overview) int {
	q := terminalgio.HeroGeometry(w)
	track, title, detail, eyebrow := u.HomeHeroCopy(p, cur, m)
	ui.Box(g, q.Split, 4, 1, q.Card.Dy()-8, 0, ui.Line)
	ui.Divider(g, 0, q.Card.Dy()-1, w)
	u.Text(g, q.Eyebrow.Min.X, q.Eyebrow.Min.Y, q.Eyebrow.Dx(), q.Eyebrow.Dy(), eyebrow, ui.TextStyle{Size: 12, Color: ui.Coral, Bold: true})
	u.DrawFittedTitle(g, q.Title, title, q.TitleSize, ui.Foreground)
	u.Text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, ui.TextStyle{Size: 14, Color: ui.Muted, Lines: 1})
	note := "Biblioteca local · sin conexión"
	if p.Path != "" {
		note = ui.Clock(int(p.PositionMs/1000)) + " / " + ui.Clock(int(p.DurationMs/1000))
	}
	u.Text(g, q.Time.Min.X, q.Time.Min.Y, q.Time.Dx(), q.Time.Dy(), note, ui.TextStyle{Size: 12, Color: ui.Coral})
	a := q.Art
	u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), track, terminalgio.PixelBucket, 0)
	TerminalRegistration(g, a)
	u.PlaybackAlignedText(g, q.ArtLabel.Min.X, q.ArtLabel.Min.Y, q.ArtLabel.Dx(), q.ArtLabel.Dy(), "LÁMINA / "+collection.TextOr(track.Album, "Archivo local"), ui.TextStyle{Size: 11, Color: ui.Muted, Align: text.Middle})
	ac := q.Action
	// The lower bar is the only transport during active playback; this CTA
	// is available solely to recover or start listening when nothing plays.
	if p.Path == "" {
		if u.Button(g, "resume", ac.Min.X, ac.Min.Y, ac.Dx(), ac.Dy(), icons.PlayFilled, "Continuar", ui.Coral, "Reanudar reproducción") {
			commands.HomeHeroAction(u, p, m)
		}
		ac = q.Scene
	} else {
		ac.Max.X = min(q.Split-12, ac.Min.X+190)
	}
	label := "Abrir escena"
	if ac.Dx() < 110 {
		label = ""
	}
	if u.Button(g, "terminal:scene", ac.Min.X, ac.Min.Y, ac.Dx(), ac.Dy(), icons.ExternalLink, label, ui.Line, "Abrir escena de reproducción") {
		u.Navigate("Escena")
	}
	return q.Card.Dy() + 12
}

func DrawTerminalScene(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, cur ui.Song) {
	if w < 320 || h < 230 {
		return
	}
	if p.Path == "" || cur.Path != p.Path {
		cur = ui.Song{}
	}
	q := terminalgio.SceneGeometry(w, h)
	ui.Area(g, x, y, w, h, func(g ui.Context) {
		u.Text(g, 0, 0, min(240, w), 24, "ESCENA / REPRODUCTOR", ui.TextStyle{Size: 13, Color: ui.Coral, Bold: true})
		if u.Message != "" {
			u.Text(g, min(244, w), 0, w-278, 24, u.Message, ui.TextStyle{Size: 12, Color: ui.Foreground})
			if u.Button(g, "notice-dismiss", w-26, 0, 26, 24, icons.X, "", ui.Ink{}, "Cerrar aviso") {
				u.Message = ""
			}
		}
		ui.Divider(g, 0, 24, w)
		ui.Box(g, q.Split, 32, 1, q.Queue.Min.Y-40, 0, ui.Line)
		terminalSceneCover(u, g, q.Art, cur, terminalMotionActive(u, p))
		u.PlaybackAlignedText(g, q.ArtLabel.Min.X, q.ArtLabel.Min.Y, q.ArtLabel.Dx(), q.ArtLabel.Dy(), "LÁMINA / "+collection.TextOr(cur.Album, "Archivo local"), ui.TextStyle{Size: 11, Color: ui.Muted, Align: text.Middle})
		count := ui.NowPlayingStatus(p, cur)
		if u.CurrentQueueIndex >= 0 && u.CurrentQueueIndex < len(u.Queue) && cur.ID != "" {
			count += fmt.Sprintf(" · PISTA %02d / %02d", u.CurrentQueueIndex+1, len(u.Queue))
		}
		u.Text(g, q.Count.Min.X, q.Count.Min.Y, q.Count.Dx(), q.Count.Dy(), count, ui.TextStyle{Size: 12, Color: ui.Coral, Bold: true})
		title, detail := cur.Title, cur.Artist+" / "+cur.Album
		if cur.ID == "" {
			title = "Sin reproducción"
			detail = "Selecciona una canción"
		}
		u.DrawFittedTitle(g, q.Title, title, min(54, max(18, q.Title.Dy()/2)), ui.Foreground)
		u.Text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, ui.TextStyle{Size: 14, Color: ui.Muted, Lines: 2})
		drawTerminalTechnical(u, g, q.Time, cur)
		if q.Signal.Dy() >= 20 {
			r := q.Signal
			label := "Movimiento: sí"
			if u.Library.AnimationsDisabled || u.AnimationSystemReduced {
				label = "Movimiento: no"
			}
			if u.Button(g, "terminal:motion", r.Min.X, r.Min.Y, min(180, r.Dx()), r.Dy(), nil, label, ui.Line, "Activar o desactivar movimiento") {
				commands.SetAnimationsDisabled(u, !u.Library.AnimationsDisabled)
			}
		}
		ui.Divider(g, 0, q.Queue.Min.Y-5, w)
		ui.Box(g, w/2, q.Queue.Min.Y, 1, q.Queue.Dy(), 0, ui.Line)
		drawNativeCompactQueue(u, g, q.Queue, p, "ficha-scene")
		u.Text(g, q.Feedback.Min.X, q.Queue.Min.Y, q.Feedback.Dx(), 20, "CONSOLA / SESIÓN.LOCAL", ui.TextStyle{Size: 12, Color: ui.Coral, Bold: true})
		drawTerminalFeedback(u, g, q.Feedback)
		drawTerminalConsole(u, g, q.Console, p)
	})
}

func drawNativeCompactQueue(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState, key string) {
	if r.Dx() < 100 || r.Dy() < 25 {
		return
	}
	u.Text(g, r.Min.X, r.Min.Y, r.Dx()-58, 22, "A CONTINUACIÓN", ui.TextStyle{Size: 12, Color: ui.Coral, Bold: true})
	if u.Button(g, key+":queue", r.Max.X-58, r.Min.Y, 58, 22, nil, "Cola", ui.Ink{}, "Abrir cola") {
		u.Shell.Toggle(ui.FloatQueue)
	}
	start := u.CurrentQueueIndex + 1
	if p.Path == "" || u.CurrentQueueIndex < 0 {
		start = len(u.Queue)
	}
	n := min(4, min(max(0, len(u.Queue)-start), max(0, (r.Dy()-26)/25)))
	if n == 0 {
		u.Text(g, r.Min.X, r.Min.Y+26, r.Dx(), 24, "No hay más canciones", ui.TextStyle{Size: 12, Color: ui.Muted})
		return
	}
	for i := 0; i < n; i++ {
		at := start + i
		t := u.Queue[at]
		y := r.Min.Y + 25 + i*25
		if u.Button(g, fmt.Sprintf("%s:queue:%d", key, at), r.Min.X, y, r.Dx(), 25, nil, "", ui.Ink{}, "Reproducir "+t.Title) {
			commands.PlayQueueSnapshot(u, u.Queue, at)
		}
		u.Text(g, r.Min.X, y, 30, 25, fmt.Sprintf("%02d", at+1), ui.TextStyle{Size: 11, Color: ui.Muted})
		u.Text(g, r.Min.X+34, y, r.Dx()-94, 25, t.Title, ui.TextStyle{Size: 13, Bold: true})
		u.PlaybackAlignedText(g, r.Max.X-54, y, 54, 25, ui.Clock(t.DurationSeconds), ui.TextStyle{Size: 12, Color: ui.Muted, Align: text.End})
	}
}

func DrawTerminalHomeRecords(u *ui.State, g ui.Context, w int, p ui.PlaybackState, m *collection.Overview) int {
	const row = 40
	const band = 200
	columns := 3
	if w < 660 {
		columns = 1
	}
	cols := func(i int) image.Rectangle {
		if columns == 1 {
			return image.Rect(0, i*band, w, (i+1)*band)
		}
		return image.Rect(i*w/3, 0, (i+1)*w/3, band)
	}
	for i := 0; i < 3; i++ {
		r := cols(i)
		if i > 0 && columns == 3 {
			ui.Box(g, r.Min.X, r.Min.Y, 1, r.Dy(), 0, ui.Line)
		}
		x := r.Min.X + 8
		cw := r.Dx() - 16
		y := r.Min.Y
		switch i {
		case 0:
			u.Text(g, x, y, cw-70, 30, "ÚLTIMOS REGISTROS", ui.TextStyle{Size: 12, Color: ui.Coral, Bold: true})
			if u.Button(g, "ficha:albums", r.Max.X-76, y+3, 68, 26, nil, "Álbumes", ui.Ink{}, "Ver álbumes") {
				u.Navigate("Álbumes")
			}
			items := m.Recent
			if len(items) == 0 {
				items = m.Newest
			}
			for k, a := range items[:min(4, len(items))] {
				yy := y + 31 + k*row
				if u.Button(g, "ficha:record:"+a.Key, x, yy, cw, row, nil, "", ui.Ink{}, a.Name) {
					commands.OpenGroup(u, a, true)
				}
				u.ArtRounded(g, x, yy+4, 32, ui.HomeCover(a), 64, 0)
				u.Text(g, x+42, yy, cw-42, 21, a.Name, ui.TextStyle{Size: 13, Bold: true})
				u.Text(g, x+42, yy+21, cw-42, 18, a.Artist, ui.TextStyle{Size: 12, Color: ui.Muted})
			}
		case 1:
			drawNativeCompactQueue(u, g, image.Rect(x, y+4, r.Max.X-8, r.Max.Y-6), p, "ficha-home")
		case 2:
			u.Text(g, x, y, cw-70, 30, "LISTAS GUARDADAS", ui.TextStyle{Size: 12, Color: ui.Coral, Bold: true})
			if u.Button(g, "ficha:lists", r.Max.X-76, y+3, 68, 26, nil, "Ver", ui.Ink{}, "Ver playlists") {
				u.Navigate("Playlists")
			}
			if len(u.Library.Playlists) == 0 {
				u.Text(g, x, y+35, cw, 40, "Todavía no tienes listas.", ui.TextStyle{Size: 13, Color: ui.Muted, Lines: 2})
			}
			for k, pl := range u.Library.Playlists[:min(4, len(u.Library.Playlists))] {
				yy := y + 31 + k*row
				if u.Button(g, "ficha:playlist:"+pl.ID, x, yy, cw, row, nil, "", ui.Ink{}, pl.Name) {
					commands.OpenPlaylist(u, pl.ID)
				}
				u.Text(g, x, yy, 30, row, fmt.Sprintf("L%02d", k+1), ui.TextStyle{Size: 11, Color: ui.Muted})
				u.Text(g, x+34, yy, cw-34, 21, pl.Name, ui.TextStyle{Size: 13, Bold: true})
				u.Text(g, x+34, yy+21, cw-34, 18, fmt.Sprintf("%d canciones", pl.TrackCount), ui.TextStyle{Size: 12, Color: ui.Muted})
			}
		}
		ui.Divider(g, r.Min.X, r.Max.Y-1, r.Dx())
	}
	if columns == 1 {
		return 3*band + 12
	}
	return band + 12
}

func drawTerminalTechnical(u *ui.State, g ui.Context, r image.Rectangle, t ui.Song) {
	if t.ID == "" {
		return
	}
	if r.Dy() < 31 || r.Dx() < 280 {
		u.Text(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.NowPlayingFileInfo(t), ui.TextStyle{Size: 12, Color: ui.Foreground})
		return
	}
	year := "—"
	if t.Year > 0 {
		year = fmt.Sprint(t.Year)
	}
	format := collection.TextOr(t.Format, "—")
	if t.SizeBytes > 0 {
		format += fmt.Sprintf(" · %.1f MiB", float64(t.SizeBytes)/(1<<20))
	}
	values := [3]struct{ label, value string }{{"AÑO", year}, {"GÉNERO", collection.TextOr(t.Genre, "—")}, {"FORMATO", format}}
	ui.Divider(g, r.Min.X, r.Min.Y, r.Dx())
	for i, v := range values {
		x := r.Min.X + i*r.Dx()/3
		end := r.Min.X + (i+1)*r.Dx()/3
		if i > 0 {
			ui.Box(g, x, r.Min.Y+1, 1, r.Dy()-2, 0, ui.Line)
			x += 8
		}
		u.Text(g, x, r.Min.Y+1, end-x-3, 14, v.label, ui.TextStyle{Size: 10, Color: ui.Muted, Bold: true})
		u.Text(g, x, r.Min.Y+15, end-x-3, r.Dy()-16, v.value, ui.TextStyle{Size: 12, Color: ui.Foreground})
	}
}

func DrawTerminalCollectionStats(u *ui.State, g ui.Context, w int, m *collection.Overview) int {
	u.SectionTitle(g, 0, 0, w, 32, "Tu colección")
	values := [4]struct{ label, value string }{
		{"CANCIONES", fmt.Sprint(m.SongCount)}, {"ÁLBUMES", fmt.Sprint(m.AlbumCount)},
		{"ARTISTAS", fmt.Sprint(m.ArtistCount)}, {"DURACIÓN", ui.LibraryDuration(m.Seconds)},
	}
	cols := 4
	if w < 560 {
		cols = 2
	}
	for i, v := range values {
		x := i % cols * w / cols
		end := (i%cols + 1) * w / cols
		y := 34 + i/cols*68
		if i%cols > 0 {
			ui.Box(g, x, y, 1, 62, 0, ui.Line)
		}
		u.Text(g, x+8, y+4, end-x-16, 20, v.label, ui.TextStyle{Size: 12, Color: ui.Muted})
		u.Text(g, x+8, y+25, end-x-16, 34, v.value, ui.TextStyle{Size: 18, Color: ui.Foreground, Bold: true})
		ui.Divider(g, x, y+63, end-x)
	}
	return 34 + (4/cols)*68 + 12
}
