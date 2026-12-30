package identity

import (
	"testing"

	"gioui.org/font/gofont"

	"musica-nativa/internal/domain/themes/family"
)

func TestFamilyFacesReuseStandardFallback(t *testing.T) {
	standard := ForDesign(designfamily.Standard).Faces()
	for _, design := range []string{designfamily.Brutalista, designfamily.Mixtape, designfamily.Terminal, designfamily.Vaporwave} {
		identity := ForDesign(design)
		faces := identity.Faces()
		if len(faces) <= len(standard) || &faces[0] != &identity.Faces()[0] {
			t.Fatalf("%s must load its own faces once", design)
		}
		fallback := faces[len(faces)-len(standard):]
		for i, want := range standard {
			if fallback[i].Font != want.Font || fallback[i].Face != want.Face {
				t.Fatalf("%s does not reuse standard fallback face %d", design, i)
			}
		}
	}
}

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
