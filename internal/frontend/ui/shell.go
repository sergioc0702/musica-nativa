package ui

import (
	"image"

	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/widget"

	geom "musica-nativa/internal/frontend/geometry"
)

var FloatTitles = [3]string{"Letras", "Cola", "Ecualizador"}

const (
	FloatLyrics = iota
	FloatQueue
	FloatEQ
)

type Float struct {
	Open         bool
	Rect         image.Rectangle
	stamp        uint64
	Move, Resize gesture.Drag
	origin       image.Rectangle
	start        f32.Point
	Blocker      int
	List         widget.List
	Eq           [10]widget.Float
	Lyrics       Lyrics
	LyricID      string
	LyricLoaded  bool
	LyricActive  int
}

type Shell struct {
	Collapsed bool
	RightMode int // -1 hidden, 0 responsive, 1 visible
	Panels    [3]Float
	clock     uint64
}

func (s *Shell) raise(i int) {
	s.clock++
	s.Panels[i].stamp = s.clock
}

func (s *Shell) Toggle(i int) {
	p := &s.Panels[i]
	p.Open = !p.Open
	if p.Open {
		s.raise(i)
		p.List.Axis = layout.Vertical
		if i == FloatLyrics {
			p.LyricID = ""
			p.LyricLoaded = false
		}
	}
}

func (s *Shell) Top() int {
	at := -1
	for i := range s.Panels {
		if s.Panels[i].Open && (at < 0 || s.Panels[i].stamp > s.Panels[at].stamp) {
			at = i
		}
	}
	return at
}

func (s *Shell) Order() []int {
	result := make([]int, 0, 3)
	for i := range s.Panels {
		if s.Panels[i].Open {
			j := len(result)
			for j > 0 && s.Panels[result[j-1]].stamp > s.Panels[i].stamp {
				j--
			}
			result = append(result, 0)
			copy(result[j+1:], result[j:])
			result[j] = i
		}
	}
	return result
}

func (s *Shell) UpdateFloat(g Context, i, w, h int) {
	p := &s.Panels[i]
	if p.Rect.Empty() {
		x := max(8, w-460-26*i)
		y := 30 + 30*i
		p.Rect = image.Rect(x, y, x+440, y+430)
	}
	p.Rect = geom.ClampFloating(p.Rect, w, h)
	for _, drag := range []*gesture.Drag{&p.Move, &p.Resize} {
		for {
			e, ok := drag.Update(g.Metric, g.Source, gesture.Both)
			if !ok {
				break
			}
			switch e.Kind {
			case pointer.Press:
				p.origin = p.Rect
				p.start = e.Position
				s.raise(i)
			case pointer.Drag:
				d := e.Position.Sub(p.start)
				off := image.Pt(int(g.Metric.PxToDp(int(d.X))), int(g.Metric.PxToDp(int(d.Y))))
				if drag == &p.Move {
					p.Rect = p.origin.Add(off)
				} else {
					p.Rect = image.Rectangle{Min: p.origin.Min, Max: p.origin.Max.Add(off)}
				}
				p.Rect = geom.ClampFloating(p.Rect, w, h)
			}
		}
	}
	for {
		e, ok := g.Event(pointer.Filter{Target: &p.Blocker, Kinds: pointer.Press | pointer.Scroll})
		if !ok {
			break
		}
		if e.(pointer.Event).Kind == pointer.Press {
			s.raise(i)
		}
	}
}

func FloatHit(g Context, r image.Rectangle, d *gesture.Drag, cursor pointer.Cursor) {
	defer clip.Rect(image.Rect(Px(g, r.Min.X), Px(g, r.Min.Y), Px(g, r.Max.X), Px(g, r.Max.Y))).Push(g.Ops).Pop()
	d.Add(g.Ops)
	cursor.Add(g.Ops)
}

func FloatBlock(g Context, r image.Rectangle, tag any) {
	defer clip.Rect(image.Rect(Px(g, r.Min.X), Px(g, r.Min.Y), Px(g, r.Max.X), Px(g, r.Max.Y))).Push(g.Ops).Pop()
	event.Op(g.Ops, tag)
}
