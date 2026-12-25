//go:build gio

package main

import "testing"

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
