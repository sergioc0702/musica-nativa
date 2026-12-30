// Package catalog aggregates palette data. No renderer or core dependency.
package catalog

import (
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/mixtape"
	"musica-nativa/internal/domain/themes/terminal"
	"musica-nativa/internal/domain/themes/vaporwave"
)

func NativePalettes() []themes.Theme {
	out := brutalista.Palettes()
	out = append(out, terminal.Palettes()...)
	out = append(out, mixtape.Palettes()...)
	return append(out, vaporwave.Palettes()...)
}
