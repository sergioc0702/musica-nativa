//go:build !wails

package gioapp

import (
	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
)

const (
	floatLyrics = iota
	floatQueue
	floatEQ
)

type nativeFloat struct {
	open         bool
	rect         image.Rectangle
	stamp        uint64
	move, resize gesture.Drag
	origin       image.Rectangle
	start        f32.Point
	blocker      int
	list         widget.List
	eq           [10]widget.Float
	lyrics       Lyrics
	lyricID      string
	lyricLoaded  bool
	lyricActive  int
}
type nativeShell struct {
	collapsed bool
	rightMode int // -1 hidden, 0 responsive, 1 visible
	panels    [3]nativeFloat
	clock     uint64
}

func (s *nativeShell) raise(i int) {
	s.clock++
	s.panels[i].stamp = s.clock
}
func (s *nativeShell) toggle(i int) {
	p := &s.panels[i]
	p.open = !p.open
	if p.open {
		s.raise(i)
		p.list.Axis = layout.Vertical
		if i == floatLyrics {
			p.lyricID = ""
			p.lyricLoaded = false
		}
	}
}
func (s *nativeShell) top() int {
	at := -1
	for i := range s.panels {
		if s.panels[i].open && (at < 0 || s.panels[i].stamp > s.panels[at].stamp) {
			at = i
		}
	}
	return at
}
func (s *nativeShell) order() []int {
	result := make([]int, 0, 3)
	for i := range s.panels {
		if s.panels[i].open {
			j := len(result)
			for j > 0 && s.panels[result[j-1]].stamp > s.panels[i].stamp {
				j--
			}
			result = append(result, 0)
			copy(result[j+1:], result[j:])
			result[j] = i
		}
	}
	return result
}
func (s *nativeShell) updateFloat(g ctx, i, w, h int) {
	p := &s.panels[i]
	if p.rect.Empty() {
		x := max(8, w-460-26*i)
		y := 30 + 30*i
		p.rect = image.Rect(x, y, x+440, y+430)
	}
	p.rect = geom.ClampFloating(p.rect, w, h)
	for _, drag := range []*gesture.Drag{&p.move, &p.resize} {
		for {
			e, ok := drag.Update(g.Metric, g.Source, gesture.Both)
			if !ok {
				break
			}
			switch e.Kind {
			case pointer.Press:
				p.origin = p.rect
				p.start = e.Position
				s.raise(i)
			case pointer.Drag:
				d := e.Position.Sub(p.start)
				off := image.Pt(int(g.Metric.PxToDp(int(d.X))), int(g.Metric.PxToDp(int(d.Y))))
				if drag == &p.move {
					p.rect = p.origin.Add(off)
				} else {
					p.rect = image.Rectangle{Min: p.origin.Min, Max: p.origin.Max.Add(off)}
				}
				p.rect = geom.ClampFloating(p.rect, w, h)
			}
		}
	}
	for {
		e, ok := g.Event(pointer.Filter{Target: &p.blocker, Kinds: pointer.Press | pointer.Scroll})
		if !ok {
			break
		}
		if e.(pointer.Event).Kind == pointer.Press {
			s.raise(i)
		}
	}
}
func nativeFloatHit(g ctx, r image.Rectangle, d *gesture.Drag, cursor pointer.Cursor) {
	defer clip.Rect(image.Rect(px(g, r.Min.X), px(g, r.Min.Y), px(g, r.Max.X), px(g, r.Max.Y))).Push(g.Ops).Pop()
	d.Add(g.Ops)
	cursor.Add(g.Ops)
}
func nativeFloatBlock(g ctx, r image.Rectangle, tag any) {
	defer clip.Rect(image.Rect(px(g, r.Min.X), px(g, r.Min.Y), px(g, r.Max.X), px(g, r.Max.Y))).Push(g.Ops).Pop()
	event.Op(g.Ops, tag)
}
