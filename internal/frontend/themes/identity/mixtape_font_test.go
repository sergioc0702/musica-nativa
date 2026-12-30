package identity

import (
	"testing"

	"gioui.org/font"
)

func TestMixtapeFontFacesForReadableText(t *testing.T) {
	var medium, bold bool
	for _, f := range ForDesign("mixtape").Faces() {
		if f.Font.Typeface == "Bricolage Grotesque" {
			medium = medium || f.Font.Weight == font.Medium
			bold = bold || f.Font.Weight == font.Bold
		}
	}
	if !medium || !bold {
		t.Fatal("missing separate Bricolage body or bold face")
	}
}
