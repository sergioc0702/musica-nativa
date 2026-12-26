//go:build !wails

package core

import (
	"musica-nativa/internal/themes/brutalista"
	"musica-nativa/internal/themes/catalog"
	"musica-nativa/internal/themes/mixtape"
	"musica-nativa/internal/themes/terminal"
	"musica-nativa/internal/themes/vaporwave"
)

const NativeBrutalistaDesign = brutalista.Design
const NativeBrutalistaDefaultID = brutalista.DefaultID
const NativeTerminalDesign = terminal.Design
const NativeTerminalDefaultID = terminal.DefaultID
const NativeMixtapeDesign = mixtape.Design
const NativeMixtapeDefaultID = mixtape.DefaultID
const NativeVaporwaveDesign = vaporwave.Design
const NativeVaporwaveDefaultID = vaporwave.DefaultID

func nativeDesignThemes() []Theme { return coreThemes(catalog.NativePalettes()) }
