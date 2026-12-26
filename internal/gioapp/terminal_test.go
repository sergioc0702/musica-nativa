//go:build gio

package gioapp

import (
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"musica-nativa/internal/core"
	icons "musica-nativa/internal/lucideicons"
	"testing"
	"time"
)

func TestNativeTerminalCatalogAndIdentity(t *testing.T) {
	themes := core.NativeBuiltInThemes()
	count := 0
	for _, th := range themes {
		if th.Design == "terminal" {
			count++
			if !th.BuiltIn {
				t.Fatal("not protected")
			}
		}
	}
	if count != 6 {
		t.Fatalf("want six Terminal palettes, got %d", count)
	}
	u := ui{th: material.NewTheme()}
	u.applyNativeIdentity("terminal")
	if u.th.Face != "JetBrains Mono, Go" {
		t.Fatal(u.th.Face)
	}
	if nativeDesignRadius("terminal", 16) != 0 {
		t.Fatal("terminal geometry")
	}
	if len(nativeIdentityForDesign("terminal").glyphs) != 48 {
		t.Fatal("glyph coverage")
	}
	for original, data := range nativeIdentityForDesign("terminal").glyphs {
		if &data[0] == original {
			t.Fatal("original glyph")
		}
		if _, err := widget.NewIcon(data); err != nil {
			t.Fatal(err)
		}
	}
	if &nativeIdentityGlyph("terminal", icons.Heart)[0] == &nativeIdentityGlyph("terminal", icons.HeartFilled)[0] {
		t.Fatal("favorite states")
	}
}
func TestTerminalMotionGateAndReveal(t *testing.T) {
	for _, m := range []struct{ visible, playing, scene, reduced, want bool }{{true, true, true, false, true}, {false, true, true, false, false}, {true, false, true, false, false}, {true, true, false, false, false}, {true, true, true, true, false}} {
		if got := nativeTerminalMotionAllowed(m.visible, m.playing, m.scene, m.reduced); got != m.want {
			t.Fatalf("motion %v", m)
		}
	}
	if nativeTerminalFrameInterval < 66*time.Millisecond {
		t.Fatal("frame ceiling")
	}
	if got := nativeTerminalRevealHeight(200, 300*time.Millisecond); got <= 0 || got >= 200 {
		t.Fatal(got)
	}
	if nativeTerminalRevealHeight(200, time.Second) != 200 {
		t.Fatal("not complete")
	}
}
func TestTerminalPixelCoverCacheBound(t *testing.T) {
	u := ui{cache: map[coverKey]paint.ImageOp{}}
	for _, id := range []string{"one", "two", "three", "four", "five"} {
		u.remember(cover{key: coverKey{id, 64}, img: paint.NewImageOp(image.NewNRGBA(image.Rect(0, 0, 64, 64)))})
	}
	if len(u.cache) > 4 || len(u.cache) == 0 {
		t.Fatal("pixel cache not bounded or not retained", len(u.cache))
	}
}

func TestTerminalCommandWhitelistAndLog(t *testing.T) {
	for _, cmd := range []string{"help", "play", "pause", "next", "prev", "home", "scene", "library", "palettes", "motion", "clear"} {
		if nativeTerminalCommand(cmd) != cmd {
			t.Fatal(cmd)
		}
	}
	for _, cmd := range []string{"cmd", "powershell", "play; calc", "rm -rf", "next file"} {
		if nativeTerminalCommand(cmd) != "" {
			t.Fatal("invalid command accepted", cmd)
		}
	}
	c := nativeTerminalConsole{}
	for _, msg := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		c.append(msg)
	}
	if c.count != 5 || c.logs[0] != "c" || c.logs[4] != "g" {
		t.Fatal(c.logs)
	}
}
func TestTerminalSceneGeometryKeepsRegionsSeparate(t *testing.T) {
	for _, w := range []int{320, 500, 750, 1000, 1400} {
		for _, h := range []int{230, 260, 300, 430, 600, 725} {
			q := nativeTerminalSceneGeometry(w, h)
			for _, r := range []image.Rectangle{q.Art, q.Count, q.Title, q.Detail, q.Time, q.Signal, q.Console, q.Feedback} {
				if r.Empty() || !r.In(q.Card) {
					t.Fatalf("%dx%d invalid rectangle %v", w, h, r)
				}
			}
			if q.Art.Overlaps(q.Title) || q.Title.Overlaps(q.Detail) || q.Detail.Overlaps(q.Time) || q.Time.Overlaps(q.Signal) || q.Signal.Overlaps(q.Console) || q.Console.Overlaps(q.Feedback) {
				t.Fatal("overlap", q)
			}
		}
	}
}
