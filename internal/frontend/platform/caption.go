// Package platform integrates native window chrome and system preferences.
package platform

import (
	"image/color"
	"math"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/frontend/palette"
)

// COLORREF is 0x00BBGGRR, rather than the application's RGB literals.
func nativeColorRef(c color.NRGBA) uint32 {
	return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
}

type nativeCaptionStyle struct {
	background, text uint32
	dark             bool
}

func nativeCaptionForTheme(t themes.Theme) nativeCaptionStyle {
	_, surface, foreground, _, _ := palette.ThemePalette(t)
	black, white := palette.RGB(0x000000), palette.RGB(0xffffff)
	dark := ContrastRatio(white, surface) >= ContrastRatio(black, surface)
	if ContrastRatio(foreground, surface) < 4.5 {
		foreground = black
		if dark {
			foreground = white
		}
	}
	return nativeCaptionStyle{nativeColorRef(surface), nativeColorRef(foreground), dark}
}

// Values are cached by window handle and palette; no DWM calls during drawing.
type WindowChrome struct {
	hwnd, appliedHWND uintptr
	applied           nativeCaptionStyle
}

func (c *WindowChrome) update(p nativeCaptionStyle, apply func(uintptr, nativeCaptionStyle)) {
	if c.hwnd == 0 || (c.hwnd == c.appliedHWND && p == c.applied) {
		return
	}
	apply(c.hwnd, p)
	c.appliedHWND, c.applied = c.hwnd, p
}

func relativeLuminance(c color.NRGBA) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func ContrastRatio(a, b color.NRGBA) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}
