//go:build !wails

package gioapp

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"musica-nativa/internal/core"
	animation "musica-nativa/internal/gioapp/animation"
	icons "musica-nativa/internal/lucideicons"
	visualid "musica-nativa/internal/themes/identity"
	vaporwavegio "musica-nativa/internal/themes/vaporwave/gio"
	"testing"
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
	u := ui{vaporwaveChrome: true, windowActive: true, page: "Escena"}
	p := PlaybackState{Path: "silent.wav", IsPlaying: true}
	if !u.vaporwaveMotionActive(p) {
		t.Fatal("playing scene")
	}
	u.shell.panels[0].open = true
	if u.vaporwaveMotionActive(p) {
		t.Fatal("overlay")
	}
	u.shell.panels[0].open = false
	u.windowActive = false
	if u.vaporwaveMotionActive(p) {
		t.Fatal("hidden")
	}
}
func TestVaporwavePalettesFontsAndIcons(t *testing.T) {
	old := nativeActiveDesign
	defer func() { nativeActiveDesign = old }()
	u := ui{th: material.NewTheme()}
	u.library.Themes = core.NativeBuiltInThemes()
	var shaper any
	n := 0
	for _, p := range nativePalettesForDesign(u.library.Themes, core.NativeVaporwaveDesign) {
		u.library.ActiveTheme = p.ID
		u.refreshNativeThemePalette()
		n++
		if !u.vaporwaveChrome || u.mixtapeChrome || u.terminalChrome || u.brutalistaChrome || u.auroraChrome {
			t.Fatal(p.ID)
		}
		if shaper != nil && u.th.Shaper != shaper {
			t.Fatal("palette recreated shaper")
		}
		shaper = u.th.Shaper
	}
	if n != 6 || u.th.Face != "Space Grotesk, Go" {
		t.Fatalf("palettes=%d face=%s", n, u.th.Face)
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
	if &visualid.Glyph(core.NativeVaporwaveDesign, icons.ChartNoAxesColumnIncreasing)[0] == &icons.ChartNoAxesColumnIncreasing[0] {
		t.Fatal("sunset glyph missing")
	}
}

func TestVaporwaveBackdropCacheAndMotion(t *testing.T) {
	for _, r := range []image.Point{image.Pt(1600, 900), image.Pt(7680, 4320), image.Pt(900, 560)} {
		p := nativeVaporwaveRasterSize(r.X, r.Y)
		if p.X*p.Y*4 > 1024*384*4 || p.X < 1 || p.Y < 1 {
			t.Fatal(p)
		}
	}
	u := ui{vaporwaveChrome: true, windowActive: true, page: "Escena", vaporwaveSkin: nativeVaporwaveSkinForTheme(Theme{ID: "vaporwave-atardecer-rosa", BuiltIn: true})}
	var ops op.Ops
	g := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1000, 400))}
	r := image.Rect(0, 0, 1000, 400)
	p := PlaybackState{Path: "silent.wav", IsPlaying: true, PositionMs: 2000}
	u.vaporwaveLandscape(g, r, p, true)
	first := u.vaporwaveBackdrop.image
	if first.Size().X == 0 || u.vaporwavePhase != 1 {
		t.Fatal("initial image or phase")
	}
	ops.Reset()
	p.PositionMs = 4000
	u.vaporwaveLandscape(g, r, p, true)
	if u.vaporwavePhase != 2 || u.vaporwaveBackdrop.image != first {
		t.Fatal("animation rebuilt static image")
	}
	ops.Reset()
	p.IsPlaying = false
	p.PositionMs = 8000
	u.vaporwaveLandscape(g, r, p, true)
	if u.vaporwavePhase != 2 || u.vaporwaveBackdrop.image != first {
		t.Fatal("paused phase or cached image changed")
	}
	ops.Reset()
	p.IsPlaying = true
	u.windowActive = false
	u.vaporwaveLandscape(g, r, p, true)
	if u.vaporwavePhase != 2 {
		t.Fatal("hidden phase changed")
	}
	ops.Reset()
	u.vaporwaveSkin = nativeVaporwaveSkinForTheme(Theme{ID: "vaporwave-cromo", BuiltIn: true})
	u.vaporwaveLandscape(g, r, p, true)
	if u.vaporwaveBackdrop.image == first {
		t.Fatal("new palette did not replace cached image")
	}
}
