//go:build gio

package gioapp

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

type nativeNowPlayingLayout struct{ Card, Heading, Artwork, Metadata, FileInfo image.Rectangle }

func nativeNowPlayingGeometry(r image.Rectangle) nativeNowPlayingLayout {
	x, end := r.Min.X+14, r.Max.X-14
	heading := image.Rect(x, r.Min.Y+8, end, r.Min.Y+42)
	size := min(320, end-x, max(72, r.Dy()-192))
	ax := x + (end-x-size)/2
	art := image.Rect(ax, heading.Max.Y+8, ax+size, heading.Max.Y+8+size)
	metadata := image.Rect(x, art.Max.Y+12, end, art.Max.Y+100)
	info := image.Rect(x, metadata.Max.Y+8, end, metadata.Max.Y+30)
	card := image.Rect(r.Min.X, r.Min.Y, r.Max.X, min(r.Max.Y, info.Max.Y+12))
	return nativeNowPlayingLayout{card, heading, art, metadata, info}
}

// These actions remain accessible through the cover, not permanent controls.
func nativeNowPlayingActionCells(r image.Rectangle, count int) [3]image.Rectangle {
	var cells [3]image.Rectangle
	count = max(1, min(count, len(cells)))
	const gap = 4
	h := min(34, max(1, (r.Dy()-12-(count-1)*gap)/count))
	y := r.Max.Y - 6 - count*h - (count-1)*gap
	for i := 0; i < count; i++ {
		top := y + i*(h+gap)
		cells[i] = image.Rect(r.Min.X+6, top, r.Max.X-6, top+h)
	}
	return cells
}
