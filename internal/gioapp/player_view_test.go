//go:build !wails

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
