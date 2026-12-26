//go:build !wails

package geometry

import (
	"image"
	"testing"
)

func TestNativePlayerBarGeometryAtSupportedWidths(t *testing.T) {
	for _, w := range []int{900, 960, 1130, 1600, 2560} {
		g := PlayerGeometry(w)
		if g.Left < 120 || g.Center < 250 || g.Right < 180 || g.Left+g.Center+g.Right != w {
			t.Fatalf("player regions overlap or collapse: width=%d geometry=%+v", w, g)
		}
	}
}

func TestNativePlayerControlLayoutFitsSmallAndLargeWindows(t *testing.T) {
	for _, w := range []int{900, 1130, 1600, 2560} {
		c := PlayerControlLayout(w, 466)
		frame := image.Rect(0, 466, w, 466+PlayerHeight)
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

func TestPlayerBalancedLayoutUsesSingleRowWhenWide(t *testing.T) {
	for _, w := range []int{900, 960, 1130, 1199, 1200, 1366, 1600, 1920, 2560} {
		y := 123
		c := PlayerControlLayout(w, y)
		h := PlayerHeightForWidth(w)
		if c.Wide != (w >= 1200) {
			t.Fatalf("incorrect breakpoint at %d", w)
		}
		if c.Wide && h >= PlayerHeight {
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
