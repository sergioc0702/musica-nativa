//go:build !wails

package mixtapegio

import (
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
)

func ChromeGeometry(w, h int, collapsed bool, rightMode int) geom.ChromeLayout {
	left := min(196, w/5)
	if collapsed || w < 1130 {
		left = 64
	}
	right := 0
	if rightMode > 0 || (rightMode == 0 && w >= 1130) {
		right = min(270, w/4, w-left-500)
		if right < 212 {
			right = 0
		}
	}
	bottom := h - geom.PlayerHeightForWidth(w)
	x, end := left+18, w-right-18
	c := geom.ChromeLayout{Sidebar: image.Rect(5, 5, left-5, bottom-5), Header: image.Rect(x, 0, end, 64), Content: image.Rect(x, 64, end, bottom), Player: image.Rect(0, bottom, w, h), LeftWidth: left, RightWidth: right}
	if right > 0 {
		c.NowPlaying = image.Rect(w-right+5, 5, w-5, bottom-5)
	}
	return c
}

type HeroLayout struct{ Card, Deck, Copy, Title, Detail, Action, Counter image.Rectangle }

func HeroGeometry(w int) HeroLayout {
	w = max(300, w)
	h := 224
	if w >= 850 {
		h = 264
	}
	if w < 580 {
		h = 190
	}
	split := w * 54 / 100
	x := split + 10
	end := w - 12
	return HeroLayout{image.Rect(0, 0, w, h), image.Rect(12, 25, split-8, h-12), image.Rect(x, 11, end, h-10),
		image.Rect(x, 40, end, h-96), image.Rect(x, h-96, end, h-62), image.Rect(x, h-56, min(end-55, x+136), h-22), image.Rect(min(end-50, x+145), h-52, end, h-22)}
}

func DetailsGeometry(r image.Rectangle) geom.NowPlayingLayout {
	n := geom.NowPlayingGeometry(r)
	s := min(n.Artwork.Dx(), 216, max(72, r.Dy()-208))
	delta := n.Artwork.Dx() - s
	n.Artwork = image.Rect(n.Artwork.Min.X+delta/2, n.Artwork.Min.Y, n.Artwork.Min.X+delta/2+s, n.Artwork.Min.Y+s)
	n.Metadata = n.Metadata.Add(image.Pt(0, -delta))
	n.FileInfo = n.FileInfo.Add(image.Pt(0, -delta))
	n.Card.Max.Y = min(n.Card.Max.Y, n.FileInfo.Max.Y+12)
	return n
}
