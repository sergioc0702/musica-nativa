//go:build gio

package main

import (
	"fmt"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
	"math"
)

func nativeNowPlayingBucket(pixels int) int {
	if pixels <= 320 {
		return 320
	}
	return 640
}

type playerRegions struct{ left, center, right int }

func nativePlayerGeometry(w int) playerRegions {
	left := min(330, max(245, w/4))
	right := min(338, max(220, w/4))
	return playerRegions{left, w - left - right, right}
}
func nativeSeekTarget(v float32, d int64) int {
	if d <= 0 || math.IsNaN(float64(v)) {
		return 0
	}
	return int(float64(max(0, min(1, v)))*float64(d) + .5)
}

// Extract only a representative color from an already decoded cover. This
// bounded grid does not retain pixels or introduce another image allocation.
func nativeCoverTint(im image.Image) ink {
	if im == nil {
		return ink{}
	}
	b := im.Bounds()
	if b.Empty() {
		return ink{}
	}
	var r, g, bb, n uint64
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			rr, gg, bl, a := im.At(b.Min.X+(2*x+1)*b.Dx()/16, b.Min.Y+(2*y+1)*b.Dy()/16).RGBA()
			if a < 32768 {
				continue
			}
			r += uint64(rr >> 8)
			g += uint64(gg >> 8)
			bb += uint64(bl >> 8)
			n++
		}
	}
	if n == 0 {
		return ink{}
	}
	return ink{R: uint8(r / n), G: uint8(g / n), B: uint8(bb / n), A: 255}
}
func (u *ui) playerTint(t song) ink {
	if c := u.coverTints[coverKey{t.CoverID, 96}]; c.A != 0 {
		return blendTheme(panel, c, 12)
	}
	return panel
}

type nativePlayerLayout struct {
	Track, Transport, Seek, Tools, Volume image.Rectangle
	Controls                              [5]image.Rectangle
}

func nativePlayerControlLayout(w, y int) nativePlayerLayout {
	regions := nativePlayerGeometry(w)
	centerLeft := regions.left
	centerRight := w - regions.right
	center := centerLeft + regions.center/2
	c := nativePlayerLayout{
		Track:     image.Rect(18, y+9, centerLeft-10, y+85),
		Transport: image.Rect(center-122, y+6, center+122, y+56),
		Seek:      image.Rect(centerLeft+54, y+57, centerRight-54, y+91),
		Tools:     image.Rect(centerRight+12, y+8, w-18, y+47),
		Volume:    image.Rect(centerRight+12, y+53, w-18, y+90),
	}
	sizes := [5]int{34, 36, 48, 36, 34}
	x := center - 110
	for i, size := range sizes {
		cy := c.Transport.Min.Y + c.Transport.Dy()/2
		c.Controls[i] = image.Rect(x, cy-size/2, x+size, cy-size/2+size)
		x += size + 8
	}
	return c
}

func (u *ui) drawPlayerBar(g ctx, w, y int, p PlaybackState, cur song) {
	if w <= 0 {
		return
	}
	c := nativePlayerControlLayout(w, y)
	u.drawThemeChrome(g, image.Rect(8, y+3, w-8, y+3+nativePlayerHeight-10), u.playerTint(cur), true)
	if p.Path == "" {
		cur = song{Title: "Nada en reproducción", Artist: "Elige una canción"}
	}
	u.drawPlayerTrack(g, c.Track, p, cur)
	u.drawPlayerTransport(g, c, p)
	u.drawPlayerTimeline(g, c.Seek, p)
	u.drawPlayerTools(g, c.Tools, c.Volume, p)
}

func (u *ui) drawPlayerTrack(g ctx, r image.Rectangle, p PlaybackState, cur song) {
	size := 56
	u.artRounded(g, r.Min.X, r.Min.Y+(r.Dy()-size)/2, size, cur, 96, radiusLG)
	x := r.Min.X + size + 12
	end := r.Max.X - 36
	u.text(g, x, r.Min.Y+10, end-x, 28, cur.Title, nativeTextStyle{Size: typeTitle, Bold: true})
	u.caption(g, x, r.Min.Y+39, end-x, 22, cur.Artist, muted)
	if cur.ID == "" || p.Path == "" {
		return
	}
	fav := icons.ActionFavoriteBorder
	fill := ink{}
	if cur.Favorite {
		fav = icons.ActionFavorite
		fill = active
	}
	if u.button(g, "player-favorite", r.Max.X-32, r.Min.Y+(r.Dy()-32)/2, 32, 32, fav, "", fill, "Favorito") {
		u.toggleNativeFavorite(cur.ID)
	}
}

func (u *ui) drawPlayerTransport(g ctx, c nativePlayerLayout, p PlaybackState) {
	r := c.Transport
	box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusPill, surfaceSunken())
	mode := u.service.PlayMode()
	play := icons.AVPlayArrow
	if p.IsPlaying {
		play = icons.AVPause
	}
	repeat := icons.AVRepeat
	if mode.Repeat == RepeatOne {
		repeat = icons.AVRepeatOne
	}
	controls := [5]struct {
		id, action, name string
		ic               []byte
		fill             ink
	}{
		{"player-shuffle", "shuffle", "Aleatorio", icons.AVShuffle, ink{}},
		{"prev", "prev", "Anterior", icons.AVSkipPrevious, ink{}},
		{"toggle", "toggle", "Reproducir o pausar", play, coral},
		{"next", "next", "Siguiente", icons.AVSkipNext, ink{}},
		{"player-repeat", "repeat", "Repetir", repeat, ink{}},
	}
	if mode.Shuffle {
		controls[0].fill = active
	}
	if mode.Repeat != RepeatOff {
		controls[4].fill = active
	}
	for i, b := range controls {
		r := c.Controls[i]
		if u.button(g, b.id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), b.ic, "", b.fill, b.name) {
			if b.action == "toggle" && p.Path == "" && len(u.rows) > 0 {
				u.play(0)
			} else {
				u.control(b.action, 0)
			}
		}
	}
}

func nativeTimelineState(p PlaybackState) PlaybackState {
	if p.Path == "" {
		p.PositionMs = 0
		p.DurationMs = 0
	}
	return p
}
func (u *ui) drawPlayerTimeline(g ctx, r image.Rectangle, p PlaybackState) {
	p = nativeTimelineState(p)
	shown := p.PositionMs
	if u.seek.Dragging() {
		shown = int64(nativeSeekTarget(u.seek.Value, p.DurationMs))
	}
	u.caption(g, r.Min.X-46, r.Min.Y, 44, 30, clock(int(shown/1000)), muted)
	u.caption(g, r.Max.X+6, r.Min.Y, 46, 30, clock(int(p.DurationMs/1000)), muted)
	u.playerSeek(g, r.Min.X, r.Min.Y, r.Dx(), p)
}

func (u *ui) drawPlayerTools(g ctx, tools, volume image.Rectangle, p PlaybackState) {
	x := tools.Min.X
	y := tools.Min.Y + 3
	eqFill := ink{}
	if p.EqualizerOn || u.shell.panels[floatEQ].open {
		eqFill = active
	}
	for i, t := range [3]struct {
		id, label string
		ic        []byte
		fill      ink
		panel     int
	}{
		{"player-lyrics", "Letras", icons.AVSubtitles, u.floatTone(floatLyrics), floatLyrics},
		{"player-queue", "Cola", icons.AVQueueMusic, u.floatTone(floatQueue), floatQueue},
		{"player-eq", "Ecualizador", icons.AVEqualizer, eqFill, floatEQ},
	} {
		if u.button(g, t.id, x+37*i, y, 32, 32, t.ic, "", t.fill, t.label) {
			u.shell.toggle(t.panel)
		}
	}
	if tools.Dx() >= 170 {
		u.caption(g, x+116, y, tools.Dx()-116, 32, fmt.Sprintf("%d%%", p.Volume), muted)
	}
	if p.Volume > 0 {
		u.lastNonzeroVolume = p.Volume
	}
	vol := icons.AVVolumeUp
	if p.Volume == 0 {
		vol = icons.AVVolumeOff
	}
	if u.button(g, "player-mute", volume.Min.X, volume.Min.Y+3, 32, 30, vol, "", ink{}, "Silenciar o activar sonido") {
		if p.Volume > 0 {
			u.control("volume", 0)
		} else {
			u.control("volume", max(1, u.lastNonzeroVolume))
		}
	}
	u.slider(g, volume.Min.X+38, volume.Min.Y, max(1, volume.Dx()-38), &u.volume, "volume", p.Volume, 100)
}
func (u *ui) playerSeek(g ctx, x, y, w int, p PlaybackState) {
	if w <= 0 {
		return
	}
	area(g, x, y, w, 34, func(g ctx) {
		was := u.seek.Dragging()
		changed := u.seek.Update(g)
		dragging := u.seek.Dragging()
		if changed || was {
			u.seekPending = true
		}
		if !dragging && u.seekPending {
			u.seekPending = false
			if p.DurationMs > 0 {
				u.control("seek", nativeSeekTarget(u.seek.Value, p.DurationMs))
			}
		} else if !dragging && !changed {
			u.seek.Value = float32(max(0, p.PositionMs)) / float32(max(1, p.DurationMs))
			u.seek.Value = max(0, min(1, u.seek.Value))
		}
		s := material.Slider(u.th, &u.seek)
		s.Color = coral
		s.Layout(g)
	})
}
