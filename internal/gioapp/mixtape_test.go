//go:build !wails

package gioapp

import (
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"musica-nativa/internal/core"
	animation "musica-nativa/internal/gioapp/animation"
	icons "musica-nativa/internal/lucideicons"
	visualid "musica-nativa/internal/themes/identity"
	mixtapegio "musica-nativa/internal/themes/mixtape/gio"
	"testing"
)

func TestMixtapeGeometry(t *testing.T) {
	for _, w := range []int{300, 480, 580, 850, 1080, 1600} {
		q := mixtapegio.HeroGeometry(w)
		for _, r := range []image.Rectangle{q.Deck, q.Copy, q.Title, q.Detail, q.Action, q.Counter} {
			if r.Empty() || !r.In(q.Card) {
				t.Fatalf("w=%d invalid %v in %v", w, r, q.Card)
			}
		}
		if q.Deck.Overlaps(q.Copy) || q.Title.Overlaps(q.Detail) || q.Detail.Overlaps(q.Action) || q.Action.Overlaps(q.Counter) {
			t.Fatalf("w=%d overlap %+v", w, q)
		}
	}
	for _, w := range []int{640, 900, 1130, 1600, 1920} {
		for _, h := range []int{514, 560, 900} {
			for _, right := range []int{-1, 0, 1} {
				c := mixtapegio.ChromeGeometry(w, h, false, right)
				bounds := image.Rect(0, 0, w, h)
				for _, r := range []image.Rectangle{c.Sidebar, c.Header, c.Content, c.Player} {
					if r.Empty() || !r.In(bounds) {
						t.Fatalf("invalid chrome %dx%d: %+v", w, h, c)
					}
				}
				if c.Content.Overlaps(c.Sidebar) || c.Content.Overlaps(c.NowPlaying) || c.Content.Overlaps(c.Player) {
					t.Fatalf("overlap %+v", c)
				}
			}
		}
	}
}
func TestMixtapeMotionGate(t *testing.T) {
	for mask := 0; mask < 16; mask++ {
		if got := animation.Allowed(mask&1 != 0, mask&2 != 0, mask&4 != 0, mask&8 != 0); got != (mask == 7) {
			t.Fatalf("mask %d: %v", mask, got)
		}
	}
	u := ui{mixtapeChrome: true, windowActive: true, page: "Escena"}
	p := PlaybackState{Path: "silent.wav", IsPlaying: true}
	if !u.mixtapeMotionActive(p) {
		t.Fatal("scene motion")
	}
	u.shell.panels[0].open = true
	if u.mixtapeMotionActive(p) {
		t.Fatal("overlay motion")
	}
	u.shell.panels[0].open = false
	u.windowActive = false
	if u.mixtapeMotionActive(p) {
		t.Fatal("inactive window")
	}
}
func TestMixtapeSixPalettesAndIdentity(t *testing.T) {
	old := nativeActiveDesign
	defer func() { nativeActiveDesign = old }()
	u := ui{th: material.NewTheme()}
	u.library.Themes = core.NativeBuiltInThemes()
	var shaper any
	for _, p := range nativePalettesForDesign(u.library.Themes, core.NativeMixtapeDesign) {
		u.library.ActiveTheme = p.ID
		u.refreshNativeThemePalette()
		if !u.mixtapeChrome || u.terminalChrome || u.brutalistaChrome || u.auroraChrome || u.mixtapeSkin.Paper.A != 255 {
			t.Fatalf("bad palette %s", p.ID)
		}
		if shaper != nil && u.th.Shaper != shaper {
			t.Fatal("palette re-created shaper")
		}
		shaper = u.th.Shaper
		if contrastRatio(u.mixtapeSkin.Paper, u.mixtapeSkin.Ink) < 4.5 || contrastRatio(u.mixtapeSkin.Deck, u.mixtapeSkin.DeckInk) < 4.5 {
			t.Fatalf("skin contrast %s", p.ID)
		}
	}
	if len(nativePalettesForDesign(u.library.Themes, core.NativeMixtapeDesign)) != 6 {
		t.Fatal("six palettes required")
	}
	if u.th.Face != "Bricolage Grotesque, Go" {
		t.Fatalf("wrong typeface %s", u.th.Face)
	}
	for _, g := range visualid.ForDesign("mixtape").Glyphs() {
		if _, err := widget.NewIcon(g); err != nil {
			t.Fatal(err)
		}
	}
	if &visualid.Glyph(core.NativeMixtapeDesign, icons.Disc3)[0] == &icons.Disc3[0] {
		t.Fatal("cassette icon missing")
	}
}
