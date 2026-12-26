//go:build gio

package gioapp

import (
	"fmt"
	"image"
	"math"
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
	coverID string
	start   time.Time
}

func nativeUsesTerminal(t Theme) bool { return t.Design == core.NativeTerminalDesign }
func (u *ui) hasNativeScene() bool    { return u.brutalistaChrome || u.terminalChrome }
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

// Only Scene requests 64px artwork, decoded by the existing bounded loader.
// Original library images never use the nearest-neighbour filter.
func (u *ui) terminalSceneCover(g ctx, r image.Rectangle, t song, active bool) {
	u.artRounded(g, r.Min.X, r.Min.Y, r.Dx(), t, nativeTerminalPixelBucket, 0)
	k := coverKey{t.CoverID, nativeTerminalPixelBucket}
	im, ready := u.cache[k]
	if t.CoverID != "" && ready && im.Size().X > 0 {
		key := t.ID + "\x00" + t.CoverID
		if u.terminalMotion.coverID != key {
			u.terminalMotion.coverID = key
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
				box(g, r.Min.X, r.Min.Y+visible, r.Dx(), 2, 0, coral)
			}
		}
	}
	strokeBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, lineStrong())
}

func (u *ui) drawTerminalHomeHero(g ctx, w int, p PlaybackState, cur song, m *nativeHomeOverview) int {
	q := nativeBrutalistaHeroGeometry(w)
	track, title, detail, _ := u.nativeHomeHeroCopy(p, cur, m)
	framedBox(g, 0, 0, w, q.Card.Dy(), 0, 1, panel, lineStrong())
	box(g, 0, 0, w, 3, 0, coral)
	u.text(g, q.Eyebrow.Min.X, q.Eyebrow.Min.Y, q.Eyebrow.Dx(), q.Eyebrow.Dy(), "> now_playing", nativeTextStyle{Size: typeUI, Color: coral, Bold: true})
	size := 34
	if q.Title.Dx() < 300 {
		size = 27
	}
	u.drawNativeFittedTitle(g, q.Title, title, size, fg)
	u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: typeUI, Color: muted, Lines: 2})
	stage := q.Stage.Inset(8)
	framedBox(g, stage.Min.X, stage.Min.Y, stage.Dx(), stage.Dy(), 0, 1, bg, lineStrong())
	a := q.Art
	u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), track, 256, 0)
	strokeBox(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), 0, 1, coral)
	u.playbackAlignedText(g, q.Signal.Min.X, q.Signal.Min.Y, q.Signal.Dx(), q.Signal.Dy(), "[ "+nativeNowPlayingStatus(p, track)+" ]", nativeTextStyle{Size: typeMicro, Color: coral, Align: text.Middle})
	label, ic := "Continuar", icons.PlayFilled
	if p.IsPlaying {
		label, ic = "Pausar", icons.PauseFilled
	}
	if q.Play.Dx() < 118 {
		label = ""
	}
	if u.button(g, "resume", q.Play.Min.X, q.Play.Min.Y, q.Play.Dx(), q.Play.Dy(), ic, label, coral, "Continuar o pausar") {
		u.nativeHomeHeroAction(p, m)
	}
	if u.button(g, "terminal:scene", q.Scene.Min.X, q.Scene.Min.Y, q.Scene.Dx(), q.Scene.Dy(), nil, "Escena", line, "Abrir escena") {
		u.navigate("Escena")
	}
	return q.Card.Dy() + spaceLG
}

type nativeTerminalSceneLayout struct{ Card, Header, Art, Count, Title, Detail, Time, Signal, Console, Feedback image.Rectangle }

func nativeTerminalSceneGeometry(w, h int) nativeTerminalSceneLayout {
	h = min(h, 600)
	pad := 12
	header := image.Rect(0, 0, w, 30)
	console := image.Rect(pad, h-67, w-pad, h-33)
	feedback := image.Rect(pad, h-30, w-pad, h-5)
	signal := image.Rect(pad, console.Min.Y-31, w-pad, console.Min.Y-5)
	top, bottom := header.Max.Y+8, signal.Min.Y-8
	split := w * 45 / 100
	size := max(1, min(split-2*pad, bottom-top, 340))
	art := image.Rect((split-size)/2, top+(bottom-top-size)/2, (split-size)/2+size, top+(bottom-top-size)/2+size)
	x, end := split+pad, w-pad
	countH := min(24, max(16, (bottom-top)/5))
	titleH := max(26, min(100, (bottom-top)*38/100))
	detailH := max(16, min(48, (bottom-top)*17/100))
	timeH := max(18, min(42, bottom-top-countH-titleH-detailH))
	copyTop := top + max(0, (bottom-top-countH-titleH-detailH-timeH)/2)
	titleY := copyTop + countH
	return nativeTerminalSceneLayout{Card: image.Rect(0, 0, w, h), Header: header, Art: art, Count: image.Rect(x, copyTop, end, titleY), Title: image.Rect(x, titleY, end, titleY+titleH), Detail: image.Rect(x, titleY+titleH, end, titleY+titleH+detailH), Time: image.Rect(x, titleY+titleH+detailH, end, min(bottom, titleY+titleH+detailH+timeH)), Signal: signal, Console: console, Feedback: feedback}
}
func (u *ui) terminalBars(g ctx, r image.Rectangle, active bool) {
	if r.Empty() {
		return
	}
	n := max(1, min(44, r.Dx()/5))
	phase := 0.0
	if active {
		phase = float64(g.Now.UnixNano()/int64(nativeTerminalFrameInterval)%240) * .23
	}
	for i := 0; i < n; i++ {
		v := .25 + .58*math.Abs(math.Sin(float64(i)*.72+phase))
		h := max(2, int(float64(r.Dy())*v))
		x := r.Min.X + i*r.Dx()/n
		next := r.Min.X + (i+1)*r.Dx()/n
		box(g, x, r.Max.Y-h, max(1, next-x-2), h, 0, coral)
	}
}
func (u *ui) drawTerminalScene(g ctx, x, y, w, h int, p PlaybackState, cur song) {
	if w < 320 || h < 230 {
		return
	}
	if p.Path == "" || p.Path != cur.Path {
		cur = song{}
	}
	q := nativeTerminalSceneGeometry(w, h)
	area(g, x, y, w, q.Card.Dy(), func(g ctx) {
		framedBox(g, 0, 0, w, q.Card.Dy(), 0, 1, panel, lineStrong())
		box(g, 1, 1, w-2, 29, 0, bg)
		u.text(g, 12, 0, w-146, 30, "[ SESSION / TERMINAL ]", nativeTextStyle{Size: typeMicro, Color: coral, Bold: true})
		u.playbackAlignedText(g, w-134, 0, 122, 30, nativeNowPlayingStatus(p, cur), nativeTextStyle{Size: typeMicro, Color: coral, Align: text.End})
		active := u.terminalMotionActive(p)
		u.terminalSceneCover(g, q.Art, cur, active)
		if active {
			g.Execute(op.InvalidateCmd{At: g.Now.Add(nativeTerminalFrameInterval)})
		}
		count := "TRACK -- / --"
		if u.currentQueueIndex >= 0 && u.currentQueueIndex < len(u.queue) && cur.ID != "" {
			count = fmt.Sprintf("TRACK %02d / %02d", u.currentQueueIndex+1, len(u.queue))
		}
		u.text(g, q.Count.Min.X, q.Count.Min.Y, q.Count.Dx(), q.Count.Dy(), count, nativeTextStyle{Size: typeUI, Color: coral, Bold: true})
		title, detail := cur.Title, cur.Artist+" · "+cur.Album
		if cur.ID == "" {
			title = "Sin reproducción"
			detail = "Selecciona una canción"
		}
		u.drawNativeFittedTitle(g, q.Title, title, min(40, max(18, q.Title.Dy()/2)), fg)
		u.text(g, q.Detail.Min.X, q.Detail.Min.Y, q.Detail.Dx(), q.Detail.Dy(), detail, nativeTextStyle{Size: typeUI, Color: muted, Lines: 2})
		u.text(g, q.Time.Min.X, q.Time.Min.Y, q.Time.Dx(), q.Time.Dy(), clock(int(p.PositionMs/1000))+" / "+clock(int(p.DurationMs/1000)), nativeTextStyle{Size: min(26, max(12, q.Time.Dy()-5)), Color: coral, Bold: true})
		divider(g, 12, q.Signal.Min.Y-4, w-24)
		b := image.Rect(q.Signal.Max.X-110, q.Signal.Min.Y, q.Signal.Max.X, q.Signal.Max.Y)
		label := "Animación"
		if u.library.AnimationsDisabled {
			label = "Estático"
		}
		if u.button(g, "terminal:motion", b.Min.X, b.Min.Y, b.Dx(), b.Dy(), nil, label, line, "Activar o desactivar movimiento") {
			u.setNativeAnimationsDisabled(!u.library.AnimationsDisabled)
		}
		u.caption(g, q.Signal.Min.X, q.Signal.Min.Y, 72, q.Signal.Dy(), "VISUAL", muted)
		signal := image.Rect(q.Signal.Min.X+77, q.Signal.Min.Y+4, b.Min.X-10, q.Signal.Max.Y-4)
		u.terminalBars(g, signal, active)
		u.drawTerminalConsole(g, q.Console, p)
		u.text(g, q.Feedback.Min.X, q.Feedback.Min.Y, q.Feedback.Dx(), q.Feedback.Dy(), u.terminalLastLog(), nativeTextStyle{Size: 11, Color: muted, Lines: 2})
	})
	// Below the scene console, display the bounded local command history.
	if h-q.Card.Dy() >= 60 && g.Metric.PxToDp(g.Constraints.Max.X) < 1130 {
		u.drawTerminalLog(g, image.Rect(x, y+q.Card.Dy()+8, x+w, y+h))
	}
}
