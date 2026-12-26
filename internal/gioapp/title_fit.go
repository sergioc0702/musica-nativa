//go:build !wails

package gioapp

import (
	"gioui.org/font"
	"gioui.org/io/system"
	"gioui.org/text"
	"gioui.org/unit"
	"golang.org/x/image/math/fixed"
	"image"
	visualid "musica-nativa/internal/themes/identity"
)

type nativeTitleFitKey struct {
	value                  string
	identity               *visualid.Identity
	width, height, maxSize int
	metric                 unit.Metric
	locale                 system.Locale
}
type nativeTitleFitEntry struct {
	key   nativeTitleFitKey
	style nativeTextStyle
}

// Measure actual shaped line metrics and glyph extents, not a fixed
// character count or assumed line height. The same font and wrapping
// parameters are used by the renderer. Long titles may be ellipsized,
// but the final visible line must always fit.
func (u *ui) nativeTitleFits(g ctx, w, h int, value string, st nativeTextStyle) (fits, complete bool) {
	if u.th == nil || w <= 0 || h <= 0 {
		return false, false
	}
	width, height := px(g, w), px(g, h)
	f := u.nativeIdentityFont(font.Font{Typeface: u.th.Face, Weight: font.Bold}, st.Size, true)
	u.th.Shaper.LayoutString(text.Parameters{
		Font: f, PxPerEm: fixed.I(g.Sp(unit.Sp(st.Size))),
		MaxLines: st.Lines, Truncator: st.Truncator, MaxWidth: width, Locale: g.Locale,
	}, value)
	complete = true
	fits = true
	for glyph, ok := u.th.Shaper.NextGlyph(); ok; glyph, ok = u.th.Shaper.NextGlyph() {
		if glyph.Flags&text.FlagTruncator != 0 {
			complete = false
		}
		bottom := int(glyph.Y) + max(glyph.Descent.Ceil(), glyph.Bounds.Max.Y.Ceil())
		right := (glyph.X + max(glyph.Advance, glyph.Bounds.Max.X)).Ceil()
		if bottom > height-1 || right > width {
			fits = false
		}
	}
	return fits, complete
}

func (u *ui) nativeFitTitle(g ctx, w, h int, value string, maxSize int) nativeTextStyle {
	key := nativeTitleFitKey{value: value, identity: u.identity, width: w, height: h, maxSize: maxSize, metric: g.Metric, locale: g.Locale}
	for _, entry := range u.titleFitCache {
		if entry.key == key && entry.style.Size > 0 {
			return entry.style
		}
	}
	st := nativeTextStyle{Bold: true, Lines: 2, Truncator: "…", Size: min(maxSize, 18)}
	// First try to show the full title, without shrinking past a normal
	// heading size. If it cannot fit, keep a readable ellipsis instead.
	found := false
	var truncated nativeTextStyle
	for size := maxSize; size >= min(maxSize, 18); size-- {
		st.Size = size
		fits, complete := u.nativeTitleFits(g, w, h, value, st)
		if fits {
			truncated = st
			if complete {
				found = true
				break
			}
		}
	}
	if !found && truncated.Size > 0 {
		st = truncated
		found = true
	}
	// Very short cards may have space for just one safely rendered line.
	if !found {
		st.Lines = 1
		for size := min(maxSize, 18); size >= 12; size-- {
			st.Size = size
			if fits, _ := u.nativeTitleFits(g, w, h, value, st); fits {
				break
			}
		}
	}
	u.titleFitCache[1] = u.titleFitCache[0]
	u.titleFitCache[0] = nativeTitleFitEntry{key, st}
	return st
}

func (u *ui) drawNativeFittedTitle(g ctx, r image.Rectangle, value string, maxSize int, color ink) {
	if r.Empty() || u.th == nil {
		return
	}
	// A small inset protects glyph overhang and antialiasing at high DPI.
	r.Min.X += 1
	r.Max.X -= 2
	st := u.nativeFitTitle(g, r.Dx(), r.Dy(), value, maxSize)
	st.Color = color
	st.FixedSize = true
	u.text(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), value, st)
}
