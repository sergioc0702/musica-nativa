//go:build gio

package main

import (
	"fmt"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
)

func (u *ui) drawNativeNowPlaying(g ctx, r image.Rectangle, p PlaybackState, cur song, at int) {
	box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusXL, panel)
	n := nativeNowPlayingGeometry(r)
	status := "En espera"
	if p.Path != "" {
		status = "En pausa"
		if p.IsPlaying {
			status = "Reproduciendo"
		}
	}
	h := n.Heading
	u.text(g, h.Min.X, h.Min.Y, h.Dx()-20, h.Dy(), status, nativeTextStyle{Size: typeTitle, Bold: true})
	dot := muted
	if p.IsPlaying {
		dot = coral
	}
	box(g, h.Max.X-10, h.Min.Y+(h.Dy()-8)/2, 8, 8, radiusPill, dot)
	a := n.Artwork
	if cur.ID != "" {
		u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, nativeNowPlayingBucket(px(g, a.Dx())), radiusXL)
	} else {
		box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), radiusXL, surfaceRaised())
		icon(g, a.Min.X+(a.Dx()-44)/2, a.Min.Y+(a.Dy()-44)/2, 44, icons.AVMusicVideo, muted)
	}
	m := n.Metadata
	title, artist := cur.Title, cur.Artist
	if cur.ID == "" {
		title = "Nada en reproducción"
		artist = "Elige una canción"
	}
	u.text(g, m.Min.X, m.Min.Y, m.Dx(), 26, title, nativeTextStyle{Size: typeSubheading, Bold: true})
	u.caption(g, m.Min.X, m.Min.Y+25, m.Dx(), 20, artist, muted)
	u.caption(g, m.Min.X, m.Min.Y+44, m.Dx(), 18, cur.Album, muted)
	act := n.Actions
	if cur.ID != "" {
		groupWidth := 126
		if act.Dx() >= 171 {
			groupWidth = 170
		}
		u.trackActions(g, act.Min.X+(act.Dx()-groupWidth)/2, act.Min.Y, act.Dx(), cur)
	}
	up := n.Upcoming
	if up.Dy() >= 30 {
		divider(g, up.Min.X, up.Min.Y, up.Dx())
		next := max(0, at+1)
		u.cardTitle(g, up.Min.X, up.Min.Y+5, up.Dx()-42, 26, "A continuación")
		if len(u.queue) > next {
			u.caption(g, up.Max.X-38, up.Min.Y+5, 38, 26, fmt.Sprint(len(u.queue)-next), muted)
		}
		if len(u.queue) <= next && up.Dy() >= 52 {
			u.caption(g, up.Min.X, up.Min.Y+34, up.Dx(), 20, "No hay más canciones", muted)
		}
		for i := 0; i < 3 && next+i < len(u.queue); i++ {
			y := up.Min.Y + 34 + i*48
			if y+42 > up.Max.Y {
				break
			}
			t := u.queue[next+i]
			u.art(g, up.Min.X, y+3, 36, t)
			u.text(g, up.Min.X+46, y, up.Dx()-48, 23, t.Title, nativeTextStyle{Size: typeUI, Bold: true})
			u.caption(g, up.Min.X+46, y+23, up.Dx()-48, 18, t.Artist, muted)
		}
	}
	f := n.Footer
	half := (f.Dx() - 8) / 2
	if cur.ID != "" && u.button(g, "lyrics", f.Min.X, f.Min.Y, half, f.Dy(), icons.AVSubtitles, "Letras", line) {
		u.openLyrics(cur.ID)
	}
	if u.button(g, "queue", f.Min.X+half+8, f.Min.Y, f.Dx()-half-8, f.Dy(), icons.AVQueueMusic, "Cola", line) {
		u.navigate("Cola")
	}
}
