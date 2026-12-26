//go:build !wails

package gioapp

import (
	"fmt"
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
	"image"
	"image/color"
	icons "musica-nativa/internal/lucideicons"
	visualid "musica-nativa/internal/themes/identity"
	terminalgio "musica-nativa/internal/themes/terminal/gio"
	"unicode/utf8"
)

type ctx = layout.Context
type dim = layout.Dimensions
type ink = color.NRGBA

func rgb(v int) ink { return ink{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255} }

// Default palette matches the built-in "Nocturno" theme. The active theme
// replaces these variables in refreshNativeThemePalette.
var (
	bg     = rgb(0x121214)
	panel  = rgb(0x1d1d21)
	fg     = rgb(0xf4f4f6)
	muted  = rgb(0xa1a1aa)
	coral  = rgb(0xff7a59)
	line   = rgb(0x323236)
	active = rgb(0x603831)
)

func px(g ctx, v int) int { return g.Dp(unit.Dp(v)) }
func area(g ctx, x, y, w, h int, f func(ctx)) {
	if w <= 0 || h <= 0 {
		return
	}
	defer op.Offset(image.Pt(px(g, x), px(g, y))).Push(g.Ops).Pop()
	g.Constraints = layout.Exact(image.Pt(px(g, w), px(g, h)))
	defer clip.Rect(image.Rectangle{Max: g.Constraints.Max}).Push(g.Ops).Pop()
	f(g)
}
func nativeCornerRadius(w, h, r int) int {
	return max(0, min(r, w/2, h/2))
}
func box(g ctx, x, y, w, h, r int, c ink) {
	rawBox(g, x, y, w, h, nativeStyledRadius(r), c)
}
func rawBox(g ctx, x, y, w, h, r int, c ink) {
	if w < 1 || h < 1 || c.A == 0 {
		return
	}
	paint.FillShape(g.Ops, c, clip.UniformRRect(image.Rect(px(g, x), px(g, y), px(g, x+w), px(g, y+h)), px(g, nativeCornerRadius(w, h, r))).Op(g.Ops))
}
func (u *ui) label(g ctx, x, y, w, h, size int, s string, c ink, bold bool) {
	u.text(g, x, y, w, h, s, nativeTextStyle{Size: size, Color: c, Bold: bold, Lines: 1})
}

// Gio's Icon keeps a single rasterized size and color. Reuse variants
// separately so repeated icons at different sizes do not rerasterize.
type nativeIconKey struct {
	glyph *byte
	size  int
	color ink
}

const nativeIconCacheLimit = 256

var symbols = make(map[nativeIconKey]*widget.Icon)
var symbolFIFO []nativeIconKey

func nativeIconVariant(data []byte, size int, c ink) *widget.Icon {
	data = visualid.Glyph(nativeActiveDesign, data)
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
func icon(g ctx, x, y, size int, data []byte, c ink) {
	ic := nativeIconVariant(data, px(g, size), c)
	if ic == nil {
		return
	}
	area(g, x, y, size, size, func(g ctx) { ic.Layout(g, c) })
}

func (u *ui) button(g ctx, id string, x, y, w, h int, data []byte, title string, fill ink, names ...string) bool {
	return u.buttonLayout(g, id, x, y, w, h, data, title, fill, false, names...)
}

// buttonLeading is the row-style variant: icon and label start at the left
// edge. It is used by navigation, lists and table headers; ordinary action
// buttons center their contents.
func (u *ui) buttonLeading(g ctx, id string, x, y, w, h int, data []byte, title string, fill ink, names ...string) bool {
	return u.buttonLayout(g, id, x, y, w, h, data, title, fill, true, names...)
}

func (u *ui) buttonLabel(g ctx, title string, c ink, bold bool) dim {
	size := typeUI
	if u.mixtapeChrome || u.vaporwaveChrome {
		size = 15
	}
	if u.terminalChrome {
		// JetBrains Mono is a fixed-width face; reserve a full cell for each rune.
		// This is constant work with no shaping or allocation on repeated frames.
		cells := max(1, utf8.RuneCountInString(title))
		available := float32(g.Constraints.Max.X) / max(0.01, g.Metric.PxPerSp)
		size = min(typeUI, max(11, int(available/(float32(cells)*0.62))))
	}
	l := material.Label(u.th, unit.Sp(size), title)
	l.Color = c
	l.MaxLines = 1
	l.Truncator = "…"
	if bold {
		l.Font.Weight = font.Bold
	}
	l.Font = u.nativeIdentityFont(l.Font, size, bold)
	return layout.W.Layout(g, func(g ctx) dim {
		g.Constraints.Min.Y = 0
		return l.Layout(g)
	})
}

func (u *ui) buttonLayout(g ctx, id string, x, y, w, h int, data []byte, title string, fill ink, leading bool, names ...string) bool {
	if u.usedButtons == nil {
		u.usedButtons = make(map[string]struct{})
	}
	u.usedButtons[id] = struct{}{}
	if u.buttons == nil {
		u.buttons = make(map[string]*widget.Clickable)
	}
	b := u.buttons[id]
	if b == nil {
		b = new(widget.Clickable)
		u.buttons[id] = b
	}
	hit := b.Clicked(g)
	if hit {
		u.redrawAfterClick = true
	}
	area(g, x, y, w, h, func(g ctx) {
		b.Layout(g, func(g ctx) dim {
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
			if u.mixtapeChrome {
				tone.radius = 4
				if fill == u.mixtapeSkin.Paper || fill == u.mixtapeSkin.Key {
					tone.fg = onAccent(fill)
					tone.rest = fill
					tone.hover = blendTheme(fill, tone.fg, 10)
					tone.pressed = blendTheme(fill, tone.fg, 18)
					tone.borderW = 1
					tone.border = blendTheme(fill, tone.fg, 24)
				}
			} else if u.hasNativeScene() && !u.vaporwaveChrome {
				tone.radius = 0
				if fill == active {
					tone.rest, tone.hover, tone.pressed = coral, blendTheme(coral, fg, 8), blendTheme(coral, bg, 15)
					tone.fg, tone.primary = accentOn(), true
				}
				if fill.A != 0 && tone.borderW == 0 {
					tone.borderW, tone.border = 1, lineStrong()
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
					framedBox(g, 0, 0, w, h, tone.radius, tone.borderW, tone.pressed, tone.border)
				case b.Hovered():
					framedBox(g, 0, 0, w, h, tone.radius, tone.borderW, tone.hover, tone.border)
				case !invisible:
					framedBox(g, 0, 0, w, h, tone.radius, tone.borderW, tone.rest, tone.border)
				}
			}
			if g.Focused(b) {
				strokeBox(g, 1, 1, w-2, h-2, max(0, tone.radius-1), 2, tone.focusRing())
			}
			c := tone.fg
			bold := tone.primary || tone.active
			if title == "" {
				if len(data) > 0 {
					icon(g, max(0, (w-iconMD)/2), max(0, (h-iconMD)/2), iconMD, data, c)
				}
				return dim{Size: g.Constraints.Max}
			}
			if leading {
				start := 12
				if len(data) > 0 {
					icon(g, start, max(0, (h-iconMD)/2), iconMD, data, c)
					start += iconMD + 8
				}
				u.label(g, start, 0, w-start-12, h, typeUI, title, c, bold)
				return dim{Size: g.Constraints.Max}
			}
			padX := 12
			if w < 96 {
				padX = 8
			}
			pad := layout.Inset{Left: unit.Dp(padX), Right: unit.Dp(padX)}
			pad.Layout(g, func(g ctx) dim {
				f := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceSides, Gap: px(g, 8)}
				labelWidget := func(g ctx) dim { return u.buttonLabel(g, title, c, bold) }
				if len(data) > 0 {
					return f.Layout(g,
						layout.Rigid(func(g ctx) dim {
							icon(g, 0, 0, iconMD, data, c)
							return dim{Size: image.Pt(px(g, iconMD), px(g, iconMD))}
						}),
						layout.Rigid(labelWidget))
				}
				return f.Layout(g, layout.Rigid(labelWidget))
			})
			return dim{Size: g.Constraints.Max}
		})
	})
	return hit
}
func (u *ui) art(g ctx, x, y, n int, t song) {
	u.artSize(g, x, y, n, t, 96)
}
func (u *ui) artSize(g ctx, x, y, n int, t song, size int) {
	u.artRounded(g, x, y, n, t, size, radiusSM)
}
func (u *ui) artRounded(g ctx, x, y, n int, t song, size, radius int) {
	if n <= 0 {
		return
	}
	k := coverKey{t.CoverID, terminalgio.ArtworkSize(u.terminalChrome, size)}
	if k.id != "" {
		if im, ok := u.cache[k]; ok && im.Size().X > 0 {
			area(g, x, y, n, n, func(g ctx) {
				defer clip.UniformRRect(image.Rectangle{Max: g.Constraints.Max}, px(g, nativeCornerRadius(n, n, nativeStyledRadius(radius)))).Push(g.Ops).Pop()
				fit := widget.Cover
				if u.vaporwaveChrome {
					fit = widget.Contain
				}
				widget.Image{Src: im, Fit: fit, Position: layout.Center}.Layout(g)
			})
			return
		} else if !ok && !u.pending[k] {
			select {
			case u.images <- k:
				u.pending[k] = true
			default:
			}
		}
	}
	box(g, x, y, n, n, radius, surfaceRaised())
	if n >= 48 {
		icon(g, x+(n-24)/2, y+(n-24)/2, 24, icons.Music2, muted)
	}
}
func (u *ui) slider(g ctx, x, y, w int, v *widget.Float, name string, value, total int) {
	area(g, x, y, w, 36, func(g ctx) {
		if v.Update(g) {
			u.control(name, int(v.Value*float32(total)+.5))
		} else if !v.Dragging() {
			v.Value = float32(value) / float32(max(1, total))
		}
		if u.hasNativeScene() && !u.vaporwaveChrome {
			nativeBrutalistaSlider(g, w, 36, v, false, name)
		} else {
			s := material.Slider(u.th, v)
			s.Color = coral
			s.Layout(g)
		}
	})
}
func parseInk(s string, fallback ink) ink {
	var v int
	if _, err := fmt.Sscanf(s, "#%06x", &v); err == nil {
		return rgb(v)
	}
	return fallback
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
