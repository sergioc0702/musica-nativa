//go:build gio

package main

import "image"

type nativeSettingsRowLayout struct{ Card, Icon, Copy, Action image.Rectangle }

func nativeSettingsRowGeometry(w int) nativeSettingsRowLayout {
	actionW := min(138, max(92, w/4))
	return nativeSettingsRowLayout{
		Card:   image.Rect(0, 0, w, 64),
		Icon:   image.Rect(12, 14, 48, 50),
		Copy:   image.Rect(60, 6, w-actionW-24, 58),
		Action: image.Rect(w-actionW-12, 13, w-12, 51),
	}
}
func nativeThemeGridGeometry(w int) (cols, width int) {
	cols = 1
	if w >= 620 {
		cols = 2
	}
	if w >= 1100 {
		cols = 3
	}
	return cols, max(1, (w-spaceMD*(cols-1))/cols)
}

type nativeThemeCardLayout struct {
	Card, Preview, Copy image.Rectangle
	Actions             []image.Rectangle
}

func nativeThemeCardGeometry(w int, custom bool) nativeThemeCardLayout {
	n := 2
	if custom {
		n = 4
	}
	return nativeThemeCardLayout{
		Card:    image.Rect(0, 0, w, 228),
		Preview: image.Rect(10, 10, w-10, 122),
		Copy:    image.Rect(12, 126, w-12, 180),
		Actions: nativeActionCells(image.Rect(10, 184, w-10, 220), n, 6),
	}
}
