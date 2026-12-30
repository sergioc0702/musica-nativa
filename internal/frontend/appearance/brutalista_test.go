package appearance

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/domain/themes/standard"
	"musica-nativa/internal/frontend/scenes"
	brutalistagio "musica-nativa/internal/frontend/themes/brutalista"
	"musica-nativa/internal/frontend/ui"
)

func TestBrutalistaThemeIdentityIndependentOfColors(t *testing.T) {
	var chosen ui.Theme
	for _, th := range catalog.BuiltIn() {
		if th.ID == brutalista.DefaultID {
			chosen = th
			break
		}
	}
	if chosen.ID == "" || !ui.UsesBrutalista(chosen) {
		t.Fatal("missing brutalista identity")
	}
	copied := Duplicate(chosen)
	copied.Accent = "#abcdef"
	if !ui.UsesBrutalista(copied) || copied.BuiltIn {
		t.Fatal("lost design on copy")
	}
	if ui.UsesBrutalista(standard.Default()) {
		t.Fatal("Aurora changed")
	}
	if ui.DesignRadius(brutalista.Design, 16) != 0 || ui.DesignRadius("", 16) != 16 {
		t.Fatal("radius leaked between families")
	}
}

func TestBrutalistaGeometryBounds(t *testing.T) {
	for _, w := range []int{320, 450, 650, 760, 960, 1340} {
		h := brutalistagio.HeroGeometry(w)
		for _, r := range []image.Rectangle{h.Copy, h.Stage, h.Eyebrow, h.Title, h.Detail, h.Play, h.Scene, h.Art, h.Signal} {
			if r.Empty() || !r.In(h.Card) {
				t.Fatalf("hero %d %v outside %v", w, r, h.Card)
			}
		}
		if h.Copy.Overlaps(h.Stage) || h.Play.Overlaps(h.Scene) || h.Art.Overlaps(h.Signal) || h.Title.Overlaps(h.Detail) {
			t.Fatalf("overlap %+v", h)
		}
		for _, height := range []int{260, 310, 520, 680} {
			s := brutalistagio.SceneGeometry(w, height)
			for _, r := range []image.Rectangle{s.Header, s.Art, s.Copy, s.Count, s.Title, s.Detail, s.Time, s.Signal} {
				if r.Empty() || !r.In(s.Card) {
					t.Fatalf("scene %dx%d %v outside %v", w, height, r, s.Card)
				}
			}
			if s.Art.Overlaps(s.Copy) || s.Art.Overlaps(s.Signal) || s.Count.Overlaps(s.Title) || s.Title.Overlaps(s.Detail) || s.Detail.Overlaps(s.Time) {
				t.Fatalf("scene overlap %+v", s)
			}
		}
	}
}

func TestBrutalistaAnimationGate(t *testing.T) {
	if ui.BrutalistaFrameInterval < time.Second/30 {
		t.Fatal("animation exceeds 30 FPS")
	}
	for _, c := range []struct {
		design, visible, playing, scene, disabled bool
		want                                      bool
	}{
		{true, true, true, true, false, true}, {false, true, true, true, false, false},
		{true, false, true, true, false, false}, {true, true, false, true, false, false},
		{true, true, true, false, false, false}, {true, true, true, true, true, false},
	} {
		if ui.BrutalistaMotionAllowed(c.design, c.visible, c.playing, c.scene, c.disabled) != c.want {
			t.Fatalf("gate: %+v", c)
		}
	}
}

func TestBrutalistaSegmentsBounded(t *testing.T) {
	for _, w := range []int{1, 8, 20, 89, 331, 500} {
		cells, n := brutalistagio.Segments(w)
		if n <= 0 || n > 32 {
			t.Fatalf("segments at %d: %d", w, n)
		}
		for i, r := range cells[:n] {
			if r.Dx() < 1 || r.Min.X < 0 || r.Max.X > w || (i > 0 && r.Overlaps(cells[i-1])) {
				t.Fatalf("bad segment %v at %d", r, w)
			}
		}
	}
}

func TestBrutalistaSceneVisibilityAndBucket(t *testing.T) {
	u := &ui.State{BrutalistaChrome: true, WindowActive: true, Page: "Inicio"}
	p := ui.PlaybackState{Path: "fixture", IsPlaying: true}
	if !scenes.BrutalistaSignalActive(u, p) {
		t.Fatal("visible playing hero has no motion")
	}
	u.Home.List.Position.First = 1
	if scenes.BrutalistaSignalActive(u, p) {
		t.Fatal("offscreen hero kept motion")
	}
	u.Page = "Escena"
	if !scenes.BrutalistaSignalActive(u, p) {
		t.Fatal("visible scene has no motion")
	}
	u.WindowActive = false
	if scenes.BrutalistaSignalActive(u, p) {
		t.Fatal("background kept motion")
	}
	u.WindowActive = true
	u.Library.AnimationsDisabled = true
	if scenes.BrutalistaSignalActive(u, p) {
		t.Fatal("disabled motion still active")
	}
	m := unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}
	if scenes.BrutalistaCoverBucket("Escena", m) != 640 || scenes.BrutalistaCoverBucket("Inicio", m) != 320 {
		t.Fatal("unexpected bounded cover bucket")
	}
}

func TestBrutalistaSignalSchedulesOnlyNecessaryFrames(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		page                             string
		playing, visible, disabled, want bool
		dt                               time.Duration
	}{
		{"Inicio", true, true, false, true, ui.BrutalistaHomeInterval},
		{"Escena", true, true, false, true, ui.BrutalistaFrameInterval},
		{"Escena", false, true, false, false, 0},
		{"Escena", true, false, false, false, 0},
		{"Escena", true, true, true, false, 0},
		{"Canciones", true, true, false, false, 0},
	} {
		var router input.Router
		var ops op.Ops
		u := &ui.State{BrutalistaChrome: true, WindowActive: c.visible, Page: c.page}
		u.Library.AnimationsDisabled = c.disabled
		p := ui.PlaybackState{Path: "fixture", IsPlaying: c.playing}
		g := ui.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now, Constraints: layout.Exact(image.Pt(320, 40))}
		scenes.DrawBrutalistaSignal(u, g, image.Rect(0, 0, 300, 38), p, 24)
		router.Frame(&ops)
		at, ok := router.WakeupTime()
		if ok != c.want || (ok && !at.Equal(now.Add(c.dt))) {
			t.Fatalf("unexpected frame request for %+v: %v at %s", c, ok, at)
		}
	}
}
