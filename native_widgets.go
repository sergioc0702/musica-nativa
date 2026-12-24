//go:build gio

package main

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
)

type ctx = layout.Context
type dim = layout.Dimensions
type ink = color.NRGBA

func rgb(v int) ink { return ink{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255} }

var bg, panel, fg, muted, coral, line, active = rgb(0x100e10), rgb(0x1b1719), rgb(0xfbf8f7), rgb(0xbcb5b8), rgb(0xff704b), rgb(0x302a2d), rgb(0x593024)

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
func box(g ctx, x, y, w, h, r int, c ink) {
	if w < 1 || h < 1 {
		return
	}
	paint.FillShape(g.Ops, c, clip.UniformRRect(image.Rect(px(g, x), px(g, y), px(g, x+w), px(g, y+h)), px(g, r)).Op(g.Ops))
}
func (u *ui) label(g ctx, x, y, w, h, size int, s string, c ink, bold bool) {
	area(g, x, y, w, h, func(g ctx) {
		l := material.Label(u.th, unit.Sp(size), s)
		l.MaxLines = 1
		l.Color = c
		if bold {
			l.Font.Weight = font.Bold
		}
		layout.W.Layout(g, func(g ctx) dim { g.Constraints.Min.Y = 0; return l.Layout(g) })
	})
}

var symbols = map[*byte]*widget.Icon{}

func icon(g ctx, x, y, size int, data []byte, c ink) {
	if len(data) == 0 {
		return
	}
	ic := symbols[&data[0]]
	if ic == nil {
		ic, _ = widget.NewIcon(data)
		symbols[&data[0]] = ic
	}
	area(g, x, y, size, size, func(g ctx) { ic.Layout(g, c) })
}
func (u *ui) button(g ctx, id string, x, y, w, h int, data []byte, title string, fill ink, names ...string) bool {
	if u.usedButtons == nil {
		u.usedButtons = make(map[string]struct{})
	}
	u.usedButtons[id] = struct{}{}
	b := u.buttons[id]
	if b == nil {
		b = new(widget.Clickable)
		u.buttons[id] = b
	}
	hit := b.Clicked(g)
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
			c := fg
			r := 8
			if fill == coral {
				c = bg
				if w == h {
					r = w / 2
				}
			}
			if b.Hovered() && fill != coral && !(title == "" && data == nil && w == h) {
				fill = line
			}
			if g.Focused(b) {
				box(g, 0, 0, w, h, r, coral)
				if fill.A == 0 {
					fill = panel
				}
				box(g, 2, 2, w-4, h-4, r, fill)
			} else if fill.A != 0 {
				box(g, 0, 0, w, h, r, fill)
			}
			start := 12
			if len(data) > 0 {
				if title == "" {
					start = (w - 20) / 2
				}
				icon(g, start, (h-20)/2, 20, data, c)
				start += 29
			}
			if title != "" {
				u.label(g, start, 0, w-start-4, h, 15, title, c, fill == coral)
			}
			return dim{Size: g.Constraints.Max}
		})
	})
	return hit
}
func (u *ui) art(g ctx, x, y, n int, t song) {
	u.artSize(g, x, y, n, t, 96)
}
func (u *ui) artSize(g ctx, x, y, n int, t song, size int) {
	k := coverKey{t.CoverID, size}
	box(g, x, y, n, n, 6, line)
	if k.id == "" {
		return
	}
	if im, ok := u.cache[k]; ok {
		if im.Size().X == 0 {
			return
		}
		area(g, x, y, n, n, func(g ctx) {
			defer clip.UniformRRect(image.Rectangle{Max: g.Constraints.Max}, px(g, 6)).Push(g.Ops).Pop()
			widget.Image{Src: im, Fit: widget.Cover, Position: layout.Center}.Layout(g)
		})
	} else if !u.pending[k] {
		select {
		case u.images <- k:
			u.pending[k] = true
		default:
		}
	}
}
func (u *ui) slider(g ctx, x, y, w int, v *widget.Float, name string, value, total int) {
	area(g, x, y, w, 36, func(g ctx) {
		if v.Update(g) {
			u.control(name, int(v.Value*float32(total)+.5))
		} else if !v.Dragging() {
			v.Value = float32(value) / float32(max(1, total))
		}
		s := material.Slider(u.th, v)
		s.Color = coral
		s.Layout(g)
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
	default:
		return id
	}
}
