//go:build gio

package gioapp

import (
	"fmt"
	"gioui.org/text"
	"image"
)

func (u *ui) drawTerminalAside(g ctx, r image.Rectangle, p PlaybackState, cur song) {
	if r.Dx() < 190 || r.Dy() < 180 {
		return
	}
	framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, panel, lineStrong())
	x, w := r.Min.X+12, r.Dx()-24
	y := r.Min.Y + 8
	u.text(g, x, y, w, 25, "track_info", nativeTextStyle{Size: typeTitle, Color: coral, Bold: true})
	y += 31
	title := cur.Title
	if p.Path == "" || p.Path != cur.Path {
		cur = song{}
		title = "Sin reproducción"
	}
	u.drawNativeFittedTitle(g, image.Rect(x, y, x+w, y+56), title, 23, fg)
	y += 58
	if cur.ID != "" {
		u.text(g, x, y, w, 25, cur.Artist, nativeTextStyle{Size: typeUI, Color: fg})
		y += 25
		u.text(g, x, y, w, 36, cur.Album, nativeTextStyle{Size: typeUI, Color: muted, Lines: 2})
		y += 40
		u.caption(g, x, y, w, 23, nativeNowPlayingFileInfo(cur), muted)
		y += 29
	}
	divider(g, x, y, w)
	y += 8
	u.text(g, x, y, w, 24, "queue --next", nativeTextStyle{Size: typeUI, Color: coral, Bold: true})
	y += 28
	start := u.currentQueueIndex + 1
	if p.Path == "" || u.currentQueueIndex < 0 {
		start = len(u.queue)
	}
	n := min(5, max(0, len(u.queue)-start))
	if n == 0 {
		u.caption(g, x, y, w, 24, "No hay más canciones", muted)
		y += 28
	}
	for i := 0; i < n && y+43 < r.Max.Y-55; i++ {
		t := u.queue[start+i]
		u.caption(g, x, y, 28, 20, fmt.Sprintf("%02d", start+i+1), coral)
		u.text(g, x+32, y, w-32, 21, t.Title, nativeTextStyle{Size: typeCaption, Color: fg, Bold: true})
		u.playbackAlignedText(g, x+32, y+20, w-32, 20, t.Artist, nativeTextStyle{Size: typeCaption, Color: muted, Align: text.Start})
		y += 44
	}
	if r.Max.Y-y >= 70 {
		u.drawTerminalLog(g, image.Rect(x, y+8, x+w, r.Max.Y-12))
	}
}
