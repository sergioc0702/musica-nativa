//go:build !wails

package catalog

import (
	"musica-nativa/internal/themes"
	"musica-nativa/internal/themes/standard"
)

func BuiltIn() []themes.Theme { return append(standard.Palettes(), NativePalettes()...) }
