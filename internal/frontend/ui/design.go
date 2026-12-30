package ui

import (
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/colorutil"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
)

// Shared visual system for the Gio edition. Sizes are in sp, the rest in dp
// unless stated otherwise. Screen code should prefer these tokens over magic
// numbers so spacing, radii and type stay consistent across pages.
const (
	spaceXXS = 2
	spaceXS  = 4
	spaceSM  = geom.SpaceSM
	SpaceMD  = geom.SpaceMD
	SpaceLG  = geom.SpaceLG
	SpaceXL  = 20
	space2XL = 24
	space3XL = 32
	space4XL = 40

	RadiusXS   = 4
	RadiusSM   = 6
	RadiusMD   = 8
	RadiusLG   = 12
	RadiusXL   = 16
	RadiusPill = 999

	controlSM = 32
	controlMD = 38
	controlLG = 42

	iconSM = 16
	IconMD = 20
	iconLG = 24

	TypeMicro      = 12
	TypeCaption    = 13
	TypeUI         = 14
	TypeBody       = 15
	TypeTitle      = 17
	TypeSubheading = 19
	TypeSection    = 22
	TypePageTitle  = 30
	TypeDisplay    = 40
)

// WithAlpha returns c with a different opacity, leaving its RGB untouched.
func WithAlpha(c Ink, a uint8) Ink {
	c.A = a
	return c
}

func OnAccent(c Ink) Ink {
	return colorutil.OnAccent(c)
}

// Derived palette colors. They are computed from the active theme globals on
// every call so custom themes and the built-in ones are reflected at once.
func SurfaceRaised() Ink { return palette.BlendTheme(Panel, Foreground, 5) }

func surfaceHover() Ink { return palette.BlendTheme(Panel, Foreground, 9) }

func SurfaceSunken() Ink { return palette.BlendTheme(Background, Panel, 55) }

func LineStrong() Ink { return palette.BlendTheme(Panel, Foreground, 18) }

func AccentBorder() Ink { return palette.BlendTheme(Panel, Coral, 45) }

func AccentOn() Ink { return OnAccent(Coral) }

// FramedBox fills a rounded rectangle and optionally paints an inner border.
// It uses two filled shapes instead of a stroked path so small radii and
// fractional DPI scaling stay crisp.
func FramedBox(g Context, x, y, w, h, r, borderW int, fill, border Ink) {
	if w <= 0 || h <= 0 {
		return
	}
	if borderW > 0 && border.A > 0 && w > 2*borderW && h > 2*borderW {
		Box(g, x, y, w, h, r, border)
		if fill.A > 0 {
			Box(g, x+borderW, y+borderW, w-2*borderW, h-2*borderW, max(0, r-borderW), fill)
		}
		return
	}
	if fill.A > 0 {
		Box(g, x, y, w, h, r, fill)
	}
}

// StrokeBox draws only the rounded outline of a rectangle inside its bounds.
func StrokeBox(g Context, x, y, w, h, r, width int, c Ink) {
	if w <= 0 || h <= 0 || width <= 0 || c.A == 0 {
		return
	}
	r = CornerRadius(w, h, nativeStyledRadius(r))
	rr := clip.RRect{
		Rect: image.Rect(Px(g, x), Px(g, y), Px(g, x+w), Px(g, y+h)),
		NW:   Px(g, r), NE: Px(g, r), SE: Px(g, r), SW: Px(g, r),
	}
	defer clip.Stroke{Path: rr.Path(g.Ops), Width: float32(Px(g, width))}.Op().Push(g.Ops).Pop()
	paint.Fill(g.Ops, c)
}

// Card is the quiet container used for grouped content. CardRaised adds the
// subtle depth reserved for feature cards such as album tiles or dialogs.
func Card(g Context, x, y, w, h, r int, fill Ink) {
	FramedBox(g, x, y, w, h, r, 1, fill, Line)
}

func CardRaised(g Context, x, y, w, h, r int, fill Ink) {
	if w <= 0 || h <= 0 {
		return
	}
	Box(g, x, y+2, w, h, r, WithAlpha(palette.RGB(0), 64))
	FramedBox(g, x, y, w, h, r, 1, fill, LineStrong())
}

func Divider(g Context, x, y, w int) {
	Box(g, x, y, max(1, w), 1, 0, Line)
}

// TextStyle describes a piece of text. Zero values fall back to a
// single line in the current foreground color, truncated with an ellipsis.
type TextStyle struct {
	Size       int
	Color      Ink
	Bold       bool
	Lines      int
	Align      text.Alignment
	LineHeight unit.Sp
	Truncator  string
	Top        bool
	FixedSize  bool // title fitting already measured this font size
}

func (u *State) Text(g Context, x, y, w, h int, s string, st TextStyle) {
	if s == "" || w <= 0 || h <= 0 || st.Size <= 0 || u.Material == nil {
		return
	}
	if (u.MixtapeChrome || u.VaporwaveChrome) && !st.FixedSize && h >= 22 && st.Lines <= 1 && st.Size >= TypeCaption && st.Size <= TypeBody {
		st.Size++
	}
	if st.Color.A == 0 {
		st.Color = Foreground
	}
	lines := st.Lines
	if lines <= 0 {
		lines = 1
	}
	truncator := st.Truncator
	if truncator == "" {
		truncator = "…"
	}
	Area(g, x, y, w, h, func(g Context) {
		l := material.Label(u.Material, unit.Sp(st.Size), s)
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
		direction.Layout(g, func(g Context) Dimensions {
			g.Constraints.Min.Y = 0
			return l.Layout(g)
		})
	})
}

func (u *State) PageTitle(g Context, x, y, w, h int, s string) {
	if u.MixtapeChrome {
		u.Text(g, x, y, w, h, s, TextStyle{Size: 30, Color: Foreground, Bold: true})
		return
	}
	if u.TerminalChrome {
		u.Text(g, x, y, w, h, "> "+s, TextStyle{Size: TypePageTitle, Color: Coral, Bold: true})
		return
	}
	if u.BrutalistaChrome {
		u.Text(g, x, y, w, h, strings.ToUpper(s), TextStyle{Size: TypePageTitle + 3, Color: Foreground, Bold: true})
		return
	}
	u.Text(g, x, y, w, h, s, TextStyle{Size: TypePageTitle, Color: Foreground, Bold: true})
}

func (u *State) SectionTitle(g Context, x, y, w, h int, s string) {
	if u.TerminalChrome {
		u.Text(g, x, y, w, h-2, "// "+s, TextStyle{Size: TypeTitle, Color: Foreground, Bold: true})
		Box(g, x, y+h-1, w, 1, 0, LineStrong())
		return
	}
	if u.BrutalistaChrome {
		u.Text(g, x, y+1, w, h-3, strings.ToUpper(s), TextStyle{Size: TypeTitle + 1, Color: Foreground, Bold: true})
		Box(g, x, y+h-2, w, 1, 0, LineStrong())
		return
	}
	u.Text(g, x, y, w, h, s, TextStyle{Size: TypeSection, Color: Foreground, Bold: true})
}

func (u *State) CardTitle(g Context, x, y, w, h int, s string) {
	u.Text(g, x, y, w, h, s, TextStyle{Size: TypeTitle, Color: Foreground, Bold: true})
}

func (u *State) Caption(g Context, x, y, w, h int, s string, c Ink) {
	u.Text(g, x, y, w, h, s, TextStyle{Size: TypeCaption, Color: c})
}

// EmptyState is the shared first-run or no-results block. Callers place their
// own action buttons below it.
func (u *State) EmptyState(g Context, x, y, w int, title, detail string) {
	if w <= 0 {
		return
	}
	Box(g, x, y, w, 78, RadiusLG, Panel)
	if w < 150 {
		u.CardTitle(g, x+8, y+4, w-16, 32, title)
		u.Text(g, x+8, y+36, w-16, 35, detail, TextStyle{Size: TypeCaption, Color: Muted, Lines: 2})
		return
	}
	Box(g, x+12, y+19, 40, 40, RadiusMD, palette.BlendTheme(Panel, Coral, 12))
	Icon(g, x+20, y+27, 24, icons.Library, Coral)
	u.CardTitle(g, x+64, y+5, w-76, 32, title)
	u.Text(g, x+64, y+35, w-76, 35, detail, TextStyle{Size: TypeCaption, Color: Muted, Lines: 2})
}

// InputField draws a themed single- or multi-line editor with a focus ring.
// Callers own the widget.Editor and its SingleLine configuration.
func (u *State) InputField(g Context, x, y, w, h, padX int, e *widget.Editor, hint string, textSize int) {
	if w <= 0 || h <= 0 || e == nil {
		return
	}
	if textSize <= 0 {
		textSize = TypeBody
	}
	if u.MixtapeChrome && h >= 32 && textSize >= TypeCaption && textSize <= TypeBody {
		textSize++
	}
	focused := g.Focused(e)
	fill := SurfaceRaised()
	border := LineStrong()
	if focused {
		fill = palette.BlendTheme(SurfaceRaised(), Coral, 4)
		border = AccentBorder()
	}
	FramedBox(g, x, y, w, h, RadiusMD, 1, fill, border)
	if focused {
		StrokeBox(g, x+1, y+1, w-2, h-2, RadiusMD-1, 1, WithAlpha(Coral, 130))
	}
	padX = max(0, min(padX, w/2-1))
	padY := 0
	if !e.SingleLine && h > 48 {
		padY = 8
	}
	Area(g, x+padX, y+padY, w-2*padX, max(1, h-2*padY), func(g Context) {
		if u.Material == nil {
			return
		}
		ed := material.Editor(u.Material, e, hint)
		ed.Color = Foreground
		ed.HintColor = Muted
		ed.SelectionColor = WithAlpha(Coral, 110)
		ed.TextSize = unit.Sp(textSize)
		if !e.SingleLine {
			// Multiline editors occupy their full input surface, starting at the
			// top rather than vertically centering a short draft.
			ed.Layout(g)
			return
		}
		layout.W.Layout(g, func(g Context) Dimensions {
			g.Constraints.Min.Y = 0
			return ed.Layout(g)
		})
	})
}

// nativeButtonTone holds the colors and shape for a button in each pointer
// state. The existing screens pass legacy fill hints (coral, line, active or
// clear); translating them here keeps every button consistent.
type nativeButtonTone struct {
	rest, hover, pressed Ink
	fg                   Ink
	border               Ink
	borderW              int
	radius               int
	primary, active      bool
}

func buttonTone(fill Ink, w, h int) nativeButtonTone {
	radius := RadiusMD
	if w == h && w <= controlLG+6 {
		radius = RadiusPill
	}
	switch fill {
	case Coral:
		return nativeButtonTone{
			rest: Coral, hover: palette.BlendTheme(Coral, Foreground, 10), pressed: palette.BlendTheme(Coral, Background, 12),
			fg: AccentOn(), radius: radius, primary: true,
		}
	case Active:
		return nativeButtonTone{
			rest: Active, hover: palette.BlendTheme(Active, Coral, 9), pressed: palette.BlendTheme(Active, Background, 12),
			fg: Foreground, border: AccentBorder(), borderW: 1, radius: radius, active: true,
		}
	case Line:
		return nativeButtonTone{
			rest: SurfaceRaised(), hover: surfaceHover(), pressed: palette.BlendTheme(SurfaceRaised(), Background, 10),
			fg: Foreground, border: LineStrong(), borderW: 1, radius: radius,
		}
	}
	if fill.A == 0 {
		return nativeButtonTone{
			rest: Ink{}, hover: WithAlpha(Foreground, 16), pressed: WithAlpha(Foreground, 26),
			fg: Foreground, radius: radius,
		}
	}
	return nativeButtonTone{
		rest: fill, hover: palette.BlendTheme(fill, Foreground, 10), pressed: palette.BlendTheme(fill, Background, 12),
		fg: Foreground, radius: radius,
	}
}

func (t nativeButtonTone) focusRing() Ink {
	if t.primary {
		return WithAlpha(OnAccent(Coral), 235)
	}
	return WithAlpha(Coral, 235)
}
