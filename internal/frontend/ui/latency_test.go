package ui

import (
	"fmt"
	"image"
	"testing"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/session"
)

func TestNativeAlbumCacheRetainsVisibleGrid(t *testing.T) {
	u := State{Cache: map[session.CoverKey]paint.ImageOp{}}
	for i := 0; i < 24; i++ {
		u.Remember(session.Cover{Key: session.CoverKey{ID: fmt.Sprint(i), Size: 256}})
	}
	if len(u.Cache) != 24 {
		t.Fatalf("visible grid evicted: %d/24", len(u.Cache))
	}
	for i := 0; i < 24; i++ {
		u.Remember(session.Cover{Key: session.CoverKey{ID: fmt.Sprint(i), Size: 256}})
	}
	if len(u.Cache) != 24 || len(u.fifo) != 24 {
		t.Fatal("duplicate cache keys", len(u.Cache), len(u.fifo))
	}
	for i := 24; i < 100; i++ {
		u.Remember(session.Cover{Key: session.CoverKey{ID: fmt.Sprint(i), Size: 256}})
	}
	if len(u.Cache) != 32 || len(u.fifo) != 32 {
		t.Fatal("unbounded cache", len(u.Cache), len(u.fifo))
	}
}

func TestNativeIconVariantsBounded(t *testing.T) {
	original, fifo := symbols, symbolFIFO
	defer func() { symbols, symbolFIFO = original, fifo }()
	symbols = make(map[nativeIconKey]*widget.Icon)
	symbolFIFO = nil
	a := nativeIconVariant(icons.Music2, 20, palette.RGB(0xabcdef))
	b := nativeIconVariant(icons.Music2, 24, palette.RGB(0xabcdef))
	c := nativeIconVariant(icons.Music2, 20, palette.RGB(0xfedcba))
	if a == nil || b == nil || c == nil || a == b || a == c || b == c {
		t.Fatal("icon variants not independent")
	}
	if nativeIconVariant(icons.Music2, 20, palette.RGB(0xabcdef)) != a {
		t.Fatal("variant not reused")
	}
	for i := 0; i < 300; i++ {
		nativeIconVariant(icons.Music2, 20, palette.RGB(i))
	}
	if len(symbols) != nativeIconCacheLimit || len(symbolFIFO) != nativeIconCacheLimit {
		t.Fatal("icon cache unbounded", len(symbols), len(symbolFIFO))
	}
}

func TestNativeButtonRequestsSingleFollowupFrame(t *testing.T) {
	var ops op.Ops
	var router input.Router
	u := State{Material: material.NewTheme()}
	frame := func() bool {
		ops.Reset()
		u.RedrawAfterClick = false
		g := layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(120, 60))}
		u.Button(g, "test", 0, 0, 120, 60, nil, "", Ink{})
		router.Frame(&ops)
		return u.RedrawAfterClick
	}
	if frame() {
		t.Fatal("idle redraw")
	}
	u.Buttons["test"].Click()
	if !frame() {
		t.Fatal("missing follow-up frame")
	}
	if frame() {
		t.Fatal("continuous redraw")
	}
}
