//go:build !wails

package terminalgio

import (
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	"time"
)

type ShellLayout struct {
	Body, Content, Header, Detail, Player image.Rectangle
}

func ShellGeometry(w, h int, rightMode int, scene bool) ShellLayout {
	bottom := max(NavHeight, h-geom.PlayerHeightForWidth(w))
	right := 0
	// Details are opt-in; the Scene already contains the full track dossier.
	if !scene && rightMode > 0 && w >= 850 {
		right = min(330, w/4)
	}
	pad := 18
	if w < 780 {
		pad = 10
	}
	q := ShellLayout{
		Body:    image.Rect(0, NavHeight, w, bottom),
		Header:  image.Rect(pad, 0, w-right-pad, 64),
		Content: image.Rect(pad, 64, w-right-pad, bottom-NavHeight),
		Player:  image.Rect(0, bottom, w, h),
	}
	if right > 0 {
		q.Detail = image.Rect(w-right+5, 6, w-8, bottom-NavHeight-8)
	}
	return q
}

func ArtworkSize(terminal bool, original int) int {
	if terminal {
		return PixelBucket
	}
	return original
}

const NavHeight = 42

const PixelCacheLimit = 128 // 2 MiB of RGBA pixels, independent of other cover sizes.

type HeroLayout struct {
	Card, Eyebrow, Title, Detail, Time, Action, Scene, Art, ArtLabel image.Rectangle
	Split                                                            int
	TitleSize                                                        int
}

func HeroGeometry(w int) HeroLayout {
	h := min(380, max(212, w*29/100))
	if w < 1000 {
		h = 198
	}
	split := w * 57 / 100
	if w < 540 {
		split = w * 60 / 100
	}
	pad := 12
	right := max(pad+20, split-pad)
	aw := min(310, min(w-split-2*pad, h-42))
	aw = max(1, aw)
	ax := split + (w-split-aw)/2
	ay := (h - aw - 18) / 2
	stack := min(h-12, 190)
	top := (h - stack) / 2
	ts := min(50, max(24, (right-pad)/11))
	return HeroLayout{
		Card: image.Rect(0, 0, w, h), Split: split, TitleSize: ts,
		Eyebrow:  image.Rect(pad, top, right, top+20),
		Title:    image.Rect(pad, top+22, right, top+min(96, stack-92)),
		Detail:   image.Rect(pad, top+min(96, stack-92), right, top+min(124, stack-64)),
		Time:     image.Rect(pad, top+min(124, stack-64), right, top+min(148, stack-40)),
		Action:   image.Rect(pad, top+stack-36, min(right, pad+136), top+stack),
		Scene:    image.Rect(min(right, pad+146), top+stack-36, right, top+stack),
		Art:      image.Rect(ax, ay, ax+aw, ay+aw),
		ArtLabel: image.Rect(split+pad, ay+aw+3, w-pad, ay+aw+22),
	}
}

type SceneLayout struct {
	Card, Header, Art, ArtLabel, Count, Title, Detail, Time, Signal, Queue, Console, Feedback image.Rectangle
	Split                                                                                     int
}

func SceneGeometry(w, h int) SceneLayout {
	pad := 12
	strip := min(152, max(90, h*24/100))
	split := w * 45 / 100
	top := 26
	mainBottom := h - strip - 4
	mainH := max(1, mainBottom-top)
	size := max(1, min(430, min(split-2*pad, mainH-26)))
	ax := (split - size) / 2
	ay := top + (mainH-size-20)/2
	x, end := split+pad, w-pad
	stack := min(240, mainH)
	cy := top + (mainH-stack)/2
	countH := min(24, max(18, stack/6))
	titleH := max(24, stack*31/100)
	detailH := max(20, stack*18/100)
	timeH := max(18, stack*15/100)
	signalH := max(10, min(34, stack-countH-titleH-detailH-timeH))
	feedbackTop := mainBottom + 27
	consoleY := h - 36
	return SceneLayout{
		Card: image.Rect(0, 0, w, h), Header: image.Rect(0, 0, w, top), Split: split,
		Art: image.Rect(ax, ay, ax+size, ay+size), ArtLabel: image.Rect(pad, ay+size, split-pad, min(mainBottom, ay+size+22)),
		Count:    image.Rect(x, cy, end, cy+countH),
		Title:    image.Rect(x, cy+countH, end, cy+countH+titleH),
		Detail:   image.Rect(x, cy+countH+titleH, end, cy+countH+titleH+detailH),
		Time:     image.Rect(x, cy+countH+titleH+detailH, end, cy+countH+titleH+detailH+timeH),
		Signal:   image.Rect(x, cy+countH+titleH+detailH+timeH, end, min(mainBottom, cy+countH+titleH+detailH+timeH+signalH)),
		Queue:    image.Rect(pad, mainBottom+5, w/2-12, h),
		Feedback: image.Rect(w/2+12, feedbackTop, end, consoleY-4),
		Console:  image.Rect(w/2+12, consoleY, end, h-2),
	}
}

func RevealHeight(h int, elapsed time.Duration) int {
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= RevealDuration {
		return h
	}
	return min(h, max(0, int(elapsed)*h/int(RevealDuration)))
}

const PixelBucket = 64

const FrameInterval = 80 * time.Millisecond

const RevealDuration = 640 * time.Millisecond
