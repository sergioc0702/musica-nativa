//go:build gio

package gioapp

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	"testing"
)

func TestNativePlayerBarGeometryAtSupportedWidths(t *testing.T) {
	for _, w := range []int{900, 960, 1130, 1600, 2560} {
		g := nativePlayerGeometry(w)
		if g.left < 120 || g.center < 250 || g.right < 180 || g.left+g.center+g.right != w {
			t.Fatalf("player regions overlap or collapse: width=%d geometry=%+v", w, g)
		}
	}
}
func TestNativePlayerSeekClamps(t *testing.T) {
	cases := []struct {
		fraction float32
		duration int64
		want     int
	}{
		{-1, 1000, 0}, {.5, 1000, 500}, {2, 1000, 1000}, {.5, 0, 0},
	}
	for _, c := range cases {
		if got := nativeSeekTarget(c.fraction, c.duration); got != c.want {
			t.Fatalf("got %d want %d", got, c.want)
		}
	}
}

func TestNativeSeekCommitsOnlyOnRelease(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{bridge: &bridge{jobs: make(chan command, 8)}, th: material.NewTheme(), libraryLoaded: true}
	p := PlaybackState{DurationMs: 100000, PositionMs: 10000}
	frame := func() {
		ops.Reset()
		u.playerSeek(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(500, 100))}, 10, 10, 400, p)
		router.Frame(&ops)
	}
	pointerEvent := func(kind pointer.Kind, x float32) {
		router.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, 27)})
		frame()
	}
	frame()
	pointerEvent(pointer.Press, 100)
	pointerEvent(pointer.Move, 250)
	if len(u.jobs) != 0 {
		t.Fatal("seek fired before release")
	}
	pointerEvent(pointer.Release, 250)
	if len(u.jobs) != 1 {
		t.Fatalf("expected one seek, got %d", len(u.jobs))
	}
	frame()
	if len(u.jobs) != 1 {
		t.Fatal("duplicated seek")
	}
}

func TestNativeNowPlayingArtworkUsesOneDisplaySizedCache(t *testing.T) {
	for _, c := range []struct{ screen, want int }{{100, 320}, {320, 320}, {321, 640}, {640, 640}} {
		if got := nativeNowPlayingBucket(c.screen); got != c.want {
			t.Fatalf("bucket %d => %d", c.screen, got)
		}
	}
	u := &ui{cache: map[coverKey]paint.ImageOp{}}
	u.remember(cover{key: coverKey{"a", 320}})
	u.remember(cover{key: coverKey{"b", 640}})
	if len(u.cache) != 1 {
		t.Fatalf("two full-size artwork entries retained: %d", len(u.cache))
	}
	if _, ok := u.cache[coverKey{"b", 640}]; !ok {
		t.Fatal("latest artwork missing")
	}
}

func TestNativePlayerControlLayoutFitsSmallAndLargeWindows(t *testing.T) {
	for _, w := range []int{900, 1130, 1600, 2560} {
		c := nativePlayerControlLayout(w, 466)
		frame := image.Rect(0, 466, w, 466+nativePlayerHeight)
		for _, r := range []image.Rectangle{c.Track, c.Transport, c.Seek, c.Tools, c.Volume} {
			if !r.In(frame) {
				t.Fatalf("outside player: %v %+v", w, c)
			}
		}
		for i, r := range c.Controls {
			if !r.In(c.Transport) {
				t.Fatalf("transport button outside: %v", r)
			}
			if i > 0 && r.Overlaps(c.Controls[i-1]) {
				t.Fatalf("overlapping transport buttons")
			}
		}
		if c.Track.Overlaps(c.Transport) || c.Transport.Overlaps(c.Tools) || c.Seek.Overlaps(c.Volume) || c.Transport.Overlaps(c.Seek) {
			t.Fatalf("player zones overlap: %+v", c)
		}
	}
}

func TestNativePlayerTimelineClearsWhenNoTrack(t *testing.T) {
	p := PlaybackState{DurationMs: 1000, PositionMs: 500}
	idle := nativeTimelineState(p)
	if idle.DurationMs != 0 || idle.PositionMs != 0 {
		t.Fatalf("idle timeline stale: %+v", idle)
	}
	p.Path = "synthetic"
	active := nativeTimelineState(p)
	if active.DurationMs != 1000 || active.PositionMs != 500 {
		t.Fatalf("active timeline changed")
	}
}

func TestPlayerBalancedLayoutUsesSingleRowWhenWide(t *testing.T) {
	for _, w := range []int{900, 960, 1130, 1199, 1200, 1366, 1600, 1920, 2560} {
		y := 123
		c := nativePlayerControlLayout(w, y)
		h := nativePlayerHeightForWidth(w)
		if c.Wide != (w >= 1200) {
			t.Fatalf("incorrect breakpoint at %d", w)
		}
		if c.Wide && h >= nativePlayerHeight {
			t.Fatal("wide row should be more compact")
		}
		outer := image.Rect(0, y, w, y+h)
		if !c.Bar.In(outer) {
			t.Fatalf("bar outside %v", c.Bar)
		}
		for i, r := range []image.Rectangle{c.Track, c.Transport, c.Timeline, c.Tools, c.Volume} {
			if r.Empty() || !r.In(c.Bar) {
				t.Fatalf("group %d out of bar %d: %+v", i, w, c)
			}
			if c.Wide && (r.Min.Y+r.Max.Y)/2 != (c.Bar.Min.Y+c.Bar.Max.Y)/2 {
				t.Fatalf("wide group not centered: %v", r)
			}
		}
		groups := []image.Rectangle{c.Track, c.Transport, c.Timeline, c.Tools, c.Volume}
		for i, r := range groups {
			for _, other := range groups[:i] {
				if r.Overlaps(other) {
					t.Fatalf("overlap width %d: %+v", w, c)
				}
			}
		}
		for _, r := range []image.Rectangle{c.Artwork, c.TrackCopy, c.Favorite} {
			if !r.In(c.Track) {
				t.Fatalf("track region overflow %+v", c)
			}
		}
		if c.Artwork.Overlaps(c.TrackCopy) || c.TrackCopy.Overlaps(c.Favorite) {
			t.Fatal("overlapping track metadata")
		}
		for _, r := range []image.Rectangle{c.Elapsed, c.Seek, c.Duration} {
			if !r.In(c.Timeline) || r.Empty() {
				t.Fatalf("timeline region overflow %+v", c)
			}
		}
		if c.Seek.Dx() < 100 || c.Elapsed.Overlaps(c.Seek) || c.Seek.Overlaps(c.Duration) {
			t.Fatalf("unusable seek %+v", c)
		}
		if c.VolumeMute.Overlaps(c.VolumeSlider) || c.VolumeSlider.Overlaps(c.VolumeValue) || c.VolumeSlider.Dx() < 62 {
			t.Fatalf("volume controls overlap %+v", c)
		}
		for _, r := range []image.Rectangle{c.VolumeMute, c.VolumeSlider, c.VolumeValue} {
			if !r.In(c.Volume) {
				t.Fatalf("volume out of bounds %+v", c)
			}
		}
		for i, r := range c.ToolButtons {
			if !r.In(c.Tools) || r.Dx() < 30 || (i > 0 && r.Overlaps(c.ToolButtons[i-1])) {
				t.Fatalf("tools out of bounds %+v", c)
			}
		}
	}
}
