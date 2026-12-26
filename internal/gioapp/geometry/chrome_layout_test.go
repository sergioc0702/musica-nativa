//go:build !wails

package geometry

import (
	"image"
	"testing"
)

func TestNativeChromeGeometrySeparatesComponents(t *testing.T) {
	for _, size := range []image.Point{image.Pt(900, 560), image.Pt(1130, 560), image.Pt(1600, 900), image.Pt(2560, 1440)} {
		for _, collapsed := range []bool{true, false} {
			for _, mode := range []int{-1, 0, 1} {
				c := ChromeGeometry(size.X, size.Y, collapsed, mode)
				frame := image.Rectangle{Max: size}
				for _, r := range []image.Rectangle{c.Sidebar, c.Content, c.Player, c.Header, c.NowPlaying} {
					if !r.Empty() && !r.In(frame) {
						t.Fatalf("out of frame %v: %+v", size, c)
					}
				}
				if c.Sidebar.Overlaps(c.Content) || c.NowPlaying.Overlaps(c.Content) || c.Player.Overlaps(c.Content) || c.Sidebar.Overlaps(c.Player) || c.NowPlaying.Overlaps(c.Player) {
					t.Fatalf("overlapping chrome: %+v", c)
				}
				h := HeaderGeometry(c.Header)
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
					n := NowPlayingGeometry(c.NowPlaying)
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

func TestNativeNowPlayingContextLayout(t *testing.T) {
	for _, r := range []image.Rectangle{image.Rect(700, 8, 910, 450), image.Rect(900, 8, 1234, 710), image.Rect(1200, 8, 1534, 818)} {
		n := NowPlayingGeometry(r)
		if n.Artwork.Dx() > 320 || n.Card.Max.Y > r.Max.Y || n.Metadata.Overlaps(n.Artwork) {
			t.Fatalf("unbalanced panel %+v", n)
		}
		cells := NowPlayingActionCells(n.Artwork, 3)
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

func TestNativeNowPlayingMinimalControls(t *testing.T) {
	n := NowPlayingGeometry(image.Rect(700, 8, 910, 450))
	active := NowPlayingActionCells(n.Artwork, 2)
	if !active[2].Empty() {
		t.Fatal("loaded track should not need three actions")
	}
	if n.Card.Max.Y > n.FileInfo.Max.Y+12 {
		t.Fatal("card leaves excess vertical space")
	}
}

func TestNativeDetailsUsesAvailableWidth(t *testing.T) {
	r := image.Rect(1200, 8, 1534, 710)
	n := NowPlayingGeometry(r)
	if n.Artwork.Dx() < r.Dx()-32 {
		t.Fatalf("cover leaves unnecessary horizontal space: %v", n.Artwork)
	}
}
