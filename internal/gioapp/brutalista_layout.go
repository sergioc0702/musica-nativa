//go:build !wails

package gioapp

import (
	"musica-nativa/internal/core"
	"time"
)

// A native theme design is not inferred from the palette. Only the active
// family's shape policy changes; layout and shared controls remain reusable.
func nativeUsesBrutalista(t Theme) bool { return t.Design == core.NativeBrutalistaDesign }
func nativeDesignRadius(design string, r int) int {
	if design == core.NativeBrutalistaDesign || design == core.NativeTerminalDesign {
		return 0
	}
	if design == core.NativeMixtapeDesign {
		return min(6, r)
	}
	return r
}

var nativeActiveDesign string

func nativeStyledRadius(r int) int { return nativeDesignRadius(nativeActiveDesign, r) }

const nativeBrutalistaFrameInterval = 42 * time.Millisecond
const nativeBrutalistaHomeInterval = 66 * time.Millisecond

func nativeBrutalistaMotionAllowed(design, visible, playing, scene, disabled bool) bool {
	return design && visible && playing && scene && !disabled
}
