//go:build !wails

package identity

import (
	"gioui.org/font/gofont"

	"testing"
)

func TestNativeFontFacesOnlyLoadsUsedWeights(t *testing.T) {
	faces := StandardFaces()
	if len(faces) != 3 {
		t.Fatalf("native interface needs 3 faces, loaded %d", len(faces))
	}
	original := gofont.Collection()
	for i, oldIndex := range []int{0, 2, 4} {
		if faces[i].Font != original[oldIndex].Font {
			t.Fatalf("unexpected face %v at %d", faces[i].Font, i)
		}
	}
}
