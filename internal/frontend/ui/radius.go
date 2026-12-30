package ui

import (
	"time"

	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/mixtape"
	"musica-nativa/internal/domain/themes/terminal"
)

func DesignRadius(design string, r int) int {
	if design == brutalista.Design || design == terminal.Design {
		return 0
	}
	if design == mixtape.Design {
		return min(6, r)
	}
	return r
}

var ActiveDesign string

func nativeStyledRadius(r int) int { return DesignRadius(ActiveDesign, r) }

const BrutalistaFrameInterval = 42 * time.Millisecond

const BrutalistaHomeInterval = 66 * time.Millisecond

func BrutalistaMotionAllowed(design, visible, playing, scene, disabled bool) bool {
	return design && visible && playing && scene && !disabled
}
