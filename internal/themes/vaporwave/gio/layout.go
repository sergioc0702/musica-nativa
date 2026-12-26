//go:build !wails

package vaporwavegio

import (
	"fmt"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
)

type ShellLayout struct{ Header, Nav, Body, Content, Detail, Player image.Rectangle }

func ShellGeometry(w, h, rightMode int) ShellLayout {
	const top = 62
	const nav = 44
	bottom := max(top+nav, h-geom.PlayerHeightForWidth(w))
	right := 0
	if (rightMode > 0 && w >= 920) || (rightMode == 0 && w >= 1130) {
		right = min(292, w/4)
	}
	pad := 18
	if w < 1000 {
		pad = 12
	}
	q := ShellLayout{
		Header: image.Rect(0, 0, w, top), Nav: image.Rect(0, top, w, top+nav),
		Body: image.Rect(0, nav, w, bottom), Content: image.Rect(pad, top, w-right-pad, bottom-nav),
		Player: image.Rect(0, bottom, w, h)}
	if right > 0 {
		q.Detail = image.Rect(w-right+5, top+5, w-5, bottom-nav-5)
	}
	return q
}

type HeroLayout struct{ Card, Eyebrow, Title, Detail, Action, Counter, Status image.Rectangle }

func HeroGeometry(w int) HeroLayout {
	w = max(280, w)
	h := 218
	if w >= 1050 {
		h = 252
	}
	if w < 950 {
		h = 176
	}
	x := 15
	end := max(x+140, w*62/100)
	return HeroLayout{image.Rect(0, 0, w, h), image.Rect(x, 11, min(end, w-122), 36), image.Rect(x, 36, end, h-83),
		image.Rect(x, h-82, end, h-46), image.Rect(x, h-43, min(end, x+170), h-7), image.Rect(w-100, h-39, w-9, h-8), image.Rect(w-117, 9, w-9, 36)}
}

func TileGeometry(w int) geom.LibraryTileLayout {
	w = max(60, w)
	a := image.Rect(5, 17, w-5, w+7)
	return geom.LibraryTileLayout{Card: image.Rect(0, 0, w, w+73), Art: a, Title: image.Rect(3, w+12, w-3, w+47), Subtitle: image.Rect(3, w+47, w-3, w+68), Play: image.Rect(w-44, w-36, w-9, w-1)}
}

func Clock(ms int64) string {
	s := max(0, int(ms/1000))
	return fmt.Sprintf("0:%02d:%02d", s/60, s%60)
}
