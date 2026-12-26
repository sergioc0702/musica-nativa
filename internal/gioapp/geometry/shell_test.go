//go:build !wails

package geometry

import (
	"testing"
)

func TestNativeShellGeometry(t *testing.T) {
	for _, w := range []int{900, 960, 1130, 1600, 2560} {
		for _, collapse := range []bool{false, true} {
			for _, right := range []int{-1, 0, 1} {
				l, r := ShellGeometry(w, collapse, right)
				if l < 60 || r < 0 || w-l-r < 500 {
					t.Fatalf("shell width %d: %d,%d", w, l, r)
				}
			}
		}
	}
}
