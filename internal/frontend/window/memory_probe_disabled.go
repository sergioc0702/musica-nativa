//go:build !gio_memprobe

package window

import "musica-nativa/internal/frontend/ui"

func nativeMemoryProbe(*ui.State, string, int) any { return nil }
