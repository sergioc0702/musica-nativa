//go:build gio

package gioapp

import "image"

type nativeSettingsRowLayout struct{ Card, Icon, Copy, Action image.Rectangle }

const (
	nativeSettingsHeaderHeight = 60
	nativeSettingsRowHeight    = 60
)

func nativeSettingsRowGeometry(w int) nativeSettingsRowLayout {
	actionW := min(110, max(76, w/5))
	return nativeSettingsRowLayout{
		Card:   image.Rect(0, 0, w, nativeSettingsRowHeight),
		Icon:   image.Rect(5, 12, 41, 48),
		Copy:   image.Rect(53, 6, w-actionW-12, 54),
		Action: image.Rect(w-actionW-6, 11, w-6, 49),
	}
}

func nativeSettingsBands(w int) [][]int {
	if w >= 880 {
		return [][]int{{0, 1}, {2, 3}, {4, 5}}
	}
	return [][]int{{0}, {1}, {2}, {3}, {4}, {5}}
}

func nativeSettingsSectionGeometry(w, count, i int) image.Rectangle {
	gap := 12
	sectionW := (w - gap*(count-1)) / count
	x := i * (sectionW + gap)
	return image.Rect(x, 0, x+sectionW, 1)
}
func nativeSettingsSectionHeight(rows int) int {
	return nativeSettingsHeaderHeight + rows*nativeSettingsRowHeight + 6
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
