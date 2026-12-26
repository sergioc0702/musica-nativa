//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"math"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	brutalistagio "musica-nativa/internal/themes/brutalista/gio"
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
	c := geom.PlayerControlLayout(w, y)
	fill := u.playerTint(cur)
	if u.hasNativeScene() && !u.vaporwaveChrome {
		fill = surfaceRaised()
	}
	if u.vaporwaveChrome {
		fill = u.vaporwaveSkin.Deck
	}
	u.drawThemeChrome(g, c.Bar, fill, true)
	if p.Path == "" {
		cur = song{Title: "Nada en reproducción", Artist: "Elige una canción"}
	}
	u.drawPlayerTrack(g, c, p, cur)
	u.drawPlayerTransport(g, c, p)
	u.drawPlayerTimeline(g, c, p)
	u.drawPlayerTools(g, c, p)
}

func (u *ui) drawPlayerTrack(g ctx, c geom.PlayerLayout, p PlaybackState, cur song) {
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
	if (u.mixtapeChrome || u.vaporwaveChrome) && !c.Wide {
		u.drawNativeFittedTitle(g, image.Rect(r.Min.X, center-29, r.Max.X, center+10), cur.Title, 15, fg)
		u.caption(g, r.Min.X, center+11, r.Dx(), 20, cur.Artist, muted)
	} else {
		u.text(g, r.Min.X, center-21, r.Dx(), 26, cur.Title, nativeTextStyle{Size: titleSize, Bold: true})
		u.caption(g, r.Min.X, center+5, r.Dx(), 22, cur.Artist, muted)
	}
	if empty {
		return
	}
	fav := icons.Heart
	fill := ink{}
	if cur.Favorite {
		fav = icons.HeartFilled
		fill = active
	}
	r = c.Favorite
	if u.button(g, "player-favorite", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), fav, "", fill, "Favorito") {
		u.toggleNativeFavorite(cur.ID)
	}
}
func (u *ui) drawPlayerTransport(g ctx, c geom.PlayerLayout, p PlaybackState) {
	r := c.Transport
	if u.terminalChrome {
		// Ficha uses an unboxed status-bar transport.
	} else if u.mixtapeChrome {
		// Separate physical keys, no enclosing transport pill.
	} else if u.hasNativeScene() && !u.vaporwaveChrome {
		framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, bg, lineStrong())
	} else {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusPill, surfaceSunken())
	}
	mode := u.service.PlayMode()
	play := icons.PlayFilled
	if p.IsPlaying {
		play = icons.PauseFilled
	}
	repeat := icons.Repeat
	if mode.Repeat == RepeatOne {
		repeat = icons.Repeat1
	}
	controls := [5]struct {
		id, action, name string
		ic               []byte
		fill             ink
	}{
		{"player-shuffle", "shuffle", "Aleatorio", icons.Shuffle, ink{}},
		{"prev", "prev", "Anterior", icons.SkipBack, ink{}},
		{"toggle", "toggle", "Reproducir o pausar", play, coral},
		{"next", "next", "Siguiente", icons.SkipForward, ink{}},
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
		if u.mixtapeChrome {
			b.fill = u.mixtapeSkin.Paper
			if i == 2 || (i == 0 && mode.Shuffle) || (i == 4 && mode.Repeat != RepeatOff) {
				b.fill = u.mixtapeSkin.Key
			}
			box(g, r.Min.X, r.Max.Y-3, r.Dx(), 4, 4, blendTheme(bg, fg, 22))
		}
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
func (u *ui) drawPlayerTimeline(g ctx, c geom.PlayerLayout, p PlaybackState) {
	p = nativeTimelineState(p)
	shown := p.PositionMs
	if p.DurationMs > 0 && u.seek.Dragging() {
		shown = int64(nativeSeekTarget(u.seek.Value, p.DurationMs))
	}
	r := c.Elapsed
	if u.vaporwaveChrome {
		u.vaporwaveVHS(g, r, clock(int(shown/1000)), 20, muted, text.End)
	} else {
		u.playbackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), clock(int(shown/1000)), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
	}
	r = c.Duration
	if u.vaporwaveChrome {
		u.vaporwaveVHS(g, r, clock(int(p.DurationMs/1000)), 20, muted, text.Start)
	} else {
		u.playbackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), clock(int(p.DurationMs/1000)), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.Start})
	}
	r = c.Seek
	if p.DurationMs <= 0 {
		u.seekPending = false
		u.seek.Value = 0
		cy := (r.Min.Y + r.Max.Y) / 2
		if u.terminalChrome {
			nativeFichaDrawRuler(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0)
			return
		}
		if u.mixtapeChrome {
			nativeMixtapeTrack(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0)
			return
		}
		if u.hasNativeScene() && !u.vaporwaveChrome {
			nativeBrutalistaDrawTrack(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, true)
			return
		}
		box(g, r.Min.X+6, cy-1, r.Dx()-12, 2, radiusPill, lineStrong())
		box(g, r.Min.X+4, cy-4, 8, 8, radiusPill, muted)
		return
	}
	u.playerSeek(g, r.Min.X, r.Min.Y, r.Dx(), p)
}

func (u *ui) drawPlayerTools(g ctx, c geom.PlayerLayout, p PlaybackState) {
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
		{"player-lyrics", "Letras", icons.Captions, u.floatTone(floatLyrics), floatLyrics},
		{"player-queue", "Cola", icons.ListMusic, u.floatTone(floatQueue), floatQueue},
		{"player-eq", "Ecualizador", icons.SlidersHorizontal, eqFill, floatEQ},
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
	ic := icons.Volume2
	if p.Volume == 0 {
		ic = icons.VolumeX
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
		if u.terminalChrome {
			semantic.LabelOp("Posición de reproducción").Add(g.Ops)
			pointer.CursorPointer.Add(g.Ops)
			u.seek.Layout(g, layout.Horizontal, 0)
			nativeFichaDrawRuler(g, 0, 0, w, 34, u.seek.Value)
		} else if u.mixtapeChrome {
			semantic.LabelOp("Posición de reproducción").Add(g.Ops)
			u.seek.Layout(g, layout.Horizontal, 0)
			nativeMixtapeTrack(g, 0, 0, w, 34, u.seek.Value)
		} else if u.hasNativeScene() && !u.vaporwaveChrome {
			nativeBrutalistaSlider(g, w, 34, &u.seek, true, "Posición de reproducción")
		} else {
			s := material.Slider(u.th, &u.seek)
			s.Color = coral
			s.Layout(g)
		}
	})
}

// Keep Gio's actual Float input gesture (including seek-on-release); only its
// presentation changes. The track is bounded to at most 32 rectangles.
func nativeBrutalistaSlider(g ctx, w, h int, v *widget.Float, segmented bool, label string) {
	if w < 1 || h < 1 {
		return
	}
	semantic.LabelOp(label).Add(g.Ops)
	pointer.CursorPointer.Add(g.Ops)
	v.Layout(g, layout.Horizontal, 0)
	nativeBrutalistaDrawTrack(g, 0, 0, w, h, v.Value, segmented)
}
func nativeBrutalistaDrawTrack(g ctx, x, y, w, h int, value float32, segmented bool) {
	value = max(0, min(1, value))
	if segmented {
		cells, n := brutalistagio.Segments(w)
		at := float32(n) * value
		for i, r := range cells[:n] {
			c := lineStrong()
			if float32(i+1) <= at {
				c = coral
			} else if i == int(at) && value > 0 {
				c = blendTheme(coral, rgb(0x8edaad), 60)
			}
			box(g, x+r.Min.X, y+(h-8)/2, r.Dx(), 8, 0, c)
		}
		return
	}
	box(g, x, y+(h-5)/2, w, 5, 0, lineStrong())
	box(g, x, y+(h-5)/2, int(float32(w)*value), 5, 0, coral)
	thumb := min(w-8, max(0, int(float32(w)*value)-4))
	box(g, x+max(0, thumb), y+(h-12)/2, min(8, w), 12, 0, coral)
}
