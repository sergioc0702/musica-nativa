//go:build gio

package core

import "musica-nativa/internal/designfamily"

// Native design families are distinct from colors. This permits new palettes
// and custom copies without rewriting the layouts or identifying a theme by RGB.
const NativeBrutalistaDesign = designfamily.Brutalista
const NativeBrutalistaDefaultID = "brutalista-aurora"

func nativeDesignThemes() []Theme {
	palettes := []struct{ id, name, bg, surface, accent, text, muted string }{
		{"aurora", "Aurora industrial", "#120f17", "#1c1822", "#efb9ec", "#f6eff8", "#bfb2ca"},
		{"grafito", "Grafito / Cal", "#111315", "#1c2021", "#d7f764", "#f1f5ee", "#bfc6c2"},
		{"impacto", "Impacto", "#141113", "#21191a", "#f6a76f", "#f8eeea", "#c9b5b7"},
		{"hielo", "Hielo / Acero", "#10151c", "#1b222c", "#9bd5ee", "#edf5fb", "#b7c7d5"},
		{"oxido", "Óxido", "#17110f", "#251b18", "#e8a88d", "#f9f0e8", "#c6b0a7"},
		{"monocromo", "Monocromo", "#111111", "#1b1b1a", "#e6e3dc", "#f2f0ea", "#bdbdb8"},
	}
	out := make([]Theme, 0, len(palettes))
	for _, p := range palettes {
		out = append(out, Theme{ID: "brutalista-" + p.id, Design: NativeBrutalistaDesign, Name: "Brutalista · " + p.name,
			Background: p.bg, Surface: p.surface, Accent: p.accent, Text: p.text, Muted: p.muted, BuiltIn: true})
	}
	out = append(out, nativeTerminalThemes()...)
	out = append(out, nativeMixtapeThemes()...)
	return append(out, nativeVaporwaveThemes()...)
}
