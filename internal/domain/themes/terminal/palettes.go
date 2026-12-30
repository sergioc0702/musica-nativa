package terminal

import (
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/family"
)

const Design = designfamily.Terminal
const DefaultID = "terminal-fosforo"

func Palettes() []themes.Theme {
	palettes := []struct{ id, name, bg, surface, accent, text, muted string }{
		{"fosforo", "Fósforo", "#04140a", "#072410", "#33ff66", "#c8ffd4", "#86c79a"},
		{"ambar", "Ámbar", "#140c02", "#241702", "#ffb000", "#ffe08a", "#c8a862"},
		{"azul-clasico", "Azul clásico", "#012456", "#123261", "#ffff00", "#eeedf0", "#b6c9e5"},
		{"negro", "Negro", "#0c0c0c", "#191919", "#f9f1a5", "#dddddd", "#aaa9a5"},
		{"papel", "Papel", "#f7f5ee", "#e8e6e1", "#a13a00", "#1f2430", "#565b65"},
		{"purpura", "Púrpura", "#1e1033", "#2c1e41", "#ff9ee8", "#e8def8", "#c4b7df"},
	}
	out := make([]themes.Theme, 0, len(palettes))
	for _, p := range palettes {
		out = append(out, themes.Theme{ID: "terminal-" + p.id, Design: Design, Name: "Terminal · " + p.name, Background: p.bg, Surface: p.surface, Accent: p.accent, Text: p.text, Muted: p.muted, BuiltIn: true})
	}
	return out
}
