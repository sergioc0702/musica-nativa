//go:build gio

package main

import (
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
	left := min(330, max(160, w/4))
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
func (u *ui) drawPlayerBar(g ctx, w, y int, p PlaybackState, cur song) {
	if w <= 0 {
		return
	}
	geo := nativePlayerGeometry(w)
	fill := u.playerTint(cur)
	box(g, 0, y, w, 94, 0, fill)
	divider(g, 0, y, w)
	if p.Path == "" {
		cur = song{Title: "Nada en reproducción", Artist: "Elige una canción"}
	}
	coverSize := 58
	u.art(g, 12, y+18, coverSize, cur)
	u.text(g, 82, y+14, geo.left-122, 32, cur.Title, nativeTextStyle{Size: typeTitle, Bold: true})
	u.caption(g, 82, y+46, geo.left-122, 24, cur.Artist, muted)
	if cur.ID != "" && p.Path != "" {
		fav := icons.ActionFavoriteBorder
		f := ink{}
		if cur.Favorite {
			fav = icons.ActionFavorite
			f = active
		}
		if u.button(g, "player-favorite", geo.left-38, y+28, 32, 32, fav, "", f, "Favorito") {
			u.toggleNativeFavorite(cur.ID)
		}
	}
	mode := u.service.PlayMode()
	play := icons.AVPlayArrow
	if p.IsPlaying {
		play = icons.AVPause
	}
	repeat := icons.AVRepeat
	if mode.Repeat == RepeatOne {
		repeat = icons.AVRepeatOne
	}
	controls := []struct {
		id string
		ic []byte
		f  ink
		sz int
	}{
		{"player-shuffle", icons.AVShuffle, ink{}, 34}, {"prev", icons.AVSkipPrevious, ink{}, 36}, {"toggle", play, coral, 46}, {"next", icons.AVSkipNext, ink{}, 36}, {"player-repeat", repeat, ink{}, 34},
	}
	if mode.Shuffle {
		controls[0].f = active
	}
	if mode.Repeat != RepeatOff {
		controls[4].f = active
	}
	total := 34 + 36 + 46 + 36 + 34 + 4*10
	x := geo.left + (geo.center-total)/2
	for _, b := range controls {
		if u.button(g, b.id, x, y+8+(46-b.sz)/2, b.sz, b.sz, b.ic, "", b.f) {
			switch b.id {
			case "player-shuffle":
				u.control("shuffle", 0)
			case "player-repeat":
				u.control("repeat", 0)
			default:
				if b.id == "toggle" && p.Path == "" && len(u.rows) > 0 {
					u.play(0)
				} else {
					u.control(b.id, 0)
				}
			}
		}
		x += b.sz + 10
	}
	shown := p.PositionMs
	if u.seek.Dragging() {
		shown = int64(nativeSeekTarget(u.seek.Value, p.DurationMs))
	}
	u.caption(g, geo.left+8, y+57, 45, 30, clock(int(shown/1000)), muted)
	u.caption(g, geo.left+geo.center-49, y+57, 46, 30, clock(int(p.DurationMs/1000)), muted)
	u.playerSeek(g, geo.left+54, y+55, geo.center-109, p)
	rx := w - geo.right + 7
	toolY := y + 10
	if u.button(g, "player-lyrics", rx, toolY, 32, 32, icons.AVSubtitles, "", u.floatTone(floatLyrics), "Letras") {
		u.shell.toggle(floatLyrics)
	}
	if u.button(g, "player-queue", rx+37, toolY, 32, 32, icons.AVQueueMusic, "", u.floatTone(floatQueue), "Cola") {
		u.shell.toggle(floatQueue)
	}
	eqFill := ink{}
	if p.EqualizerOn || u.shell.panels[floatEQ].open {
		eqFill = active
	}
	if u.button(g, "player-eq", rx+74, toolY, 32, 32, icons.AVEqualizer, "", eqFill, "Ecualizador") {
		u.shell.toggle(floatEQ)
	}
	if p.Volume > 0 {
		u.lastNonzeroVolume = p.Volume
	}
	vol := icons.AVVolumeUp
	if p.Volume == 0 {
		vol = icons.AVVolumeOff
	}
	if u.button(g, "player-mute", rx, y+55, 32, 28, vol, "", ink{}, "Silenciar o activar sonido") {
		if p.Volume > 0 {
			u.control("volume", 0)
		} else {
			u.control("volume", max(1, u.lastNonzeroVolume))
		}
	}
	u.slider(g, rx+38, y+52, max(1, geo.right-60), &u.volume, "volume", p.Volume, 100)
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
