package ui

import (
	"image"
	"image/color"
	"unicode/utf8"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/session"
	brutalistagio "musica-nativa/internal/frontend/themes/brutalista"
	visualid "musica-nativa/internal/frontend/themes/identity"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
)

// Keep Gio's actual Float input gesture (including seek-on-release); only its
// presentation changes. The track is bounded to at most 32 rectangles.
func BrutalistaSlider(g Context, w, h int, v *widget.Float, segmented bool, label string) {
	if w < 1 || h < 1 {
		return
	}
	semantic.LabelOp(label).Add(g.Ops)
	pointer.CursorPointer.Add(g.Ops)
	v.Layout(g, layout.Horizontal, 0)
	BrutalistaDrawTrack(g, 0, 0, w, h, v.Value, segmented)
}

func BrutalistaDrawTrack(g Context, x, y, w, h int, value float32, segmented bool) {
	value = max(0, min(1, value))
	if segmented {
		cells, n := brutalistagio.Segments(w)
		at := float32(n) * value
		for i, r := range cells[:n] {
			c := LineStrong()
			if float32(i+1) <= at {
				c = Coral
			} else if i == int(at) && value > 0 {
				c = palette.BlendTheme(Coral, palette.RGB(0x8edaad), 60)
			}
			Box(g, x+r.Min.X, y+(h-8)/2, r.Dx(), 8, 0, c)
		}
		return
	}
	Box(g, x, y+(h-5)/2, w, 5, 0, LineStrong())
	Box(g, x, y+(h-5)/2, int(float32(w)*value), 5, 0, Coral)
	thumb := min(w-8, max(0, int(float32(w)*value)-4))
	Box(g, x+max(0, thumb), y+(h-12)/2, min(8, w), 12, 0, Coral)
}

type Context = layout.Context

type Dimensions = layout.Dimensions

type Ink = color.NRGBA

// Default palette matches the built-in "Nocturno" theme. The active theme
// replaces these variables in refreshNativeThemePalette.
var (
	Background = palette.RGB(0x121214)
	Panel      = palette.RGB(0x1d1d21)
	Foreground = palette.RGB(0xf4f4f6)
	Muted      = palette.RGB(0xa1a1aa)
	Coral      = palette.RGB(0xff7a59)
	Line       = palette.RGB(0x323236)
	Active     = palette.RGB(0x603831)
)

func Px(g Context, v int) int { return g.Dp(unit.Dp(v)) }

func Area(g Context, x, y, w, h int, f func(Context)) {
	if w <= 0 || h <= 0 {
		return
	}
	defer op.Offset(image.Pt(Px(g, x), Px(g, y))).Push(g.Ops).Pop()
	g.Constraints = layout.Exact(image.Pt(Px(g, w), Px(g, h)))
	defer clip.Rect(image.Rectangle{Max: g.Constraints.Max}).Push(g.Ops).Pop()
	f(g)
}

func CornerRadius(w, h, r int) int {
	return max(0, min(r, w/2, h/2))
}

func Box(g Context, x, y, w, h, r int, c Ink) {
	RawBox(g, x, y, w, h, nativeStyledRadius(r), c)
}

func RawBox(g Context, x, y, w, h, r int, c Ink) {
	if w < 1 || h < 1 || c.A == 0 {
		return
	}
	paint.FillShape(g.Ops, c, clip.UniformRRect(image.Rect(Px(g, x), Px(g, y), Px(g, x+w), Px(g, y+h)), Px(g, CornerRadius(w, h, r))).Op(g.Ops))
}

func (u *State) label(g Context, x, y, w, h, size int, s string, c Ink, bold bool) {
	u.Text(g, x, y, w, h, s, TextStyle{Size: size, Color: c, Bold: bold, Lines: 1})
}

// Gio's Icon keeps a single rasterized size and color. Reuse variants
// separately so repeated icons at different sizes do not rerasterize.
type nativeIconKey struct {
	glyph *byte
	size  int
	color Ink
}

const nativeIconCacheLimit = 256

var symbols = make(map[nativeIconKey]*widget.Icon)

var symbolFIFO []nativeIconKey

func nativeIconVariant(data []byte, size int, c Ink) *widget.Icon {
	data = visualid.Glyph(ActiveDesign, data)
	if len(data) == 0 || size <= 0 || c.A == 0 {
		return nil
	}
	k := nativeIconKey{&data[0], size, c}
	if cached := symbols[k]; cached != nil {
		return cached
	}
	ic, err := widget.NewIcon(data)
	if err != nil {
		return nil
	}
	// Do not retain unusually large rasterizations.
	if size > 96 {
		return ic
	}
	if len(symbolFIFO) >= nativeIconCacheLimit {
		delete(symbols, symbolFIFO[0])
		symbolFIFO = symbolFIFO[1:]
	}
	symbols[k] = ic
	symbolFIFO = append(symbolFIFO, k)
	return ic
}

func Icon(g Context, x, y, size int, data []byte, c Ink) {
	ic := nativeIconVariant(data, Px(g, size), c)
	if ic == nil {
		return
	}
	Area(g, x, y, size, size, func(g Context) { ic.Layout(g, c) })
}

func (u *State) Button(g Context, id string, x, y, w, h int, data []byte, title string, fill Ink, names ...string) bool {
	return u.buttonLayout(g, id, x, y, w, h, data, title, fill, false, names...)
}

// ButtonLeading is the row-style variant: icon and label start at the left
// edge. It is used by navigation, lists and table headers; ordinary action
// buttons center their contents.
func (u *State) ButtonLeading(g Context, id string, x, y, w, h int, data []byte, title string, fill Ink, names ...string) bool {
	return u.buttonLayout(g, id, x, y, w, h, data, title, fill, true, names...)
}

func (u *State) buttonLabel(g Context, title string, c Ink, bold bool) Dimensions {
	size := TypeUI
	if u.MixtapeChrome || u.VaporwaveChrome {
		size = 15
	}
	if u.TerminalChrome {
		// JetBrains Mono is a fixed-width face; reserve a full cell for each rune.
		// This is constant work with no shaping or allocation on repeated frames.
		cells := max(1, utf8.RuneCountInString(title))
		available := float32(g.Constraints.Max.X) / max(0.01, g.Metric.PxPerSp)
		size = min(TypeUI, max(11, int(available/(float32(cells)*0.62))))
	}
	l := material.Label(u.Material, unit.Sp(size), title)
	l.Color = c
	l.MaxLines = 1
	l.Truncator = "…"
	if bold {
		l.Font.Weight = font.Bold
	}
	l.Font = u.nativeIdentityFont(l.Font, size, bold)
	return layout.W.Layout(g, func(g Context) Dimensions {
		g.Constraints.Min.Y = 0
		return l.Layout(g)
	})
}

func (u *State) buttonLayout(g Context, id string, x, y, w, h int, data []byte, title string, fill Ink, leading bool, names ...string) bool {
	if u.UsedButtons == nil {
		u.UsedButtons = make(map[string]struct{})
	}
	u.UsedButtons[id] = struct{}{}
	if u.Buttons == nil {
		u.Buttons = make(map[string]*widget.Clickable)
	}
	b := u.Buttons[id]
	if b == nil {
		b = new(widget.Clickable)
		u.Buttons[id] = b
	}
	hit := b.Clicked(g)
	if hit {
		u.RedrawAfterClick = true
	}
	Area(g, x, y, w, h, func(g Context) {
		b.Layout(g, func(g Context) Dimensions {
			pointer.CursorPointer.Add(g.Ops)
			label := title
			if len(names) > 0 && names[0] != "" {
				label = names[0]
			}
			if label == "" {
				label = nativeButtonLabel(id)
			}
			semantic.LabelOp(label).Add(g.Ops)
			semantic.ClassOp(semantic.Button).Add(g.Ops)

			tone := buttonTone(fill, w, h)
			if u.MixtapeChrome {
				tone.radius = 4
				if fill == u.MixtapeSkin.Paper || fill == u.MixtapeSkin.Key {
					tone.fg = OnAccent(fill)
					tone.rest = fill
					tone.hover = palette.BlendTheme(fill, tone.fg, 10)
					tone.pressed = palette.BlendTheme(fill, tone.fg, 18)
					tone.borderW = 1
					tone.border = palette.BlendTheme(fill, tone.fg, 24)
				}
			} else if u.HasScene() && !u.VaporwaveChrome {
				tone.radius = 0
				if fill == Active {
					tone.rest, tone.hover, tone.pressed = Coral, palette.BlendTheme(Coral, Foreground, 8), palette.BlendTheme(Coral, Background, 15)
					tone.fg, tone.primary = AccentOn(), true
				}
				if fill.A != 0 && tone.borderW == 0 {
					tone.borderW, tone.border = 1, LineStrong()
				}
			}
			// Invisible hit areas (album tiles, unselected table rows) paint no
			// rest state. Square ones are artwork tiles and do not get a hover
			// veil either; rows still highlight under the pointer.
			invisible := title == "" && len(data) == 0 && fill.A == 0
			squareTile := invisible && w == h
			if !squareTile {
				switch {
				case b.Pressed():
					FramedBox(g, 0, 0, w, h, tone.radius, tone.borderW, tone.pressed, tone.border)
				case b.Hovered():
					FramedBox(g, 0, 0, w, h, tone.radius, tone.borderW, tone.hover, tone.border)
				case !invisible:
					FramedBox(g, 0, 0, w, h, tone.radius, tone.borderW, tone.rest, tone.border)
				}
			}
			if g.Focused(b) {
				StrokeBox(g, 1, 1, w-2, h-2, max(0, tone.radius-1), 2, tone.focusRing())
			}
			c := tone.fg
			bold := tone.primary || tone.active
			if title == "" {
				if len(data) > 0 {
					Icon(g, max(0, (w-IconMD)/2), max(0, (h-IconMD)/2), IconMD, data, c)
				}
				return Dimensions{Size: g.Constraints.Max}
			}
			if leading {
				start := 12
				if len(data) > 0 {
					Icon(g, start, max(0, (h-IconMD)/2), IconMD, data, c)
					start += IconMD + 8
				}
				u.label(g, start, 0, w-start-12, h, TypeUI, title, c, bold)
				return Dimensions{Size: g.Constraints.Max}
			}
			padX := 12
			if w < 96 {
				padX = 8
			}
			pad := layout.Inset{Left: unit.Dp(padX), Right: unit.Dp(padX)}
			pad.Layout(g, func(g Context) Dimensions {
				f := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceSides, Gap: Px(g, 8)}
				labelWidget := func(g Context) Dimensions { return u.buttonLabel(g, title, c, bold) }
				if len(data) > 0 {
					return f.Layout(g,
						layout.Rigid(func(g Context) Dimensions {
							Icon(g, 0, 0, IconMD, data, c)
							return Dimensions{Size: image.Pt(Px(g, IconMD), Px(g, IconMD))}
						}),
						layout.Rigid(labelWidget))
				}
				return f.Layout(g, layout.Rigid(labelWidget))
			})
			return Dimensions{Size: g.Constraints.Max}
		})
	})
	return hit
}

func (u *State) art(g Context, x, y, n int, t Song) {
	u.artSize(g, x, y, n, t, 96)
}

func (u *State) artSize(g Context, x, y, n int, t Song, size int) {
	u.ArtRounded(g, x, y, n, t, size, RadiusSM)
}

func (u *State) ArtRounded(g Context, x, y, n int, t Song, size, radius int) {
	if n <= 0 {
		return
	}
	k := session.CoverKey{ID: t.CoverID, Size: terminalgio.ArtworkSize(u.TerminalChrome, size)}
	if k.ID != "" {
		if im, ok := u.Cache[k]; ok && im.Size().X > 0 {
			Area(g, x, y, n, n, func(g Context) {
				defer clip.UniformRRect(image.Rectangle{Max: g.Constraints.Max}, Px(g, CornerRadius(n, n, nativeStyledRadius(radius)))).Push(g.Ops).Pop()
				fit := widget.Cover
				if u.VaporwaveChrome {
					fit = widget.Contain
				}
				widget.Image{Src: im, Fit: fit, Position: layout.Center}.Layout(g)
			})
			return
		} else if !ok && !u.Pending[k] {
			select {
			case u.Images <- k:
				u.Pending[k] = true
			default:
			}
		}
	}
	Box(g, x, y, n, n, radius, SurfaceRaised())
	if n >= 48 {
		Icon(g, x+(n-24)/2, y+(n-24)/2, 24, icons.Music2, Muted)
	}
}

func nativeButtonLabel(id string) string {
	switch id {
	case "heart":
		return "Marcar o quitar favorito"
	case "addqueue":
		return "Añadir a cola"
	case "addtoplaylist":
		return "Añadir a playlist"
	case "repeat":
		return "Cambiar repetición"
	case "prev":
		return "Canción anterior"
	case "next":
		return "Siguiente canción"
	case "toggle":
		return "Reproducir o pausar"
	case "shuffle":
		return "Aleatorio"
	case "seek":
		return "Posición de la canción"
	case "volume":
		return "Volumen"
	case "lyrics":
		return "Letras"
	case "queue":
		return "Cola"
	case "eq":
		return "Ecualizador"
	case "playall":
		return "Reproducir todo"
	default:
		return id
	}
}
