//go:build !wails

package geometry

import (
	"testing"
)

func TestNativeCardGrid(t *testing.T) {
	for _, w := range []int{1, 320, 520, 800, 1200, 2200} {
		for _, n := range []int{0, 1, 2, 17, 240} {
			cols, tile, rows := CardGrid(w, n, 168)
			if cols < 1 || tile < 1 || cols*tile+(cols-1)*SpaceMD > w || rows != (n+cols-1)/cols {
				t.Fatalf("grid %d %d => %d %d %d", w, n, cols, tile, rows)
			}
		}
	}
}
