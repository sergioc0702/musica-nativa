package integration

import (
	"image"
	"testing"

	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/domain/themes/mixtape"
	animation "musica-nativa/internal/frontend/animation"
	"musica-nativa/internal/frontend/appearance"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/platform"
	"musica-nativa/internal/frontend/scenes"
	visualid "musica-nativa/internal/frontend/themes/identity"
	mixtapegio "musica-nativa/internal/frontend/themes/mixtape"
	"musica-nativa/internal/frontend/ui"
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
	u := &ui.State{MixtapeChrome: true, WindowActive: true, Page: "Escena"}
	p := ui.PlaybackState{Path: "silent.wav", IsPlaying: true}
	if !scenes.MixtapeMotionActive(u, p) {
		t.Fatal("scene motion")
	}
	u.Shell.Panels[0].Open = true
	if scenes.MixtapeMotionActive(u, p) {
		t.Fatal("overlay motion")
	}
	u.Shell.Panels[0].Open = false
	u.WindowActive = false
	if scenes.MixtapeMotionActive(u, p) {
		t.Fatal("inactive window")
	}
}

func TestMixtapeSixPalettesAndIdentity(t *testing.T) {
	old := ui.ActiveDesign
	defer func() { ui.ActiveDesign = old }()
	u := &ui.State{Material: material.NewTheme()}
	u.Library.Themes = catalog.BuiltIn()
	var shaper any
	for _, p := range appearance.PalettesForDesign(u.Library.Themes, mixtape.Design) {
		u.Library.ActiveTheme = p.ID
		u.RefreshThemePalette()
		if !u.MixtapeChrome || u.TerminalChrome || u.BrutalistaChrome || u.AuroraChrome || u.MixtapeSkin.Paper.A != 255 {
			t.Fatalf("bad palette %s", p.ID)
		}
		if shaper != nil && u.Material.Shaper != shaper {
			t.Fatal("palette re-created shaper")
		}
		shaper = u.Material.Shaper
		if platform.ContrastRatio(u.MixtapeSkin.Paper, u.MixtapeSkin.Ink) < 4.5 || platform.ContrastRatio(u.MixtapeSkin.Deck, u.MixtapeSkin.DeckInk) < 4.5 {
			t.Fatalf("skin contrast %s", p.ID)
		}
	}
	if len(appearance.PalettesForDesign(u.Library.Themes, mixtape.Design)) != 6 {
		t.Fatal("six palettes required")
	}
	if u.Material.Face != "Bricolage Grotesque, Go" {
		t.Fatalf("wrong typeface %s", u.Material.Face)
	}
	for _, g := range visualid.ForDesign("mixtape").Glyphs() {
		if _, err := widget.NewIcon(g); err != nil {
			t.Fatal(err)
		}
	}
	if &visualid.Glyph(mixtape.Design, icons.Disc3)[0] == &icons.Disc3[0] {
		t.Fatal("cassette icon missing")
	}
}
