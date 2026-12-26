//go:build gio

package gioapp

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	"strings"
)

// Shared visual system for the Gio edition. Sizes are in sp, the rest in dp
// unless stated otherwise. Screen code should prefer these tokens over magic
// numbers so spacing, radii and type stay consistent across pages.
const (
	spaceXXS = 2
	spaceXS  = 4
	spaceSM  = geom.SpaceSM
	spaceMD  = geom.SpaceMD
	spaceLG  = geom.SpaceLG
	spaceXL  = 20
	space2XL = 24
	space3XL = 32
	space4XL = 40

	radiusXS   = 4
	radiusSM   = 6
	radiusMD   = 8
	radiusLG   = 12
	radiusXL   = 16
	radiusPill = 999

	controlSM = 32
	controlMD = 38
	controlLG = 42

	iconSM = 16
	iconMD = 20
	iconLG = 24

	typeMicro      = 12
	typeCaption    = 13
	typeUI         = 14
	typeBody       = 15
	typeTitle      = 17
	typeSubheading = 19
	typeSection    = 22
	typePageTitle  = 30
	typeDisplay    = 40
)

// withAlpha returns c with a different opacity, leaving its RGB untouched.
func withAlpha(c ink, a uint8) ink {
	c.A = a
	return c
}

// AccentForeground picks a dark or light ink that stays legible on top of an
// accent color, so custom themes with dark accents keep working.
func colorLuma(c ink) int {
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B) + 500) / 1000
}

func onAccent(c ink) ink {
	if colorLuma(c) >= 128 {
		return blendTheme(rgb(0), c, 10)
	}
	return blendTheme(rgb(0xffffff), c, 6)
}

// Derived palette colors. They are computed from the active theme globals on
// every call so custom themes and the built-in ones are reflected at once.
func surfaceRaised() ink { return blendTheme(panel, fg, 5) }
func surfaceHover() ink  { return blendTheme(panel, fg, 9) }
func surfaceSunken() ink { return blendTheme(bg, panel, 55) }
func lineStrong() ink    { return blendTheme(panel, fg, 18) }
func accentBorder() ink  { return blendTheme(panel, coral, 45) }
func accentOn() ink      { return onAccent(coral) }

// framedBox fills a rounded rectangle and optionally paints an inner border.
// It uses two filled shapes instead of a stroked path so small radii and
// fractional DPI scaling stay crisp.
func framedBox(g ctx, x, y, w, h, r, borderW int, fill, border ink) {
	if w <= 0 || h <= 0 {
		return
	}
	if borderW > 0 && border.A > 0 && w > 2*borderW && h > 2*borderW {
		box(g, x, y, w, h, r, border)
		if fill.A > 0 {
			box(g, x+borderW, y+borderW, w-2*borderW, h-2*borderW, max(0, r-borderW), fill)
		}
		return
	}
	if fill.A > 0 {
		box(g, x, y, w, h, r, fill)
	}
}

// strokeBox draws only the rounded outline of a rectangle inside its bounds.
func strokeBox(g ctx, x, y, w, h, r, width int, c ink) {
	if w <= 0 || h <= 0 || width <= 0 || c.A == 0 {
		return
	}
	r = nativeCornerRadius(w, h, nativeStyledRadius(r))
	rr := clip.RRect{
		Rect: image.Rect(px(g, x), px(g, y), px(g, x+w), px(g, y+h)),
		NW:   px(g, r), NE: px(g, r), SE: px(g, r), SW: px(g, r),
	}
	defer clip.Stroke{Path: rr.Path(g.Ops), Width: float32(px(g, width))}.Op().Push(g.Ops).Pop()
	paint.Fill(g.Ops, c)
}

// card is the quiet container used for grouped content. cardRaised adds the
// subtle depth reserved for feature cards such as album tiles or dialogs.
func card(g ctx, x, y, w, h, r int, fill ink) {
	framedBox(g, x, y, w, h, r, 1, fill, line)
}

func cardRaised(g ctx, x, y, w, h, r int, fill ink) {
	if w <= 0 || h <= 0 {
		return
	}
	box(g, x, y+2, w, h, r, withAlpha(rgb(0), 64))
	framedBox(g, x, y, w, h, r, 1, fill, lineStrong())
}

func divider(g ctx, x, y, w int) {
	box(g, x, y, max(1, w), 1, 0, line)
}

// nativeTextStyle describes a piece of text. Zero values fall back to a
// single line in the current foreground color, truncated with an ellipsis.
type nativeTextStyle struct {
	Size       int
	Color      ink
	Bold       bool
	Lines      int
	Align      text.Alignment
	LineHeight unit.Sp
	Truncator  string
	Top        bool
	FixedSize  bool // title fitting already measured this font size
}

func (u *ui) text(g ctx, x, y, w, h int, s string, st nativeTextStyle) {
	if s == "" || w <= 0 || h <= 0 || st.Size <= 0 || u.th == nil {
		return
	}
	if (u.mixtapeChrome || u.vaporwaveChrome) && !st.FixedSize && h >= 22 && st.Lines <= 1 && st.Size >= typeCaption && st.Size <= typeBody {
		st.Size++
	}
	if st.Color.A == 0 {
		st.Color = fg
	}
	lines := st.Lines
	if lines <= 0 {
		lines = 1
	}
	truncator := st.Truncator
	if truncator == "" {
		truncator = "…"
	}
	area(g, x, y, w, h, func(g ctx) {
		l := material.Label(u.th, unit.Sp(st.Size), s)
		l.Color = st.Color
		l.MaxLines = lines
		l.Truncator = truncator
		l.Alignment = st.Align
		l.LineHeight = st.LineHeight
		if st.Bold {
			l.Font.Weight = font.Bold
		}
		l.Font = u.nativeIdentityFont(l.Font, st.Size, st.Bold)
		direction := layout.W
		if st.Top {
			direction = layout.NW
		}
		direction.Layout(g, func(g ctx) dim {
			g.Constraints.Min.Y = 0
			return l.Layout(g)
		})
	})
}

func (u *ui) pageTitle(g ctx, x, y, w, h int, s string) {
	if u.mixtapeChrome {
		u.text(g, x, y, w, h, s, nativeTextStyle{Size: 30, Color: fg, Bold: true})
		return
	}
	if u.terminalChrome {
		u.text(g, x, y, w, h, "> "+s, nativeTextStyle{Size: typePageTitle, Color: coral, Bold: true})
		return
	}
	if u.brutalistaChrome {
		u.text(g, x, y, w, h, strings.ToUpper(s), nativeTextStyle{Size: typePageTitle + 3, Color: fg, Bold: true})
		return
	}
	u.text(g, x, y, w, h, s, nativeTextStyle{Size: typePageTitle, Color: fg, Bold: true})
}

func (u *ui) sectionTitle(g ctx, x, y, w, h int, s string) {
	if u.terminalChrome {
		u.text(g, x, y, w, h-2, "// "+s, nativeTextStyle{Size: typeTitle, Color: fg, Bold: true})
		box(g, x, y+h-1, w, 1, 0, lineStrong())
		return
	}
	if u.brutalistaChrome {
		u.text(g, x, y+1, w, h-3, strings.ToUpper(s), nativeTextStyle{Size: typeTitle + 1, Color: fg, Bold: true})
		box(g, x, y+h-2, w, 1, 0, lineStrong())
		return
	}
	u.text(g, x, y, w, h, s, nativeTextStyle{Size: typeSection, Color: fg, Bold: true})
}

func (u *ui) cardTitle(g ctx, x, y, w, h int, s string) {
	u.text(g, x, y, w, h, s, nativeTextStyle{Size: typeTitle, Color: fg, Bold: true})
}

func (u *ui) caption(g ctx, x, y, w, h int, s string, c ink) {
	u.text(g, x, y, w, h, s, nativeTextStyle{Size: typeCaption, Color: c})
}

// emptyState is the shared first-run or no-results block. Callers place their
// own action buttons below it.
func (u *ui) emptyState(g ctx, x, y, w int, title, detail string) {
	if w <= 0 {
		return
	}
	box(g, x, y, w, 78, radiusLG, panel)
	if w < 150 {
		u.cardTitle(g, x+8, y+4, w-16, 32, title)
		u.text(g, x+8, y+36, w-16, 35, detail, nativeTextStyle{Size: typeCaption, Color: muted, Lines: 2})
		return
	}
	box(g, x+12, y+19, 40, 40, radiusMD, blendTheme(panel, coral, 12))
	icon(g, x+20, y+27, 24, icons.Library, coral)
	u.cardTitle(g, x+64, y+5, w-76, 32, title)
	u.text(g, x+64, y+35, w-76, 35, detail, nativeTextStyle{Size: typeCaption, Color: muted, Lines: 2})
}

// inputField draws a themed single- or multi-line editor with a focus ring.
// Callers own the widget.Editor and its SingleLine configuration.
func (u *ui) inputField(g ctx, x, y, w, h, padX int, e *widget.Editor, hint string, textSize int) {
	if w <= 0 || h <= 0 || e == nil {
		return
	}
	if textSize <= 0 {
		textSize = typeBody
	}
	if u.mixtapeChrome && h >= 32 && textSize >= typeCaption && textSize <= typeBody {
		textSize++
	}
	focused := g.Focused(e)
	fill := surfaceRaised()
	border := lineStrong()
	if focused {
		fill = blendTheme(surfaceRaised(), coral, 4)
		border = accentBorder()
	}
	framedBox(g, x, y, w, h, radiusMD, 1, fill, border)
	if focused {
		strokeBox(g, x+1, y+1, w-2, h-2, radiusMD-1, 1, withAlpha(coral, 130))
	}
	padX = max(0, min(padX, w/2-1))
	padY := 0
	if !e.SingleLine && h > 48 {
		padY = 8
	}
	area(g, x+padX, y+padY, w-2*padX, max(1, h-2*padY), func(g ctx) {
		if u.th == nil {
			return
		}
		ed := material.Editor(u.th, e, hint)
		ed.Color = fg
		ed.HintColor = muted
		ed.SelectionColor = withAlpha(coral, 110)
		ed.TextSize = unit.Sp(textSize)
		if !e.SingleLine {
			// Multiline editors occupy their full input surface, starting at the
			// top rather than vertically centering a short draft.
			ed.Layout(g)
			return
		}
		layout.W.Layout(g, func(g ctx) dim {
			g.Constraints.Min.Y = 0
			return ed.Layout(g)
		})
	})
}

// nativeButtonTone holds the colors and shape for a button in each pointer
// state. The existing screens pass legacy fill hints (coral, line, active or
// clear); translating them here keeps every button consistent.
type nativeButtonTone struct {
	rest, hover, pressed ink
	fg                   ink
	border               ink
	borderW              int
	radius               int
	primary, active      bool
}

func buttonTone(fill ink, w, h int) nativeButtonTone {
	radius := radiusMD
	if w == h && w <= controlLG+6 {
		radius = radiusPill
	}
	switch fill {
	case coral:
		return nativeButtonTone{
			rest: coral, hover: blendTheme(coral, fg, 10), pressed: blendTheme(coral, bg, 12),
			fg: accentOn(), radius: radius, primary: true,
		}
	case active:
		return nativeButtonTone{
			rest: active, hover: blendTheme(active, coral, 9), pressed: blendTheme(active, bg, 12),
			fg: fg, border: accentBorder(), borderW: 1, radius: radius, active: true,
		}
	case line:
		return nativeButtonTone{
			rest: surfaceRaised(), hover: surfaceHover(), pressed: blendTheme(surfaceRaised(), bg, 10),
			fg: fg, border: lineStrong(), borderW: 1, radius: radius,
		}
	}
	if fill.A == 0 {
		return nativeButtonTone{
			rest: ink{}, hover: withAlpha(fg, 16), pressed: withAlpha(fg, 26),
			fg: fg, radius: radius,
		}
	}
	return nativeButtonTone{
		rest: fill, hover: blendTheme(fill, fg, 10), pressed: blendTheme(fill, bg, 12),
		fg: fg, radius: radius,
	}
}

func (t nativeButtonTone) focusRing() ink {
	if t.primary {
		return withAlpha(onAccent(coral), 235)
	}
	return withAlpha(coral, 235)
}
