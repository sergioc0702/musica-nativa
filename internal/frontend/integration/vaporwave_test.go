package integration

import (
	"image"
	"testing"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/domain/themes/vaporwave"
	animation "musica-nativa/internal/frontend/animation"
	"musica-nativa/internal/frontend/appearance"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/scenes"
	visualid "musica-nativa/internal/frontend/themes/identity"
	vaporwavegio "musica-nativa/internal/frontend/themes/vaporwave"
	"musica-nativa/internal/frontend/ui"
)

func TestVaporwaveGeometry(t *testing.T) {
	for _, w := range []int{280, 400, 640, 900, 1050, 1500} {
		q := vaporwavegio.HeroGeometry(w)
		for _, a := range []image.Rectangle{q.Eyebrow, q.Title, q.Detail, q.Action, q.Counter, q.Status} {
			if a.Empty() || !a.In(q.Card) {
				t.Fatalf("invalid hero w=%d %+v", w, q)
			}
		}
		if q.Eyebrow.Overlaps(q.Title) || q.Title.Overlaps(q.Detail) || q.Detail.Overlaps(q.Action) || q.Action.Overlaps(q.Counter) {
			t.Fatalf("overlap w=%d %+v", w, q)
		}
	}
	for _, w := range []int{640, 900, 1130, 1600, 1920} {
		for _, h := range []int{514, 560, 900} {
			for _, mode := range []int{-1, 0, 1} {
				q := vaporwavegio.ShellGeometry(w, h, mode)
				bounds := image.Rect(0, 0, w, h)
				if !q.Header.In(bounds) || !q.Nav.In(bounds) || q.Header.Overlaps(q.Nav) || !q.Body.In(bounds) || !q.Player.In(bounds) || q.Body.Overlaps(q.Player) {
					t.Fatalf("%+v", q)
				}
				if !q.Content.In(image.Rect(0, 0, q.Body.Dx(), q.Body.Dy())) || q.Content.Overlaps(q.Detail) {
					t.Fatalf("content overlap %+v", q)
				}
			}
		}
	}
	for _, w := range []int{100, 140, 180, 240} {
		q := vaporwavegio.TileGeometry(w)
		if q.Art.Dx() != q.Art.Dy() || !q.Art.In(q.Card) || !q.Title.In(q.Card) || !q.Subtitle.In(q.Card) || !q.Play.In(q.Art) || q.Art.Overlaps(q.Title) || q.Title.Overlaps(q.Subtitle) {
			t.Fatalf("tile %d %+v", w, q)
		}
	}
}

func TestVaporwaveMotionGate(t *testing.T) {
	for mask := 0; mask < 16; mask++ {
		if got := animation.Allowed(mask&1 != 0, mask&2 != 0, mask&4 != 0, mask&8 != 0); got != (mask == 7) {
			t.Fatalf("%d %v", mask, got)
		}
	}
	u := &ui.State{VaporwaveChrome: true, WindowActive: true, Page: "Escena"}
	p := ui.PlaybackState{Path: "silent.wav", IsPlaying: true}
	if !scenes.VaporwaveMotionActive(u, p) {
		t.Fatal("playing scene")
	}
	u.Shell.Panels[0].Open = true
	if scenes.VaporwaveMotionActive(u, p) {
		t.Fatal("overlay")
	}
	u.Shell.Panels[0].Open = false
	u.WindowActive = false
	if scenes.VaporwaveMotionActive(u, p) {
		t.Fatal("hidden")
	}
}

func TestVaporwavePalettesFontsAndIcons(t *testing.T) {
	old := ui.ActiveDesign
	defer func() { ui.ActiveDesign = old }()
	u := &ui.State{Material: material.NewTheme()}
	u.Library.Themes = catalog.BuiltIn()
	var shaper any
	n := 0
	for _, p := range appearance.PalettesForDesign(u.Library.Themes, vaporwave.Design) {
		u.Library.ActiveTheme = p.ID
		u.RefreshThemePalette()
		n++
		if !u.VaporwaveChrome || u.MixtapeChrome || u.TerminalChrome || u.BrutalistaChrome || u.AuroraChrome {
			t.Fatal(p.ID)
		}
		if shaper != nil && u.Material.Shaper != shaper {
			t.Fatal("palette recreated shaper")
		}
		shaper = u.Material.Shaper
	}
	if n != 6 || u.Material.Face != "Space Grotesk, Go" {
		t.Fatalf("palettes=%d face=%s", n, u.Material.Face)
	}
	var normal, bold, vhs bool
	for _, f := range visualid.ForDesign("vaporwave").Faces() {
		if f.Font.Typeface == "Space Grotesk" {
			normal = normal || f.Font.Weight == font.Medium
			bold = bold || f.Font.Weight == font.Bold
		}
		if f.Font.Typeface == "VT323" {
			vhs = true
		}
	}
	if !normal || !bold || !vhs {
		t.Fatalf("font variants normal=%v bold=%v VHS=%v", normal, bold, vhs)
	}
	if len(visualid.ForDesign("vaporwave").Glyphs()) < 16 {
		t.Fatal("native icon roles missing")
	}
	for _, d := range visualid.ForDesign("vaporwave").Glyphs() {
		if _, err := widget.NewIcon(d); err != nil {
			t.Fatal(err)
		}
	}
	if &visualid.Glyph(vaporwave.Design, icons.ChartNoAxesColumnIncreasing)[0] == &icons.ChartNoAxesColumnIncreasing[0] {
		t.Fatal("sunset glyph missing")
	}
}

func TestVaporwaveBackdropCacheAndMotion(t *testing.T) {
	for _, r := range []image.Point{image.Pt(1600, 900), image.Pt(7680, 4320), image.Pt(900, 560)} {
		p := scenes.VaporwaveRasterSize(r.X, r.Y)
		if p.X*p.Y*4 > 1024*384*4 || p.X < 1 || p.Y < 1 {
			t.Fatal(p)
		}
	}
	u := &ui.State{VaporwaveChrome: true, WindowActive: true, Page: "Escena", VaporwaveSkin: palette.VaporwaveSkinForTheme(ui.Theme{ID: "vaporwave-atardecer-rosa", BuiltIn: true})}
	var ops op.Ops
	g := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1000, 400))}
	r := image.Rect(0, 0, 1000, 400)
	p := ui.PlaybackState{Path: "silent.wav", IsPlaying: true, PositionMs: 2000}
	scenes.VaporwaveLandscape(u, g, r, p, true)
	first := u.VaporwaveBackdrop.Image
	if first.Size().X == 0 || u.VaporwavePhase != 1 {
		t.Fatal("initial image or phase")
	}
	ops.Reset()
	p.PositionMs = 4000
	scenes.VaporwaveLandscape(u, g, r, p, true)
	if u.VaporwavePhase != 2 || u.VaporwaveBackdrop.Image != first {
		t.Fatal("animation rebuilt static image")
	}
	ops.Reset()
	p.IsPlaying = false
	p.PositionMs = 8000
	scenes.VaporwaveLandscape(u, g, r, p, true)
	if u.VaporwavePhase != 2 || u.VaporwaveBackdrop.Image != first {
		t.Fatal("paused phase or cached image changed")
	}
	ops.Reset()
	p.IsPlaying = true
	u.WindowActive = false
	scenes.VaporwaveLandscape(u, g, r, p, true)
	if u.VaporwavePhase != 2 {
		t.Fatal("hidden phase changed")
	}
	ops.Reset()
	u.VaporwaveSkin = palette.VaporwaveSkinForTheme(ui.Theme{ID: "vaporwave-cromo", BuiltIn: true})
	scenes.VaporwaveLandscape(u, g, r, p, true)
	if u.VaporwaveBackdrop.Image == first {
		t.Fatal("new palette did not replace cached image")
	}
}
