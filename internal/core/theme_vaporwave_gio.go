//go:build gio

package core

import "musica-nativa/internal/designfamily"

const NativeVaporwaveDesign = designfamily.Vaporwave
const NativeVaporwaveDefaultID = "vaporwave-atardecer-rosa"

func nativeVaporwaveThemes() []Theme {
	return []Theme{
		{ID: "vaporwave-atardecer-rosa", Design: NativeVaporwaveDesign, Name: "Vaporwave · Atardecer rosa", Background: "#1d0b33", Surface: "#2a1146", Accent: "#ff71ce", Text: "#fff0fb", Muted: "#d6b3d9", BuiltIn: true},
		{ID: "vaporwave-menta-y-lila", Design: NativeVaporwaveDesign, Name: "Vaporwave · Menta y lila", Background: "#16142e", Surface: "#211e44", Accent: "#05ffa1", Text: "#f0fff9", Muted: "#b6c3d8", BuiltIn: true},
		{ID: "vaporwave-noche-purpura", Design: NativeVaporwaveDesign, Name: "Vaporwave · Noche p├║rpura", Background: "#0d0518", Surface: "#170a2b", Accent: "#b967ff", Text: "#f2e8ff", Muted: "#b4a3cc", BuiltIn: true},
		{ID: "vaporwave-durazno", Design: NativeVaporwaveDesign, Name: "Vaporwave · Durazno", Background: "#2b1424", Surface: "#3a1c30", Accent: "#ffb38a", Text: "#fff3ea", Muted: "#e0c0b8", BuiltIn: true},
		{ID: "vaporwave-oceano", Design: NativeVaporwaveDesign, Name: "Vaporwave · Oc├®ano", Background: "#061a2e", Surface: "#0b2742", Accent: "#01cdfe", Text: "#e8fbff", Muted: "#a3c4d6", BuiltIn: true},
		{ID: "vaporwave-cromo", Design: NativeVaporwaveDesign, Name: "Vaporwave · Cromo", Background: "#e9e6f2", Surface: "#f6f4fb", Accent: "#6b4fd8", Text: "#1f1a33", Muted: "#4f4866", BuiltIn: true},
	}
}
