//go:build !wails

package gioapp

import (
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"strings"
	"testing"
)

func TestNativeFittedTitleAvoidsCroppedSecondLine(t *testing.T) {
	for _, design := range []string{"", "brutalista", "terminal"} {
		u := &ui{th: material.NewTheme()}
		u.applyNativeIdentity(design)
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			g := layout.Context{Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}}
			for _, width := range []int{190, 275, 410, 515} {
				for _, height := range []int{43, 66, 84} {
					for _, title := range []string{"$UELTA GATITA $UELTA", "LARGUÍSIMO TÍTULO CON MUCHAS PALABRAS", strings.Repeat("É", 80)} {
						st := u.nativeFitTitle(g, width, height, title, 42)
						fits, _ := u.nativeTitleFits(g, width, height, title, st)
						if !fits || st.Size < 12 || st.Lines < 1 || st.Lines > 2 {
							t.Fatalf("%s %.2f %dx%d: clipped title %q (%+v)", design, scale, width, height, title, st)
						}
					}
				}
			}
			title := "$UELTA GATITA $UELTA"
			st := u.nativeFitTitle(g, 515, 84, title, 42)
			fits, complete := u.nativeTitleFits(g, 515, 84, title, st)
			if !fits || !complete {
				t.Fatalf("%s %.2f: ordinary song title must fit fully", design, scale)
			}
		}
	}
}
