//go:build !wails

package gioapp

import (
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"musica-nativa/internal/core"
	brutalistagio "musica-nativa/internal/themes/brutalista/gio"
	"testing"
	"time"
)

func TestBrutalistaThemeIdentityIndependentOfColors(t *testing.T) {
	var chosen Theme
	for _, th := range core.NativeBuiltInThemes() {
		if th.ID == core.NativeBrutalistaDefaultID {
			chosen = th
			break
		}
	}
	if chosen.ID == "" || !nativeUsesBrutalista(chosen) {
		t.Fatal("missing brutalista identity")
	}
	copied := duplicateNativeTheme(chosen)
	copied.Accent = "#abcdef"
	if !nativeUsesBrutalista(copied) || copied.BuiltIn {
		t.Fatal("lost design on copy")
	}
	if nativeUsesBrutalista(core.NativeAuroraTheme()) {
		t.Fatal("Aurora changed")
	}
	if nativeDesignRadius(core.NativeBrutalistaDesign, 16) != 0 || nativeDesignRadius("", 16) != 16 {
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
	if nativeBrutalistaFrameInterval < time.Second/30 {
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
		if nativeBrutalistaMotionAllowed(c.design, c.visible, c.playing, c.scene, c.disabled) != c.want {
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
	u := &ui{brutalistaChrome: true, windowActive: true, page: "Inicio"}
	p := PlaybackState{Path: "fixture", IsPlaying: true}
	if !u.brutalistaSignalActive(p) {
		t.Fatal("visible playing hero has no motion")
	}
	u.homeList.Position.First = 1
	if u.brutalistaSignalActive(p) {
		t.Fatal("offscreen hero kept motion")
	}
	u.page = "Escena"
	if !u.brutalistaSignalActive(p) {
		t.Fatal("visible scene has no motion")
	}
	u.windowActive = false
	if u.brutalistaSignalActive(p) {
		t.Fatal("background kept motion")
	}
	u.windowActive = true
	u.library.AnimationsDisabled = true
	if u.brutalistaSignalActive(p) {
		t.Fatal("disabled motion still active")
	}
	m := unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5}
	if nativeBrutalistaCoverBucket("Escena", m) != 640 || nativeBrutalistaCoverBucket("Inicio", m) != 320 {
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
		{"Inicio", true, true, false, true, nativeBrutalistaHomeInterval},
		{"Escena", true, true, false, true, nativeBrutalistaFrameInterval},
		{"Escena", false, true, false, false, 0},
		{"Escena", true, false, false, false, 0},
		{"Escena", true, true, true, false, 0},
		{"Canciones", true, true, false, false, 0},
	} {
		var router input.Router
		var ops op.Ops
		u := ui{brutalistaChrome: true, windowActive: c.visible, page: c.page}
		u.library.AnimationsDisabled = c.disabled
		p := PlaybackState{Path: "fixture", IsPlaying: c.playing}
		g := ctx{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: now, Constraints: layout.Exact(image.Pt(320, 40))}
		u.drawBrutalistaSignal(g, image.Rect(0, 0, 300, 38), p, 24)
		router.Frame(&ops)
		at, ok := router.WakeupTime()
		if ok != c.want || (ok && !at.Equal(now.Add(c.dt))) {
			t.Fatalf("unexpected frame request for %+v: %v at %s", c, ok, at)
		}
	}
}
