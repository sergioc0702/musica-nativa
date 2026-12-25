//go:build gio

package gioapp

import "image"

type nativeFloatChromeLayout struct{ Drag, Icon, Title, Expand, Close, Body, Resize image.Rectangle }

func nativeFloatChromeGeometry(r image.Rectangle) nativeFloatChromeLayout {
	x, y, end := r.Min.X, r.Min.Y, r.Max.X
	close := image.Rect(end-42, y+8, end-10, y+40)
	expand := image.Rect(close.Min.X-116, y+8, close.Min.X-6, y+40)
	return nativeFloatChromeLayout{
		Drag:   image.Rect(x+8, y+3, expand.Min.X-4, y+46),
		Icon:   image.Rect(x+13, y+13, x+33, y+33),
		Title:  image.Rect(x+42, y+3, expand.Min.X-7, y+46),
		Expand: expand, Close: close,
		Body:   image.Rect(x+14, y+55, end-14, r.Max.Y-25),
		Resize: image.Rect(end-23, r.Max.Y-23, end, r.Max.Y),
	}
}

const nativeFloatEQHeight = 30

type nativeFloatEQLayout struct{ Row, Frequency, Slider, Value image.Rectangle }

func nativeFloatEQRowGeometry(w int) nativeFloatEQLayout {
	return nativeFloatEQLayout{
		Row:       image.Rect(0, 0, w, nativeFloatEQHeight),
		Frequency: image.Rect(4, 0, 64, nativeFloatEQHeight),
		Slider:    image.Rect(68, 0, w-66, nativeFloatEQHeight),
		Value:     image.Rect(w-60, 0, w-4, nativeFloatEQHeight),
	}
}

const nativeFloatQueueHeight = 48

type nativeFloatQueueLayout struct{ Row, Rank, Art, Title, Artist, Duration image.Rectangle }

func nativeFloatQueueRowGeometry(w int) nativeFloatQueueLayout {
	return nativeFloatQueueLayout{
		Row:      image.Rect(0, 0, w, nativeFloatQueueHeight),
		Rank:     image.Rect(4, 0, 30, nativeFloatQueueHeight),
		Art:      image.Rect(36, 7, 70, 41),
		Title:    image.Rect(80, 3, w-62, 25),
		Artist:   image.Rect(80, 25, w-62, 45),
		Duration: image.Rect(w-55, 0, w-5, nativeFloatQueueHeight),
	}
}
func nativeFloatLyricHeight(textHeight int) int {
	return max(44, textHeight+14)
}
