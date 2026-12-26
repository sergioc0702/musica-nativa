//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	icons "musica-nativa/internal/lucideicons"
	"testing"
)

func TestNativeAlbumCacheRetainsVisibleGrid(t *testing.T) {
	u := ui{cache: map[coverKey]paint.ImageOp{}}
	for i := 0; i < 24; i++ {
		u.remember(cover{key: coverKey{fmt.Sprint(i), 256}})
	}
	if len(u.cache) != 24 {
		t.Fatalf("visible grid evicted: %d/24", len(u.cache))
	}
	for i := 0; i < 24; i++ {
		u.remember(cover{key: coverKey{fmt.Sprint(i), 256}})
	}
	if len(u.cache) != 24 || len(u.fifo) != 24 {
		t.Fatal("duplicate cache keys", len(u.cache), len(u.fifo))
	}
	for i := 24; i < 100; i++ {
		u.remember(cover{key: coverKey{fmt.Sprint(i), 256}})
	}
	if len(u.cache) != 32 || len(u.fifo) != 32 {
		t.Fatal("unbounded cache", len(u.cache), len(u.fifo))
	}
}

func TestNativeIconVariantsBounded(t *testing.T) {
	original, fifo := symbols, symbolFIFO
	defer func() { symbols, symbolFIFO = original, fifo }()
	symbols = make(map[nativeIconKey]*widget.Icon)
	symbolFIFO = nil
	a := nativeIconVariant(icons.Music2, 20, rgb(0xabcdef))
	b := nativeIconVariant(icons.Music2, 24, rgb(0xabcdef))
	c := nativeIconVariant(icons.Music2, 20, rgb(0xfedcba))
	if a == nil || b == nil || c == nil || a == b || a == c || b == c {
		t.Fatal("icon variants not independent")
	}
	if nativeIconVariant(icons.Music2, 20, rgb(0xabcdef)) != a {
		t.Fatal("variant not reused")
	}
	for i := 0; i < 300; i++ {
		nativeIconVariant(icons.Music2, 20, rgb(i))
	}
	if len(symbols) != nativeIconCacheLimit || len(symbolFIFO) != nativeIconCacheLimit {
		t.Fatal("icon cache unbounded", len(symbols), len(symbolFIFO))
	}
}
func TestNativeButtonRequestsSingleFollowupFrame(t *testing.T) {
	var ops op.Ops
	var router input.Router
	u := ui{th: material.NewTheme()}
	frame := func() bool {
		ops.Reset()
		u.redrawAfterClick = false
		g := layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(120, 60))}
		u.button(g, "test", 0, 0, 120, 60, nil, "", ink{})
		router.Frame(&ops)
		return u.redrawAfterClick
	}
	if frame() {
		t.Fatal("idle redraw")
	}
	u.buttons["test"].Click()
	if !frame() {
		t.Fatal("missing follow-up frame")
	}
	if frame() {
		t.Fatal("continuous redraw")
	}
}
