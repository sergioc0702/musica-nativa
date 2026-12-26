//go:build gio

package gioapp

import (
	"image"
	"musica-nativa/internal/core"
	"time"
)

// A native theme design is not inferred from the palette. Only the active
// family's shape policy changes; layout and shared controls remain reusable.
func nativeUsesBrutalista(t Theme) bool { return t.Design == core.NativeBrutalistaDesign }
func nativeDesignRadius(design string, r int) int {
	if design == core.NativeBrutalistaDesign || design == core.NativeTerminalDesign {
		return 0
	}
	if design == core.NativeMixtapeDesign {
		return min(6, r)
	}
	return r
}

var nativeActiveDesign string

func nativeStyledRadius(r int) int { return nativeDesignRadius(nativeActiveDesign, r) }

const nativeBrutalistaFrameInterval = 42 * time.Millisecond
const nativeBrutalistaHomeInterval = 66 * time.Millisecond

func nativeBrutalistaMotionAllowed(design, visible, playing, scene, disabled bool) bool {
	return design && visible && playing && scene && !disabled
}

type brutalistaHeroLayout struct{ Card, Copy, Stage, Eyebrow, Title, Detail, Play, Scene, Art, Signal image.Rectangle }

func nativeBrutalistaHeroGeometry(w int) brutalistaHeroLayout {
	w = max(320, w)
	const h = 234
	split := max(175, w*58/100)
	if w > 760 {
		split = w * 59 / 100
	}
	left := image.Rect(0, 0, split, h)
	stage := image.Rect(split, 0, w, h)
	pad := 12
	if split >= 360 {
		pad = 20
	}
	x, end := pad, split-pad
	playW := min(144, max(94, (end-x)*60/100))
	sceneW := min(116, max(52, end-x-playW-8))
	artSize := min(178, stage.Dx()-24, h-65)
	ax := stage.Min.X + (stage.Dx()-artSize)/2
	return brutalistaHeroLayout{
		Card: image.Rect(0, 0, w, h), Copy: left, Stage: stage,
		Eyebrow: image.Rect(x, 14, end, 42),
		Title:   image.Rect(x, 50, end, 134),
		Detail:  image.Rect(x, 136, end, 174),
		Play:    image.Rect(x, 182, x+playW, 222),
		Scene:   image.Rect(x+playW+8, 182, x+playW+8+sceneW, 222),
		Art:     image.Rect(ax, 12, ax+artSize, 12+artSize),
		Signal:  image.Rect(stage.Min.X+12, 201, stage.Max.X-12, 224)}
}

type brutalistaSceneLayout struct{ Card, Header, Art, Copy, Count, Title, Detail, Time, Signal image.Rectangle }

func nativeBrutalistaSceneGeometry(w, h int) brutalistaSceneLayout {
	w = max(320, w)
	h = max(260, min(h, 460))
	bodyY, bodyEnd := 32, h-60
	bodyH := bodyEnd - bodyY
	split := w * 43 / 100
	copy := image.Rect(split, bodyY, w, bodyEnd)
	artSize := min(298, split-24, bodyH-24)
	ax := max(0, (split-artSize)/2)
	ay := bodyY + (bodyH-artSize)/2
	pad := 12
	if copy.Dx() > 350 {
		pad = 20
	}
	x, end := copy.Min.X+pad, copy.Max.X-pad
	start := bodyY + 8
	countH := min(82, max(36, bodyH/4))
	titleH := min(86, max(43, bodyH*28/100))
	detailH := min(50, max(24, bodyH*15/100))
	timeH := min(42, max(25, bodyH-start+bodyY-countH-titleH-detailH-8))
	return brutalistaSceneLayout{Card: image.Rect(0, 0, w, h), Header: image.Rect(0, 0, w, bodyY),
		Art: image.Rect(ax, ay, ax+artSize, ay+artSize), Copy: copy,
		Count:  image.Rect(x, start, end, start+countH),
		Title:  image.Rect(x, start+countH, end, start+countH+titleH),
		Detail: image.Rect(x, start+countH+titleH, end, start+countH+titleH+detailH),
		Time:   image.Rect(x, start+countH+titleH+detailH, end, start+countH+titleH+detailH+timeH),
		Signal: image.Rect(12, bodyEnd+7, w-12, h-7)}
}
func nativeBrutalistaSegments(w int) (cells [32]image.Rectangle, n int) {
	if w <= 0 {
		return cells, 0
	}
	n = min(32, max(1, w/3))
	gap := 1
	if w >= 130 {
		gap = 2
	}
	for i := 0; i < n; i++ {
		x := i * w / n
		end := (i + 1) * w / n
		if i+1 < n && end-x > gap {
			end -= gap
		}
		cells[i] = image.Rect(x, 0, end, 8)
	}
	return
}
