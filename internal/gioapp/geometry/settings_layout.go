//go:build !wails

package geometry

import "image"

type SettingsRowLayout struct{ Card, Icon, Copy, Action image.Rectangle }

const (
	SettingsHeaderHeight = 60
	SettingsRowHeight    = 60
)

func SettingsRowGeometry(w int) SettingsRowLayout {
	actionW := min(110, max(76, w/5))
	return SettingsRowLayout{
		Card:   image.Rect(0, 0, w, SettingsRowHeight),
		Icon:   image.Rect(5, 12, 41, 48),
		Copy:   image.Rect(53, 6, w-actionW-12, 54),
		Action: image.Rect(w-actionW-6, 11, w-6, 49),
	}
}

func SettingsBands(w int) [][]int {
	if w >= 880 {
		return [][]int{{0, 1}, {2, 3}, {4, 5}}
	}
	return [][]int{{0}, {1}, {2}, {3}, {4}, {5}}
}

func SettingsSectionGeometry(w, count, i int) image.Rectangle {
	gap := 12
	sectionW := (w - gap*(count-1)) / count
	x := i * (sectionW + gap)
	return image.Rect(x, 0, x+sectionW, 1)
}
func SettingsSectionHeight(rows int) int {
	return SettingsHeaderHeight + rows*SettingsRowHeight + 6
}
func ThemeGridGeometry(w int) (cols, width int) {
	cols = 1
	if w >= 620 {
		cols = 2
	}
	if w >= 1100 {
		cols = 3
	}
	return cols, max(1, (w-SpaceMD*(cols-1))/cols)
}

type ThemeCardLayout struct {
	Card, Preview, Copy image.Rectangle
	Actions             []image.Rectangle
}

func ThemeCardGeometry(w int, custom bool) ThemeCardLayout {
	n := 2
	if custom {
		n = 4
	}
	return ThemeCardLayout{
		Card:    image.Rect(0, 0, w, 228),
		Preview: image.Rect(10, 10, w-10, 122),
		Copy:    image.Rect(12, 126, w-12, 180),
		Actions: ActionCells(image.Rect(10, 184, w-10, 220), n, 6),
	}
}
