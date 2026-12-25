//go:build gio

package gioapp

import (
	"image"
	"testing"
)

func TestPlaybackActionCells(t *testing.T) {
	for _, w := range []int{284, 340, 430, 560, 778, 958, 1300} {
		for _, n := range []int{2, 3, 4, 5, 10} {
			rect := image.Rect(0, 10, w, 48)
			cells := nativeActionCells(rect, n, 6)
			if len(cells) != n {
				t.Fatal("wrong count")
			}
			for i, c := range cells {
				if !c.In(rect) || c.Empty() {
					t.Fatalf("outside: %v %v", rect, c)
				}
				if i > 0 && c.Min.X-cells[i-1].Max.X != 6 {
					t.Fatalf("gap: %v", cells)
				}
			}
			if cells[n-1].Max.X != w {
				t.Fatalf("unused space: %v", cells)
			}
		}
	}
}
func TestNativeLyricRowGeometry(t *testing.T) {
	for _, w := range []int{284, 340, 500, 958} {
		for _, synced := range []bool{false, true} {
			c := nativeLyricRowGeometry(w, 72, synced)
			if !c.Copy.In(c.Card) || c.Copy.Dx() < 100 || c.Copy.Min.Y < 6 || c.Copy.Max.Y > c.Card.Max.Y-6 {
				t.Fatalf("bad copy: %+v", c)
			}
			if synced && (c.Time.Empty() || !c.Time.In(c.Card) || c.Time.Overlaps(c.Copy)) {
				t.Fatalf("time overlap: %+v", c)
			}
			if !synced && !c.Time.Empty() {
				t.Fatal("plain lyric has timestamp slot")
			}
		}
	}
}
func TestNativeEQScaleGeometry(t *testing.T) {
	for _, w := range []int{570, 600, 958, 1300} {
		q := nativeEQScaleGeometry(w, 240)
		if q.Plot.Empty() || q.Plot.Min.Y >= q.Plot.Max.Y {
			t.Fatal(q)
		}
		if q.GainY(12) != q.Plot.Min.Y || q.GainY(-12) != q.Plot.Max.Y || q.GainY(0) != (q.Plot.Min.Y+q.Plot.Max.Y)/2 {
			t.Fatal("scale inverted")
		}
		for i, c := range q.Bands {
			if !c.In(q.Plot) || c.Dx() < 36 {
				t.Fatalf("invalid band %d: %+v", i, c)
			}
			if i > 0 && c.Overlaps(q.Bands[i-1]) {
				t.Fatal("overlap")
			}
		}
	}
}

func TestNativeTimingWorkspaceBounds(t *testing.T) {
	for _, size := range []image.Point{image.Pt(569, 331), image.Pt(778, 320), image.Pt(958, 650), image.Pt(1300, 700)} {
		q := nativeTimingWorkspaceGeometry(size.X, size.Y)
		all := []image.Rectangle{q.Status, q.Controls, q.Lines, q.Footer}
		outer := image.Rectangle{Max: size}
		for i, r := range all {
			if r.Empty() || !r.In(outer) {
				t.Fatalf("section outside %v: %+v", size, q)
			}
			for _, previous := range all[:i] {
				if r.Overlaps(previous) {
					t.Fatalf("overlap %v: %+v", size, q)
				}
			}
		}
		if q.Wide != (size.X >= 900 && size.Y >= 420) {
			t.Fatal("bad breakpoint")
		}
		if q.Wide && q.Controls.Dx() < 520 {
			t.Fatal("control pane too narrow")
		}
	}
}

func TestNativeQueueHeaderGeometryLeavesRowsVisible(t *testing.T) {
	for _, h := range []int{322, 450, 663} {
		q := nativeQueueHeaderGeometry(778, h)
		if q.Card.Overlaps(q.Note) || q.Note.Overlaps(q.Actions) || q.Actions.Overlaps(q.Table) || q.Table.Dy() < 165 {
			t.Fatalf("crowded queue at height %d: %+v", h, q)
		}
		if h < 400 && !q.Title.Empty() {
			t.Fatal("redundant title occupies compact layout")
		}
	}
}

func TestNativeQueueHeaderUsesExactOccurrence(t *testing.T) {
	rows := []song{{ID: "a", Path: "path-a"}, {ID: "b", Path: "path-b"}, {ID: "a", Path: "path-a"}}
	got, at := nativeQueueHeaderTrack(rows, "path-a", 2, 3)
	if got.ID != "a" || at != 2 {
		t.Fatalf("picked wrong duplicate occurrence: %v %d", got, at)
	}
	_, at = nativeQueueHeaderTrack(rows, "path-a", 1, 3)
	if at != -1 {
		t.Fatal("reported stale queue position")
	}
}
