package standard

import "musica-nativa/internal/domain/themes"

const DefaultID = "aurora-desktop"

func Default() themes.Theme {
	return themes.Theme{ID: DefaultID, Name: "Aurora escritorio", Background: "#151728", Surface: "#29233c", Text: "#f6efff", Muted: "#d0cde8", Accent: "#f4bfea", BuiltIn: true}
}

func Palettes() []themes.Theme {
	return []themes.Theme{

		Nocturno(),
		{ID: "aurora", Name: "Aurora verde", Background: "#111413", Accent: "#7fd1a0", Surface: "#1b201d", Text: "#eef3ef", Muted: "#9aa79f", BuiltIn: true},
		{ID: "cobalto", Name: "Cobalto", Background: "#101218", Accent: "#7aa2ff", Surface: "#1a1d25", Text: "#f0f2f7", Muted: "#9aa1b2", BuiltIn: true},
		Default(),
	}
}

// Nocturno is the existing fallback palette for both presentations.
func Nocturno() themes.Theme {
	return themes.Theme{ID: "nocturno", Name: "Nocturno", Background: "#121214", Accent: "#ff7a59", Surface: "#1d1d21", Text: "#f4f4f6", Muted: "#a1a1aa", BuiltIn: true}
}
