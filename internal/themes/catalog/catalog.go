// Package catalog aggregates palette data. No renderer or core dependency.
package catalog

import (
	"musica-nativa/internal/themes"
	"musica-nativa/internal/themes/brutalista"
	"musica-nativa/internal/themes/mixtape"
	"musica-nativa/internal/themes/terminal"
	"musica-nativa/internal/themes/vaporwave"
)

func NativePalettes() []themes.Theme {
	out := brutalista.Palettes()
	out = append(out, terminal.Palettes()...)
	out = append(out, mixtape.Palettes()...)
	return append(out, vaporwave.Palettes()...)
}
