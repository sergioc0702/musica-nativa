package window

import (
	"fmt"
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/catalog"
	animation "musica-nativa/internal/frontend/animation"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/session"
	visualid "musica-nativa/internal/frontend/themes/identity"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeTerminalCatalogAndIdentity(t *testing.T) {
	themes := catalog.BuiltIn()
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
	u := &ui.State{Material: material.NewTheme()}
	u.ApplyIdentity("terminal")
	if u.Material.Face != "JetBrains Mono, Go" {
		t.Fatal(u.Material.Face)
	}
	if ui.DesignRadius("terminal", 16) != 0 {
		t.Fatal("terminal geometry")
	}
	if len(visualid.ForDesign("terminal").Glyphs()) != 48 {
		t.Fatal("glyph coverage")
	}
	for original, data := range visualid.ForDesign("terminal").Glyphs() {
		if &data[0] == original {
			t.Fatal("original glyph")
		}
		if _, err := widget.NewIcon(data); err != nil {
			t.Fatal(err)
		}
	}
	if &visualid.Glyph("terminal", icons.Heart)[0] == &visualid.Glyph("terminal", icons.HeartFilled)[0] {
		t.Fatal("favorite states")
	}
}

func TestTerminalMotionGateAndReveal(t *testing.T) {
	for _, m := range []struct{ visible, playing, scene, reduced, want bool }{{true, true, true, false, true}, {false, true, true, false, false}, {true, false, true, false, false}, {true, true, false, false, false}, {true, true, true, true, false}} {
		if got := animation.Allowed(m.visible, m.playing, m.scene, m.reduced); got != m.want {
			t.Fatalf("motion %v", m)
		}
	}
	if terminalgio.FrameInterval < 66*time.Millisecond {
		t.Fatal("frame ceiling")
	}
	if got := terminalgio.RevealHeight(200, 300*time.Millisecond); got <= 0 || got >= 200 {
		t.Fatal(got)
	}
	if terminalgio.RevealHeight(200, time.Second) != 200 {
		t.Fatal("not complete")
	}
}

func TestTerminalPixelCoverCacheBound(t *testing.T) {
	u := &ui.State{Cache: map[session.CoverKey]paint.ImageOp{}}
	for i := 0; i < terminalgio.PixelCacheLimit+5; i++ {
		id := fmt.Sprintf("art-%d", i)
		u.Remember(session.Cover{Key: session.CoverKey{ID: id, Size: 64}, Image: paint.NewImageOp(image.NewNRGBA(image.Rect(0, 0, 64, 64)))})
	}
	if len(u.Cache) != terminalgio.PixelCacheLimit || terminalgio.PixelCacheLimit*64*64*4 > 2<<20 {
		t.Fatal("pixel cache not bounded or not retained", len(u.Cache))
	}
	for _, size := range []int{96, 256, 320, 640} {
		if terminalgio.ArtworkSize(true, size) != 64 || terminalgio.ArtworkSize(false, size) != size {
			t.Fatalf("wrong art size %d", size)
		}
	}
}

func TestTerminalCommandWhitelistAndLog(t *testing.T) {
	for _, cmd := range []string{"help", "play", "pause", "next", "prev", "home", "scene", "library", "palettes", "motion", "clear"} {
		if scenes.TerminalCommand(cmd) != cmd {
			t.Fatal(cmd)
		}
	}
	for _, cmd := range []string{"cmd", "powershell", "play; calc", "rm -rf", "next file"} {
		if scenes.TerminalCommand(cmd) != "" {
			t.Fatal("invalid command accepted", cmd)
		}
	}
	c := ui.TerminalConsole{}
	for _, msg := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		c.Append(msg)
	}
	if c.Count != 5 || c.Logs[0] != "c" || c.Logs[4] != "g" {
		t.Fatal(c.Logs)
	}
}

func TestTerminalSceneGeometryKeepsRegionsSeparate(t *testing.T) {
	for _, w := range []int{320, 500, 750, 1000, 1400} {
		for _, h := range []int{230, 260, 300, 430, 600, 725} {
			q := terminalgio.SceneGeometry(w, h)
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

func TestTerminalFichaLayout(t *testing.T) {
	for _, w := range []int{640, 850, 900, 1067, 1600, 1920} {
		for _, h := range []int{514, 560, 600, 900, 1080} {
			window := image.Rect(0, 0, w, h)
			for _, mode := range []int{-1, 0, 1} {
				for _, scene := range []bool{false, true} {
					q := terminalgio.ShellGeometry(w, h, mode, scene)
					if !q.Body.In(window) || !q.Player.In(window) || q.Body.Overlaps(q.Player) {
						t.Fatalf("bad Ficha shell %dx%d: %+v", w, h, q)
					}
					body := image.Rect(0, 0, q.Body.Dx(), q.Body.Dy())
					if !q.Content.In(body) || !q.Header.In(body) || q.Content.Overlaps(q.Header) || q.Content.Overlaps(q.Detail) {
						t.Fatalf("overlap %dx%d: %+v", w, h, q)
					}
					if scene && !q.Detail.Empty() {
						t.Fatal("duplicated scene details")
					}
				}
			}
		}
		q := terminalgio.HeroGeometry(w)
		rs := []image.Rectangle{q.Eyebrow, q.Title, q.Detail, q.Time, q.Action, q.Scene, q.Art, q.ArtLabel}
		for i, r := range rs {
			if r.Empty() || !r.In(q.Card) {
				t.Fatalf("hero %d: %+v", w, q)
			}
			for _, other := range rs[:i] {
				if r.Overlaps(other) {
					t.Fatalf("hero overlapping %v %v", r, other)
				}
			}
		}
	}
}

func TestTerminalFichaNavigationClicks(t *testing.T) {
	u := &ui.State{Material: material.NewTheme(), TerminalChrome: true, Page: "Inicio"}
	u.ApplyIdentity("terminal")
	var router input.Router
	var ops op.Ops
	for _, w := range []int{900, 1600} {
		frame := func() {
			ops.Reset()
			drawTerminalNav(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(w, terminalgio.NavHeight))}, w)
			router.Frame(&ops)
		}
		frame()
		brand := 42
		if w >= 1050 {
			brand = 200
		}
		for i, page := range []string{"Inicio", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Escena", "Ajustes"} {
			pos := f32.Pt(float32(brand+(2*i+1)*(w-brand-6)/16), 20)
			router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
			frame()
			router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
			frame()
			if u.Page != page {
				t.Fatalf("width %d clicked %s, got %s", w, page, u.Page)
			}
		}
	}
}
