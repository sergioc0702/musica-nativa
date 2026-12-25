//go:build gio

package gioapp

import "image"

// Equal-width controls distribute the remainder rather than leaving a gap.
func nativeActionCells(r image.Rectangle, n, gap int) []image.Rectangle {
	if n <= 0 || r.Empty() {
		return nil
	}
	gap = max(0, min(gap, (r.Dx()-n)/max(1, n-1)))
	usable := r.Dx() - gap*(n-1)
	out := make([]image.Rectangle, n)
	for i := range out {
		out[i] = image.Rect(r.Min.X+i*usable/n+i*gap, r.Min.Y, r.Min.X+(i+1)*usable/n+i*gap, r.Max.Y)
	}
	return out
}

type nativeLyricRowLayout struct{ Card, Time, Copy image.Rectangle }

func nativeLyricRowGeometry(w, h int, synced bool) nativeLyricRowLayout {
	r := image.Rect(0, 2, max(1, w-14), h-4)
	left := 16
	q := nativeLyricRowLayout{Card: r}
	if synced {
		q.Time = image.Rect(16, 8, 66, h-8)
		left = 76
	}
	q.Copy = image.Rect(left, 8, max(left, r.Max.X-16), h-10)
	return q
}

type nativeEQScaleLayout struct {
	Plot  image.Rectangle
	Bands [10]image.Rectangle
}

func nativeEQScaleGeometry(w, h int) nativeEQScaleLayout {
	q := nativeEQScaleLayout{Plot: image.Rect(46, 42, w-16, max(44, h-46))}
	for i := range q.Bands {
		q.Bands[i] = image.Rect(q.Plot.Min.X+i*q.Plot.Dx()/10, q.Plot.Min.Y, q.Plot.Min.X+(i+1)*q.Plot.Dx()/10, q.Plot.Max.Y)
	}
	return q
}
func (q nativeEQScaleLayout) GainY(gain float64) int {
	gain = max(-12, min(12, gain))
	return q.Plot.Min.Y + int((12-gain)*float64(q.Plot.Dy())/24)
}

type nativeTimingWorkspaceLayout struct {
	Status, Controls, Lines, Footer image.Rectangle
	Wide                            bool
}

func nativeTimingWorkspaceGeometry(w, h int) nativeTimingWorkspaceLayout {
	q := nativeTimingWorkspaceLayout{Status: image.Rect(0, 0, w, 26), Footer: image.Rect(0, h-38, w, h-6)}
	q.Wide = w >= 900 && h >= 420
	if q.Wide {
		left := max(548, w*56/100)
		q.Controls = image.Rect(0, 76, left, 268)
		q.Lines = image.Rect(left+spaceLG, 36, w, h-44)
	} else {
		q.Controls = image.Rect(0, 30, w, 202)
		q.Lines = image.Rect(0, 204, w, h-44)
	}
	return q
}

type nativeQueueHeaderLayout struct{ Card, Title, Note, Actions, Table image.Rectangle }

func nativeQueueHeaderGeometry(w, h int) nativeQueueHeaderLayout {
	q := nativeQueueHeaderLayout{}
	if h < 400 {
		q.Card = image.Rect(0, 0, w, 64)
		q.Note = image.Rect(0, 70, w, 96)
		q.Actions = image.Rect(0, 100, w, 138)
		q.Table = image.Rect(0, 146, w, h)
	} else {
		q.Card = image.Rect(0, 0, w, 82)
		q.Title = image.Rect(0, 94, w, 122)
		q.Note = image.Rect(0, 122, w, 146)
		q.Actions = image.Rect(0, 150, w, 188)
		q.Table = image.Rect(0, 200, w, h)
	}
	return q
}
