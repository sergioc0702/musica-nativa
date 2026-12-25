//go:build !gio

package main

import (
	"embed"
	"musica-nativa/internal/core"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() { core.RunWails(assets) }
