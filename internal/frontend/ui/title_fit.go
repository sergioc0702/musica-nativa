package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/system"
	"gioui.org/text"
	"gioui.org/unit"
	"golang.org/x/image/math/fixed"

	visualid "musica-nativa/internal/frontend/themes/identity"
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
	style TextStyle
}

// Measure actual shaped line metrics and glyph extents, not a fixed
// character count or assumed line height. The same font and wrapping
// parameters are used by the renderer. Long titles may be ellipsized,
// but the final visible line must always fit.
func (u *State) nativeTitleFits(g Context, w, h int, value string, st TextStyle) (fits, complete bool) {
	if u.Material == nil || w <= 0 || h <= 0 {
		return false, false
	}
	width, height := Px(g, w), Px(g, h)
	f := u.nativeIdentityFont(font.Font{Typeface: u.Material.Face, Weight: font.Bold}, st.Size, true)
	u.Material.Shaper.LayoutString(text.Parameters{
		Font: f, PxPerEm: fixed.I(g.Sp(unit.Sp(st.Size))),
		MaxLines: st.Lines, Truncator: st.Truncator, MaxWidth: width, Locale: g.Locale,
	}, value)
	complete = true
	fits = true
	for glyph, ok := u.Material.Shaper.NextGlyph(); ok; glyph, ok = u.Material.Shaper.NextGlyph() {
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

func (u *State) nativeFitTitle(g Context, w, h int, value string, maxSize int) TextStyle {
	key := nativeTitleFitKey{value: value, identity: u.identity, width: w, height: h, maxSize: maxSize, metric: g.Metric, locale: g.Locale}
	for _, entry := range u.titleFitCache {
		if entry.key == key && entry.style.Size > 0 {
			return entry.style
		}
	}
	st := TextStyle{Bold: true, Lines: 2, Truncator: "…", Size: min(maxSize, 18)}
	// First try to show the full title, without shrinking past a normal
	// heading size. If it cannot fit, keep a readable ellipsis instead.
	found := false
	var truncated TextStyle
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

func (u *State) DrawFittedTitle(g Context, r image.Rectangle, value string, maxSize int, color Ink) {
	if r.Empty() || u.Material == nil {
		return
	}
	// A small inset protects glyph overhang and antialiasing at high DPI.
	r.Min.X += 1
	r.Max.X -= 2
	st := u.nativeFitTitle(g, r.Dx(), r.Dy(), value, maxSize)
	st.Color = color
	st.FixedSize = true
	u.Text(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), value, st)
}
