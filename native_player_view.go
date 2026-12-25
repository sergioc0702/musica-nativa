//go:build gio

package main

import (
	"fmt"
	"gioui.org/text"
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

func (u *ui) drawPlayerBar(g ctx, w, y int, p PlaybackState, cur song) {
	if w <= 0 {
		return
	}
	c := nativePlayerControlLayout(w, y)
	u.drawThemeChrome(g, c.Bar, u.playerTint(cur), true)
	if p.Path == "" {
		cur = song{Title: "Nada en reproducción", Artist: "Elige una canción"}
	}
	u.drawPlayerTrack(g, c, p, cur)
	u.drawPlayerTransport(g, c, p)
	u.drawPlayerTimeline(g, c, p)
	u.drawPlayerTools(g, c, p)
}

func (u *ui) drawPlayerTrack(g ctx, c nativePlayerLayout, p PlaybackState, cur song) {
	a := c.Artwork
	u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, 96, radiusLG)
	r := c.TrackCopy
	empty := cur.ID == "" || p.Path == ""
	if empty {
		r.Max.X = c.Track.Max.X
	}
	center := (r.Min.Y + r.Max.Y) / 2
	titleSize := typeTitle
	if !c.Wide && r.Dx() < 160 {
		titleSize = typeUI
	}
	u.text(g, r.Min.X, center-21, r.Dx(), 26, cur.Title, nativeTextStyle{Size: titleSize, Bold: true})
	u.caption(g, r.Min.X, center+5, r.Dx(), 22, cur.Artist, muted)
	if empty {
		return
	}
	fav := icons.ActionFavoriteBorder
	fill := ink{}
	if cur.Favorite {
		fav = icons.ActionFavorite
		fill = active
	}
	r = c.Favorite
	if u.button(g, "player-favorite", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), fav, "", fill, "Favorito") {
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
func (u *ui) drawPlayerTimeline(g ctx, c nativePlayerLayout, p PlaybackState) {
	p = nativeTimelineState(p)
	shown := p.PositionMs
	if p.DurationMs > 0 && u.seek.Dragging() {
		shown = int64(nativeSeekTarget(u.seek.Value, p.DurationMs))
	}
	r := c.Elapsed
	u.playbackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), clock(int(shown/1000)), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
	r = c.Duration
	u.playbackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), clock(int(p.DurationMs/1000)), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.Start})
	r = c.Seek
	if p.DurationMs <= 0 {
		u.seekPending = false
		u.seek.Value = 0
		cy := (r.Min.Y + r.Max.Y) / 2
		box(g, r.Min.X+6, cy-1, r.Dx()-12, 2, radiusPill, lineStrong())
		box(g, r.Min.X+4, cy-4, 8, 8, radiusPill, muted)
		return
	}
	u.playerSeek(g, r.Min.X, r.Min.Y, r.Dx(), p)
}

func (u *ui) drawPlayerTools(g ctx, c nativePlayerLayout, p PlaybackState) {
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
		r := c.ToolButtons[i]
		if u.button(g, t.id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), t.ic, "", t.fill, t.label) {
			u.shell.toggle(t.panel)
		}
	}
	if p.Volume > 0 {
		u.lastNonzeroVolume = p.Volume
	}
	// The mute control, slider and actual value read as a single control.
	vol := c.Volume
	box(g, vol.Min.X, vol.Min.Y, vol.Dx(), vol.Dy(), radiusPill, surfaceSunken())
	ic := icons.AVVolumeUp
	if p.Volume == 0 {
		ic = icons.AVVolumeOff
	}
	r := c.VolumeMute
	if u.button(g, "player-mute", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ic, "", ink{}, "Silenciar o activar sonido") {
		if p.Volume > 0 {
			u.control("volume", 0)
		} else {
			u.control("volume", max(1, u.lastNonzeroVolume))
		}
	}
	r = c.VolumeSlider
	u.slider(g, r.Min.X, r.Min.Y, r.Dx(), &u.volume, "volume", p.Volume, 100)
	r = c.VolumeValue
	u.playbackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), fmt.Sprintf("%d%%", p.Volume), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.Middle})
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
