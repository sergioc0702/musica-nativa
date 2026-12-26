//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"math"
	"slices"
)

func (u *ui) playbackAction(g ctx, id string, r image.Rectangle, ic []byte, label string, fill ink) bool {
	return u.button(g, id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ic, label, fill)
}

// Common band control for full screen and floating EQ. All edits retain the
// current enabled state and use exactly the same half-decibel quantization.
func (u *ui) eqBandSlider(g ctx, v *widget.Float, band int, gain float64, axis layout.Axis) {
	if v.Update(g) {
		next := math.Round((float64(v.Value)*24-12)*2) / 2
		u.send(func(s *LibraryService) error {
			st := s.NativePlayback()
			if len(st.Equalizer) != 10 {
				return fmt.Errorf("ecualizador no disponible")
			}
			bands := slices.Clone(st.Equalizer)
			bands[band] = next
			s.SetEqualizer(st.EqualizerOn, bands)
			return nil
		})
	} else if !v.Dragging() {
		v.Value = float32((gain + 12) / 24)
	}
	style := material.Slider(u.th, v)
	style.Axis = axis
	style.Color = coral
	style.Layout(g)
}

func eqGain(p PlaybackState, i int) float64 {
	if i >= 0 && i < len(p.Equalizer) {
		return p.Equalizer[i]
	}
	return 0
}

var nativeEQFrequencies = [10]string{"31 Hz", "62 Hz", "125 Hz", "250 Hz", "500 Hz", "1 kHz", "2 kHz", "4 kHz", "8 kHz", "16 kHz"}

func (u *ui) playbackTrackCard(g ctx, x, y, w, h int, t song, eyebrow string, side string) {
	box(g, x, y, w, h, radiusLG, blendTheme(panel, coral, 7))
	art := min(64, h-20)
	u.artRounded(g, x+10, y+(h-art)/2, art, t, 96, radiusMD)
	left := x + art + 22
	end := x + w - 12
	if side != "" && w >= 440 {
		u.playbackAlignedText(g, end-120, y+13, 120, h-26, side, nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
		end -= 132
	}
	eyebrowY, titleY, artistY := y+8, y+27, y+51
	if h < 76 {
		eyebrowY, titleY, artistY = y+2, y+21, y+43
	}
	u.text(g, left, eyebrowY, max(1, end-left), 20, eyebrow, nativeTextStyle{Size: typeMicro, Color: coral, Bold: true})
	u.text(g, left, titleY, max(1, end-left), 24, t.Title, nativeTextStyle{Size: typeTitle, Bold: true})
	u.caption(g, left, artistY, max(1, end-left), 20, t.Artist, muted)
}

func (u *ui) playbackEmpty(g ctx, x, y, w int, title, detail string, ic []byte) {
	box(g, x, y, w, 150, radiusXL, panel)
	icon(g, x+spaceLG, y+spaceLG, 28, ic, coral)
	u.cardTitle(g, x+spaceLG, y+54, w-2*spaceLG, 28, title)
	u.text(g, x+spaceLG, y+82, w-2*spaceLG, 52, detail, nativeTextStyle{Size: typeBody, Color: muted, Lines: 2})
}

func (u *ui) playbackAlignedText(g ctx, x, y, w, h int, value string, st nativeTextStyle) {
	area(g, x, y, w, h, func(g ctx) {
		label := material.Label(u.th, unit.Sp(st.Size), value)
		label.Color = st.Color
		if st.Color.A == 0 {
			label.Color = fg
		}
		if st.Bold {
			label.Font.Weight = font.Bold
		}
		if u.mixtapeChrome || u.vaporwaveChrome {
			label.Font = u.nativeIdentityFont(label.Font, st.Size, st.Bold)
		}
		label.MaxLines = 1
		direction := layout.W
		if st.Align == text.Middle {
			direction = layout.Center
		}
		if st.Align == text.End {
			direction = layout.E
		}
		direction.Layout(g, func(g ctx) dim { g.Constraints.Min = image.Point{}; return label.Layout(g) })
	})
}
