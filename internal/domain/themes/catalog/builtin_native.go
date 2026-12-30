package catalog

import (
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/standard"
)

func BuiltIn() []themes.Theme { return append(standard.Palettes(), NativePalettes()...) }
