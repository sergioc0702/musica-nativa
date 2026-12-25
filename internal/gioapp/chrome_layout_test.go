//go:build gio

package gioapp

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	"testing"
)

func TestNativeChromeGeometrySeparatesComponents(t *testing.T) {
	for _, size := range []image.Point{image.Pt(900, 560), image.Pt(1130, 560), image.Pt(1600, 900), image.Pt(2560, 1440)} {
		for _, collapsed := range []bool{true, false} {
			for _, mode := range []int{-1, 0, 1} {
				c := nativeChromeGeometry(size.X, size.Y, collapsed, mode)
				frame := image.Rectangle{Max: size}
				for _, r := range []image.Rectangle{c.Sidebar, c.Content, c.Player, c.Header, c.NowPlaying} {
					if !r.Empty() && !r.In(frame) {
						t.Fatalf("out of frame %v: %+v", size, c)
					}
				}
				if c.Sidebar.Overlaps(c.Content) || c.NowPlaying.Overlaps(c.Content) || c.Player.Overlaps(c.Content) || c.Sidebar.Overlaps(c.Player) || c.NowPlaying.Overlaps(c.Player) {
					t.Fatalf("overlapping chrome: %+v", c)
				}
				h := nativeHeaderGeometry(c.Header)
				if h.Search.Dx() < 120 || h.Search.Overlaps(h.Import) || h.Import.Overlaps(h.Toggle) || h.Search.Overlaps(h.Toggle) {
					t.Fatalf("header overflow: %+v", h)
				}
				for _, r := range []image.Rectangle{h.Search, h.Import, h.Toggle, h.Clear} {
					if !r.In(c.Header) {
						t.Fatalf("header element outside %v: %v", c.Header, r)
					}
				}
				if !h.Clear.In(h.Search) {
					t.Fatal("clear must be part of search")
				}
				if !c.NowPlaying.Empty() {
					n := nativeNowPlayingGeometry(c.NowPlaying)
					for _, r := range []image.Rectangle{n.Card, n.Artwork, n.Heading, n.Metadata, n.FileInfo} {
						if !r.In(c.NowPlaying) {
							t.Fatalf("right panel overflow: %+v", n)
						}
					}
					if n.Artwork.Overlaps(n.Metadata) || n.Metadata.Overlaps(n.FileInfo) || !n.FileInfo.In(n.Card) {
						t.Fatalf("right panel overlap: %+v", n)
					}
				}
			}
		}
	}
}
func TestNativeSidebarPageForChildViews(t *testing.T) {
	for _, c := range []struct {
		page  string
		album bool
		want  string
	}{
		{"Grupo", true, "Álbumes"}, {"Grupo", false, "Artistas"}, {"Lista", false, "Playlists"}, {"Editar tema", false, "Ajustes"}, {"Carpetas", false, "Ajustes"}, {"Canciones", false, "Canciones"},
	} {
		if got := nativeSidebarPage(c.page, c.album); got != c.want {
			t.Fatalf("%s => %s want %s", c.page, got, c.want)
		}
	}
}

func TestNativeHeaderClearResetsFilter(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{th: material.NewTheme(), page: "Canciones", all: []song{{ID: "a", Title: "Horizonte"}, {ID: "b", Title: "Costa"}}}
	u.search.SingleLine = true
	u.search.SetText("Horizonte")
	u.filter()
	if len(u.rows) != 1 {
		t.Fatal("filter setup")
	}
	r := image.Rect(0, 0, 700, 64)
	frame := func() {
		ops.Reset()
		u.drawNativeHeader(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(700, 64))}, r, false)
		router.Frame(&ops)
	}
	frame()
	clear := nativeHeaderGeometry(r).Clear
	pos := f32.Pt(float32(clear.Min.X+25), float32(clear.Min.Y+15))
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	if u.query != "" || u.search.Text() != "" || len(u.rows) != 2 {
		t.Fatalf("clear failed: query=%q rows=%d", u.query, len(u.rows))
	}
}

func TestNativeNowPlayingContextLayout(t *testing.T) {
	for _, r := range []image.Rectangle{image.Rect(700, 8, 910, 450), image.Rect(900, 8, 1234, 710), image.Rect(1200, 8, 1534, 818)} {
		n := nativeNowPlayingGeometry(r)
		if n.Artwork.Dx() > 320 || n.Card.Max.Y > r.Max.Y || n.Metadata.Overlaps(n.Artwork) {
			t.Fatalf("unbalanced panel %+v", n)
		}
		cells := nativeNowPlayingActionCells(n.Artwork, 3)
		for i, c := range cells {
			if !c.In(n.Artwork) || c.Dy() < 28 {
				t.Fatalf("action outside panel %+v", c)
			}
			for _, prev := range cells[:i] {
				if c.Overlaps(prev) {
					t.Fatal("action overlap")
				}
			}
		}
	}
}
func TestNativeNowPlayingStatus(t *testing.T) {
	t1 := song{ID: "a", Path: "a.wav", Available: true}
	if got := nativeNowPlayingStatus(PlaybackState{}, t1); got != "Seleccionada" {
		t.Fatal(got)
	}
	if got := nativeNowPlayingStatus(PlaybackState{Path: "a.wav", IsPlaying: true}, t1); got != "Sonando" {
		t.Fatal(got)
	}
	if got := nativeNowPlayingStatus(PlaybackState{Path: "a.wav"}, t1); got != "En pausa" {
		t.Fatal(got)
	}
	if got := nativeNowPlayingStatus(PlaybackState{}, song{}); got != "En espera" {
		t.Fatal(got)
	}
}

func TestNativeNowPlayingMinimalControls(t *testing.T) {
	n := nativeNowPlayingGeometry(image.Rect(700, 8, 910, 450))
	active := nativeNowPlayingActionCells(n.Artwork, 2)
	if !active[2].Empty() {
		t.Fatal("loaded track should not need three actions")
	}
	if n.Card.Max.Y > n.FileInfo.Max.Y+12 {
		t.Fatal("card leaves excess vertical space")
	}
}

func TestNativeDetailsUsesAvailableWidth(t *testing.T) {
	r := image.Rect(1200, 8, 1534, 710)
	n := nativeNowPlayingGeometry(r)
	if n.Artwork.Dx() < r.Dx()-32 {
		t.Fatalf("cover leaves unnecessary horizontal space: %v", n.Artwork)
	}
}
