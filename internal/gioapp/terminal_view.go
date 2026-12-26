//go:build gio

package gioapp

import (
	"fmt"
	"image"
	"time"

	"gioui.org/op"
	"gioui.org/text"
	"musica-nativa/internal/core"
	icons "musica-nativa/internal/lucideicons"
)

const nativeTerminalPixelBucket = 64
const nativeTerminalFrameInterval = 80 * time.Millisecond
const nativeTerminalRevealDuration = 640 * time.Millisecond

type nativeTerminalMotion struct {
	trackID, coverID string
	start            time.Time
}

func nativeUsesTerminal(t Theme) bool { return t.Design == core.NativeTerminalDesign }
func (u *ui) hasNativeScene() bool {
	return u.brutalistaChrome || u.terminalChrome || u.mixtapeChrome || u.vaporwaveChrome
}
func nativeTerminalMotionAllowed(visible, playing, scene, disabled bool) bool {
	return visible && playing && scene && !disabled
}
func nativeTerminalRevealHeight(h int, elapsed time.Duration) int {
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= nativeTerminalRevealDuration {
		return h
	}
	return min(h, max(0, int(elapsed)*h/int(nativeTerminalRevealDuration)))
}
func (u *ui) terminalMotionActive(p PlaybackState) bool {
	return u.terminalChrome && nativeTerminalMotionAllowed(u.windowActive, p.IsPlaying && p.Path != "", u.page == "Escena" && u.shell.top() < 0, u.library.AnimationsDisabled || u.animationSystemReduced)
}

// One short print/reveal on a new cover, never a continuous decorative ticker.
func (u *ui) terminalSceneCover(g ctx, r image.Rectangle, t song, active bool) {
	u.artRounded(g, r.Min.X, r.Min.Y, r.Dx(), t, nativeTerminalPixelBucket, 0)
	im, ready := u.cache[coverKey{t.CoverID, nativeTerminalPixelBucket}]
	if t.CoverID != "" && ready && im.Size().X > 0 {
		if u.terminalMotion.trackID != t.ID || u.terminalMotion.coverID != t.CoverID {
			u.terminalMotion.trackID, u.terminalMotion.coverID = t.ID, t.CoverID
			u.terminalMotion.start = time.Time{}
			if active {
				u.terminalMotion.start = g.Now
			}
		}
		if !active {
			u.terminalMotion.start = time.Time{}
		}
		if !u.terminalMotion.start.IsZero() {
			visible := nativeTerminalRevealHeight(r.Dy(), g.Now.Sub(u.terminalMotion.start))
			if visible < r.Dy() {
				box(g, r.Min.X, r.Min.Y+visible, r.Dx(), r.Dy()-visible, 0, bg)
				box(g, r.Min.X, r.Min.Y+visible, r.Dx(), 1, 0, coral)
				g.Execute(op.InvalidateCmd{At: g.Now.Add(nativeTerminalFrameInterval)})
			} else {
				u.terminalMotion.start = time.Time{}
			}
		}
	}
	terminalRegistration(g, r)
}

type nativeFichaHeroLayout struct {
	Card, Eyebrow, Title, Detail, Time, Action, Scene, Art, ArtLabel image.Rectangle
	Split                                                            int
	TitleSize                                                        int
}

func nativeFichaHeroGeometry(w int) nativeFichaHeroLayout {
	h := min(380, max(212, w*29/100))
	if w < 1000 {
		h = 198
	}
	split := w * 57 / 100
	if w < 540 {
		split = w * 60 / 100
	}
	pad := 12
	right := max(pad+20, split-pad)
	aw := min(310, min(w-split-2*pad, h-42))
	aw = max(1, aw)
	ax := split + (w-split-aw)/2
	ay := (h - aw - 18) / 2
	stack := min(h-12, 190)
	top := (h - stack) / 2
	ts := min(50, max(24, (right-pad)/11))
	return nativeFichaHeroLayout{
		Card: image.Rect(0, 0, w, h), Split: split, TitleSize: ts,
		Eyebrow:  image.Rect(pad, top, right, top+20),
		Title:    image.Rect(pad, top+22, right, top+min(96, stack-92)),
		Detail:   image.Rect(pad, top+min(96, stack-92), right, top+min(124, stack-64)),
		Time:     image.Rect(pad, top+min(124, stack-64), right, top+min(148, stack-40)),
		Action:   image.Rect(pad, top+stack-36, min(right, pad+136), top+stack),
		Scene:    image.Rect(min(right, pad+146), top+stack-36, right, top+stack),
		Art:      image.Rect(ax, ay, ax+aw, ay+aw),
		ArtLabel: image.Rect(split+pad, ay+aw+3, w-pad, ay+aw+22),
	}
}

func (u *ui) drawTerminalHomeHero(g ctx, w int, p PlaybackState, cur song, m *nativeHomeOverview) int {
	q := nativeFichaHeroGeometry(w)
	track, title, detail, eyebrow := u.nativeHomeHeroCopy(p, cur, m)
	box(g, q.Split, 4, 1, q.Card.Dy()-8, 0, line)
	divider(g, 0, q.Card.Dy()-1, w)
	u.text(g, q.Eyebrow.Min.X, q.Eyebrow.Min.Y, q.Eyebrow.Dx(), q.Eyebrow.Dy(), eyebrow, nativeTextStyle{Size: 12, Color: coral, Bold: true})
	u.drawNativeFittedTitle(g, q.Title, title, q.TitleSize, fg)
	u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: 14, Color: muted, Lines: 1})
	note := "Biblioteca local · sin conexión"
	if p.Path != "" {
		note = clock(int(p.PositionMs/1000)) + " / " + clock(int(p.DurationMs/1000))
	}
	u.text(g, q.Time.Min.X, q.Time.Min.Y, q.Time.Dx(), q.Time.Dy(), note, nativeTextStyle{Size: 12, Color: coral})
	a := q.Art
	u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), track, nativeTerminalPixelBucket, 0)
	terminalRegistration(g, a)
	u.playbackAlignedText(g, q.ArtLabel.Min.X, q.ArtLabel.Min.Y, q.ArtLabel.Dx(), q.ArtLabel.Dy(), "LÁMINA / "+groupText(track.Album, "Archivo local"), nativeTextStyle{Size: 11, Color: muted, Align: text.Middle})
	ac := q.Action
	// The lower bar is the only transport during active playback; this CTA
	// is available solely to recover or start listening when nothing plays.
	if p.Path == "" {
		if u.button(g, "resume", ac.Min.X, ac.Min.Y, ac.Dx(), ac.Dy(), icons.PlayFilled, "Continuar", coral, "Reanudar reproducción") {
			u.nativeHomeHeroAction(p, m)
		}
		ac = q.Scene
	} else {
		ac.Max.X = min(q.Split-12, ac.Min.X+190)
	}
	label := "Abrir escena"
	if ac.Dx() < 110 {
		label = ""
	}
	if u.button(g, "terminal:scene", ac.Min.X, ac.Min.Y, ac.Dx(), ac.Dy(), icons.ExternalLink, label, line, "Abrir escena de reproducción") {
		u.navigate("Escena")
	}
	return q.Card.Dy() + 12
}

type nativeTerminalSceneLayout struct {
	Card, Header, Art, ArtLabel, Count, Title, Detail, Time, Signal, Queue, Console, Feedback image.Rectangle
	Split                                                                                     int
}

func nativeTerminalSceneGeometry(w, h int) nativeTerminalSceneLayout {
	pad := 12
	strip := min(152, max(90, h*24/100))
	split := w * 45 / 100
	top := 26
	mainBottom := h - strip - 4
	mainH := max(1, mainBottom-top)
	size := max(1, min(430, min(split-2*pad, mainH-26)))
	ax := (split - size) / 2
	ay := top + (mainH-size-20)/2
	x, end := split+pad, w-pad
	stack := min(240, mainH)
	cy := top + (mainH-stack)/2
	countH := min(24, max(18, stack/6))
	titleH := max(24, stack*31/100)
	detailH := max(20, stack*18/100)
	timeH := max(18, stack*15/100)
	signalH := max(10, min(34, stack-countH-titleH-detailH-timeH))
	feedbackTop := mainBottom + 27
	consoleY := h - 36
	return nativeTerminalSceneLayout{
		Card: image.Rect(0, 0, w, h), Header: image.Rect(0, 0, w, top), Split: split,
		Art: image.Rect(ax, ay, ax+size, ay+size), ArtLabel: image.Rect(pad, ay+size, split-pad, min(mainBottom, ay+size+22)),
		Count:    image.Rect(x, cy, end, cy+countH),
		Title:    image.Rect(x, cy+countH, end, cy+countH+titleH),
		Detail:   image.Rect(x, cy+countH+titleH, end, cy+countH+titleH+detailH),
		Time:     image.Rect(x, cy+countH+titleH+detailH, end, cy+countH+titleH+detailH+timeH),
		Signal:   image.Rect(x, cy+countH+titleH+detailH+timeH, end, min(mainBottom, cy+countH+titleH+detailH+timeH+signalH)),
		Queue:    image.Rect(pad, mainBottom+5, w/2-12, h),
		Feedback: image.Rect(w/2+12, feedbackTop, end, consoleY-4),
		Console:  image.Rect(w/2+12, consoleY, end, h-2),
	}
}

func (u *ui) drawTerminalScene(g ctx, x, y, w, h int, p PlaybackState, cur song) {
	if w < 320 || h < 230 {
		return
	}
	if p.Path == "" || cur.Path != p.Path {
		cur = song{}
	}
	q := nativeTerminalSceneGeometry(w, h)
	area(g, x, y, w, h, func(g ctx) {
		u.text(g, 0, 0, min(240, w), 24, "ESCENA / REPRODUCTOR", nativeTextStyle{Size: 13, Color: coral, Bold: true})
		if u.msg != "" {
			u.text(g, min(244, w), 0, w-278, 24, u.msg, nativeTextStyle{Size: 12, Color: fg})
			if u.button(g, "notice-dismiss", w-26, 0, 26, 24, icons.X, "", ink{}, "Cerrar aviso") {
				u.msg = ""
			}
		}
		divider(g, 0, 24, w)
		box(g, q.Split, 32, 1, q.Queue.Min.Y-40, 0, line)
		u.terminalSceneCover(g, q.Art, cur, u.terminalMotionActive(p))
		u.playbackAlignedText(g, q.ArtLabel.Min.X, q.ArtLabel.Min.Y, q.ArtLabel.Dx(), q.ArtLabel.Dy(), "LÁMINA / "+groupText(cur.Album, "Archivo local"), nativeTextStyle{Size: 11, Color: muted, Align: text.Middle})
		count := nativeNowPlayingStatus(p, cur)
		if u.currentQueueIndex >= 0 && u.currentQueueIndex < len(u.queue) && cur.ID != "" {
			count += fmt.Sprintf(" · PISTA %02d / %02d", u.currentQueueIndex+1, len(u.queue))
		}
		u.text(g, q.Count.Min.X, q.Count.Min.Y, q.Count.Dx(), q.Count.Dy(), count, nativeTextStyle{Size: 12, Color: coral, Bold: true})
		title, detail := cur.Title, cur.Artist+" / "+cur.Album
		if cur.ID == "" {
			title = "Sin reproducción"
			detail = "Selecciona una canción"
		}
		u.drawNativeFittedTitle(g, q.Title, title, min(54, max(18, q.Title.Dy()/2)), fg)
		u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: 14, Color: muted, Lines: 2})
		u.drawTerminalTechnical(g, q.Time, cur)
		if q.Signal.Dy() >= 20 {
			r := q.Signal
			label := "Movimiento: sí"
			if u.library.AnimationsDisabled || u.animationSystemReduced {
				label = "Movimiento: no"
			}
			if u.button(g, "terminal:motion", r.Min.X, r.Min.Y, min(180, r.Dx()), r.Dy(), nil, label, line, "Activar o desactivar movimiento") {
				u.setNativeAnimationsDisabled(!u.library.AnimationsDisabled)
			}
		}
		divider(g, 0, q.Queue.Min.Y-5, w)
		box(g, w/2, q.Queue.Min.Y, 1, q.Queue.Dy(), 0, line)
		u.drawNativeCompactQueue(g, q.Queue, p, "ficha-scene")
		u.text(g, q.Feedback.Min.X, q.Queue.Min.Y, q.Feedback.Dx(), 20, "CONSOLA / SESIÓN.LOCAL", nativeTextStyle{Size: 12, Color: coral, Bold: true})
		u.drawTerminalFeedback(g, q.Feedback)
		u.drawTerminalConsole(g, q.Console, p)
	})
}
func (u *ui) drawNativeCompactQueue(g ctx, r image.Rectangle, p PlaybackState, key string) {
	if r.Dx() < 100 || r.Dy() < 25 {
		return
	}
	u.text(g, r.Min.X, r.Min.Y, r.Dx()-58, 22, "A CONTINUACIÓN", nativeTextStyle{Size: 12, Color: coral, Bold: true})
	if u.button(g, key+":queue", r.Max.X-58, r.Min.Y, 58, 22, nil, "Cola", ink{}, "Abrir cola") {
		u.shell.toggle(floatQueue)
	}
	start := u.currentQueueIndex + 1
	if p.Path == "" || u.currentQueueIndex < 0 {
		start = len(u.queue)
	}
	n := min(4, min(max(0, len(u.queue)-start), max(0, (r.Dy()-26)/25)))
	if n == 0 {
		u.text(g, r.Min.X, r.Min.Y+26, r.Dx(), 24, "No hay más canciones", nativeTextStyle{Size: 12, Color: muted})
		return
	}
	for i := 0; i < n; i++ {
		at := start + i
		t := u.queue[at]
		y := r.Min.Y + 25 + i*25
		if u.button(g, fmt.Sprintf("%s:queue:%d", key, at), r.Min.X, y, r.Dx(), 25, nil, "", ink{}, "Reproducir "+t.Title) {
			u.playNativeQueueSnapshot(u.queue, at)
		}
		u.text(g, r.Min.X, y, 30, 25, fmt.Sprintf("%02d", at+1), nativeTextStyle{Size: 11, Color: muted})
		u.text(g, r.Min.X+34, y, r.Dx()-94, 25, t.Title, nativeTextStyle{Size: 13, Bold: true})
		u.playbackAlignedText(g, r.Max.X-54, y, 54, 25, clock(t.DurationSeconds), nativeTextStyle{Size: 12, Color: muted, Align: text.End})
	}
}

func (u *ui) drawTerminalHomeRecords(g ctx, w int, p PlaybackState, m *nativeHomeOverview) int {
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
			box(g, r.Min.X, r.Min.Y, 1, r.Dy(), 0, line)
		}
		x := r.Min.X + 8
		cw := r.Dx() - 16
		y := r.Min.Y
		switch i {
		case 0:
			u.text(g, x, y, cw-70, 30, "ÚLTIMOS REGISTROS", nativeTextStyle{Size: 12, Color: coral, Bold: true})
			if u.button(g, "ficha:albums", r.Max.X-76, y+3, 68, 26, nil, "Álbumes", ink{}, "Ver álbumes") {
				u.navigate("Álbumes")
			}
			items := m.recent
			if len(items) == 0 {
				items = m.newest
			}
			for k, a := range items[:min(4, len(items))] {
				yy := y + 31 + k*row
				if u.button(g, "ficha:record:"+a.key, x, yy, cw, row, nil, "", ink{}, a.name) {
					u.openNativeGroup(a, true)
				}
				u.artRounded(g, x, yy+4, 32, nativeHomeCover(a), 64, 0)
				u.text(g, x+42, yy, cw-42, 21, a.name, nativeTextStyle{Size: 13, Bold: true})
				u.text(g, x+42, yy+21, cw-42, 18, a.artist, nativeTextStyle{Size: 12, Color: muted})
			}
		case 1:
			u.drawNativeCompactQueue(g, image.Rect(x, y+4, r.Max.X-8, r.Max.Y-6), p, "ficha-home")
		case 2:
			u.text(g, x, y, cw-70, 30, "LISTAS GUARDADAS", nativeTextStyle{Size: 12, Color: coral, Bold: true})
			if u.button(g, "ficha:lists", r.Max.X-76, y+3, 68, 26, nil, "Ver", ink{}, "Ver playlists") {
				u.navigate("Playlists")
			}
			if len(u.library.Playlists) == 0 {
				u.text(g, x, y+35, cw, 40, "Todavía no tienes listas.", nativeTextStyle{Size: 13, Color: muted, Lines: 2})
			}
			for k, pl := range u.library.Playlists[:min(4, len(u.library.Playlists))] {
				yy := y + 31 + k*row
				if u.button(g, "ficha:playlist:"+pl.ID, x, yy, cw, row, nil, "", ink{}, pl.Name) {
					u.openPlaylist(pl.ID)
				}
				u.text(g, x, yy, 30, row, fmt.Sprintf("L%02d", k+1), nativeTextStyle{Size: 11, Color: muted})
				u.text(g, x+34, yy, cw-34, 21, pl.Name, nativeTextStyle{Size: 13, Bold: true})
				u.text(g, x+34, yy+21, cw-34, 18, fmt.Sprintf("%d canciones", pl.TrackCount), nativeTextStyle{Size: 12, Color: muted})
			}
		}
		divider(g, r.Min.X, r.Max.Y-1, r.Dx())
	}
	if columns == 1 {
		return 3*band + 12
	}
	return band + 12
}

func (u *ui) drawTerminalTechnical(g ctx, r image.Rectangle, t song) {
	if t.ID == "" {
		return
	}
	if r.Dy() < 31 || r.Dx() < 280 {
		u.text(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nativeNowPlayingFileInfo(t), nativeTextStyle{Size: 12, Color: fg})
		return
	}
	year := "—"
	if t.Year > 0 {
		year = fmt.Sprint(t.Year)
	}
	format := groupText(t.Format, "—")
	if t.SizeBytes > 0 {
		format += fmt.Sprintf(" · %.1f MiB", float64(t.SizeBytes)/(1<<20))
	}
	values := [3]struct{ label, value string }{{"AÑO", year}, {"GÉNERO", groupText(t.Genre, "—")}, {"FORMATO", format}}
	divider(g, r.Min.X, r.Min.Y, r.Dx())
	for i, v := range values {
		x := r.Min.X + i*r.Dx()/3
		end := r.Min.X + (i+1)*r.Dx()/3
		if i > 0 {
			box(g, x, r.Min.Y+1, 1, r.Dy()-2, 0, line)
			x += 8
		}
		u.text(g, x, r.Min.Y+1, end-x-3, 14, v.label, nativeTextStyle{Size: 10, Color: muted, Bold: true})
		u.text(g, x, r.Min.Y+15, end-x-3, r.Dy()-16, v.value, nativeTextStyle{Size: 12, Color: fg})
	}
}

func (u *ui) drawTerminalCollectionStats(g ctx, w int, m *nativeHomeOverview) int {
	u.sectionTitle(g, 0, 0, w, 32, "Tu colección")
	values := [4]struct{ label, value string }{
		{"CANCIONES", fmt.Sprint(m.songCount)}, {"ÁLBUMES", fmt.Sprint(m.albumCount)},
		{"ARTISTAS", fmt.Sprint(m.artistCount)}, {"DURACIÓN", nativeLibraryDuration(m.seconds)},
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
			box(g, x, y, 1, 62, 0, line)
		}
		u.text(g, x+8, y+4, end-x-16, 20, v.label, nativeTextStyle{Size: 12, Color: muted})
		u.text(g, x+8, y+25, end-x-16, 34, v.value, nativeTextStyle{Size: 18, Color: fg, Bold: true})
		divider(g, x, y+63, end-x)
	}
	return 34 + (4/cols)*68 + 12
}
