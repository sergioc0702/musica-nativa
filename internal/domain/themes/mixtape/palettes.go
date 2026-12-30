package mixtape

import (
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/family"
)

const Design = designfamily.Mixtape
const DefaultID = "mixtape-ahumado"

func Palettes() []themes.Theme {
	return []themes.Theme{
		{ID: "mixtape-ahumado", Design: Design, Name: "Mixtape · Ahumado", Background: "#1b1a1d", Surface: "#312f32", Accent: "#d46d5e", Text: "#f3f0ea", Muted: "#c2bdb2", BuiltIn: true},
		{ID: "mixtape-naranja", Design: Design, Name: "Mixtape · Naranja", Background: "#f3a56b", Surface: "#e59f69", Accent: "#083e40", Text: "#1f1208", Muted: "#29180b", BuiltIn: true},
		{ID: "mixtape-cinta-azul", Design: Design, Name: "Mixtape · Cinta azul", Background: "#142d73", Surface: "#294080", Accent: "#6fe3d0", Text: "#f2f4fb", Muted: "#c3cdec", BuiltIn: true},
		{ID: "mixtape-menta", Design: Design, Name: "Mixtape · Menta", Background: "#65cbbd", Surface: "#62c0b3", Accent: "#47432f", Text: "#091a18", Muted: "#0b221f", BuiltIn: true},
		{ID: "mixtape-chicle", Design: Design, Name: "Mixtape · Chicle", Background: "#ff9bc1", Surface: "#ef92b7", Accent: "#114b47", Text: "#25091c", Muted: "#310e25", BuiltIn: true},
		{ID: "mixtape-uva", Design: Design, Name: "Mixtape · Uva", Background: "#3c1a6e", Surface: "#4e2f7d", Accent: "#ffb400", Text: "#f3ecff", Muted: "#cfc0ea", BuiltIn: true},
	}
}
