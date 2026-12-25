//go:build gio

package main

import "image"

// Chrome geometry is the single source of truth for the four surrounding
// components. The coordinates of existing content pages remain unchanged.
const nativePlayerHeight = 94

type nativeChromeLayout struct {
	Sidebar, Header, Content, NowPlaying, Player image.Rectangle
	LeftWidth, RightWidth                        int
}

func nativeChromeGeometry(w, h int, collapsed bool, rightMode int) nativeChromeLayout {
	left, right := nativeShellGeometry(w, collapsed, rightMode)
	bottom := h - nativePlayerHeightForWidth(w)
	x, end := left+22, w-right-22
	c := nativeChromeLayout{
		Sidebar:   image.Rect(8, 8, left-8, bottom-8),
		Header:    image.Rect(x, 0, end, 64),
		Content:   image.Rect(x, 64, end, bottom),
		Player:    image.Rect(0, bottom, w, h),
		LeftWidth: left, RightWidth: right,
	}
	if right > 0 {
		c.NowPlaying = image.Rect(w-right+8, 8, w-8, bottom-8)
	}
	return c
}

type nativeHeaderLayout struct{ Search, Import, Toggle, Clear image.Rectangle }

func nativeHeaderGeometry(r image.Rectangle) nativeHeaderLayout {
	y := r.Min.Y + 14
	toggle := image.Rect(r.Max.X-42, y, r.Max.X, y+42)
	add := image.Rect(toggle.Min.X-12-154, y, toggle.Min.X-12, y+42)
	search := image.Rect(r.Min.X, y, add.Min.X-12, y+42)
	clear := image.Rect(search.Max.X-58, y+6, search.Max.X-6, y+36)
	return nativeHeaderLayout{search, add, toggle, clear}
}

type nativeNowPlayingLayout struct{ Heading, Artwork, Metadata, FileInfo, Actions, Hint image.Rectangle }

func nativeNowPlayingGeometry(r image.Rectangle) nativeNowPlayingLayout {
	x, end := r.Min.X+14, r.Max.X-14
	heading := image.Rect(x, r.Min.Y+8, end, r.Min.Y+42)
	size := min(240, end-x-6, max(72, r.Dy()-242))
	ax := x + (end-x-size)/2
	art := image.Rect(ax, heading.Max.Y+8, ax+size, heading.Max.Y+8+size)
	metadata := image.Rect(x, art.Max.Y+8, end, art.Max.Y+96)
	info := image.Rect(x, metadata.Max.Y+4, end, metadata.Max.Y+24)
	actions := image.Rect(x, info.Max.Y+6, end, info.Max.Y+42)
	hint := image.Rect(x, actions.Max.Y+1, end, actions.Max.Y+19)
	return nativeNowPlayingLayout{heading, art, metadata, info, actions, hint}
}
func nativeNowPlayingActionCells(r image.Rectangle, count int) [3]image.Rectangle {
	var cells [3]image.Rectangle
	count = max(1, min(count, len(cells)))
	const gap = 8
	w := min(40, max(1, (r.Dx()-(count-1)*gap)/count))
	start := r.Min.X + (r.Dx()-(count*w+(count-1)*gap))/2
	for i := 0; i < count; i++ {
		x := start + i*(w+gap)
		cells[i] = image.Rect(x, r.Min.Y, x+w, r.Max.Y)
	}
	return cells
}
