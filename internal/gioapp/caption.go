//go:build !wails

package gioapp

import "math"

// COLORREF is 0x00BBGGRR, rather than the application's RGB literals.
func nativeColorRef(c ink) uint32 {
	return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
}

type nativeCaptionStyle struct {
	background, text uint32
	dark             bool
}

func nativeCaptionForTheme(t Theme) nativeCaptionStyle {
	_, surface, foreground, _, _ := nativeThemePalette(t)
	black, white := rgb(0x000000), rgb(0xffffff)
	dark := contrastRatio(white, surface) >= contrastRatio(black, surface)
	if contrastRatio(foreground, surface) < 4.5 {
		foreground = black
		if dark {
			foreground = white
		}
	}
	return nativeCaptionStyle{nativeColorRef(surface), nativeColorRef(foreground), dark}
}

// Values are cached by window handle and palette; no DWM calls during drawing.
type nativeWindowChrome struct {
	hwnd, appliedHWND uintptr
	applied           nativeCaptionStyle
}

func (c *nativeWindowChrome) update(p nativeCaptionStyle, apply func(uintptr, nativeCaptionStyle)) {
	if c.hwnd == 0 || (c.hwnd == c.appliedHWND && p == c.applied) {
		return
	}
	apply(c.hwnd, p)
	c.appliedHWND, c.applied = c.hwnd, p
}

func relativeLuminance(c ink) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func contrastRatio(a, b ink) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}
