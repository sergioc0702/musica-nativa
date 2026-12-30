package ui

import (
	"fmt"
	"image"
	"math"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/palette"
)

func NowPlayingStatus(p PlaybackState, cur Song) string {
	if p.Path != "" {
		if p.IsPlaying {
			return "Sonando"
		}
		return "En pausa"
	}
	if cur.ID != "" {
		return "Seleccionada"
	}
	return "En espera"
}

func NowPlayingFileInfo(t Song) string {
	var parts []string
	if format := strings.TrimSpace(t.Format); format != "" {
		parts = append(parts, strings.ToUpper(strings.TrimPrefix(format, ".")))
	}
	if t.Year > 0 {
		parts = append(parts, fmt.Sprint(t.Year))
	}
	if t.SizeBytes > 0 {
		parts = append(parts, fmt.Sprintf("%.1f MiB", float64(t.SizeBytes)/(1<<20)))
	}
	return strings.Join(parts, " · ")
}

func (u *State) PlaybackAction(g Context, id string, r image.Rectangle, ic []byte, label string, fill Ink) bool {
	return u.Button(g, id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ic, label, fill)
}

// Common band control for full screen and floating EQ. All edits retain the
// current enabled state and use exactly the same half-decibel quantization.
func (u *State) EQBandSlider(g Context, v *widget.Float, band int, gain float64, axis layout.Axis) {
	if v.Update(g) {
		next := math.Round((float64(v.Value)*24-12)*2) / 2
		u.Send(func(s Service) error {
			return s.SetEqualizerBand(band, next)
		})
	} else if !v.Dragging() {
		v.Value = float32((gain + 12) / 24)
	}
	style := material.Slider(u.Material, v)
	style.Axis = axis
	style.Color = Coral
	style.Layout(g)
}

func EQGain(p PlaybackState, i int) float64 {
	if i >= 0 && i < len(p.Equalizer) {
		return p.Equalizer[i]
	}
	return 0
}

var EQFrequencies = [10]string{"31 Hz", "62 Hz", "125 Hz", "250 Hz", "500 Hz", "1 kHz", "2 kHz", "4 kHz", "8 kHz", "16 kHz"}

func (u *State) PlaybackTrackCard(g Context, x, y, w, h int, t Song, eyebrow string, side string) {
	Box(g, x, y, w, h, RadiusLG, palette.BlendTheme(Panel, Coral, 7))
	art := min(64, h-20)
	u.ArtRounded(g, x+10, y+(h-art)/2, art, t, 96, RadiusMD)
	left := x + art + 22
	end := x + w - 12
	if side != "" && w >= 440 {
		u.PlaybackAlignedText(g, end-120, y+13, 120, h-26, side, TextStyle{Size: TypeCaption, Color: Muted, Align: text.End})
		end -= 132
	}
	eyebrowY, titleY, artistY := y+8, y+27, y+51
	if h < 76 {
		eyebrowY, titleY, artistY = y+2, y+21, y+43
	}
	u.Text(g, left, eyebrowY, max(1, end-left), 20, eyebrow, TextStyle{Size: TypeMicro, Color: Coral, Bold: true})
	u.Text(g, left, titleY, max(1, end-left), 24, t.Title, TextStyle{Size: TypeTitle, Bold: true})
	u.Caption(g, left, artistY, max(1, end-left), 20, t.Artist, Muted)
}

func (u *State) PlaybackEmpty(g Context, x, y, w int, title, detail string, ic []byte) {
	Box(g, x, y, w, 150, RadiusXL, Panel)
	Icon(g, x+SpaceLG, y+SpaceLG, 28, ic, Coral)
	u.CardTitle(g, x+SpaceLG, y+54, w-2*SpaceLG, 28, title)
	u.Text(g, x+SpaceLG, y+82, w-2*SpaceLG, 52, detail, TextStyle{Size: TypeBody, Color: Muted, Lines: 2})
}

func (u *State) PlaybackAlignedText(g Context, x, y, w, h int, value string, st TextStyle) {
	Area(g, x, y, w, h, func(g Context) {
		label := material.Label(u.Material, unit.Sp(st.Size), value)
		label.Color = st.Color
		if st.Color.A == 0 {
			label.Color = Foreground
		}
		if st.Bold {
			label.Font.Weight = font.Bold
		}
		if u.MixtapeChrome || u.VaporwaveChrome {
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
		direction.Layout(g, func(g Context) Dimensions { g.Constraints.Min = image.Point{}; return label.Layout(g) })
	})
}

func Clock(s int) string { return fmt.Sprintf("%d:%02d", s/60, s%60) }

func NowPlayingBucket(pixels int) int {
	if pixels <= 320 {
		return 320
	}
	return 640
}
