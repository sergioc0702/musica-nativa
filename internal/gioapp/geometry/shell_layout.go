//go:build !wails

package geometry

import "image"

func ShellGeometry(w int, collapsed bool, rightMode int) (int, int) {
	left := min(232, w/6)
	if collapsed || w < 1130 {
		left = 64
	}
	right := 0
	if rightMode > 0 || (rightMode == 0 && w >= 1130) {
		right = min(350, w/4, w-left-500)
		if right < 220 {
			right = 0
		}
	}
	return left, right
}

func ClampFloating(r image.Rectangle, w, h int) image.Rectangle {
	aw, ah := max(1, w-16), max(1, h-16)
	rw := min(aw, max(min(340, aw), r.Dx()))
	rh := min(ah, max(min(260, ah), r.Dy()))
	x := max(8, min(w-8-rw, r.Min.X))
	y := max(8, min(h-8-rh, r.Min.Y))
	return image.Rect(x, y, x+rw, y+rh)
}
