//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	"slices"
)

type nativePreset struct {
	id, name string
	bands    []float64
}

var nativeEQPresets = []nativePreset{
	{"flat", "Plano", []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
	{"bass", "Graves", []float64{6, 5.5, 4.5, 3, 1, 0, 0, 0, 0, 0}},
	{"treble", "Agudos", []float64{0, 0, 0, 0, 0, .5, 1.5, 3, 4.5, 5.5}},
	{"vocal", "Voz", []float64{-2, -2, -1, 0, 1.5, 3, 3.5, 2.5, 1, 0}},
	{"rock", "Rock", []float64{4.5, 3.5, 2, .5, -1, -1, .5, 2, 3.5, 4.5}},
	{"pop", "Pop", []float64{-1, 0, 1.5, 3, 3.5, 2.5, 1, 0, -.5, -1}},
	{"electronic", "Electrónica", []float64{5, 4.5, 2.5, 0, -1.5, -.5, 1, 2.5, 3.5, 4}},
	{"jazz", "Jazz", []float64{3, 2, 1, 1.5, -1, -1, 0, 1, 2, 3}},
	{"classical", "Clásica", []float64{3.5, 2.5, 1.5, 1, -.5, -.5, 0, 1.5, 2.5, 3}},
	{"acoustic", "Acústico", []float64{3, 2.5, 2, 1, 1.5, 1.5, 2, 2.5, 2, 1.5}},
}

func nativeEQPreset(id string) []float64 {
	for _, p := range nativeEQPresets {
		if p.id == id {
			return slices.Clone(p.bands)
		}
	}
	return nil
}
func (u *ui) setNativePreset(id string) {
	bands := nativeEQPreset(id)
	if bands == nil {
		return
	}
	u.send(func(s *LibraryService) error { s.SetEqualizer(true, bands); return nil })
}

func nativeEQPresetName(bands []float64) string {
	for _, preset := range nativeEQPresets {
		if slices.Equal(preset.bands, bands) {
			return preset.name
		}
	}
	return "Personalizado"
}
func (u *ui) equalizerPanel(g ctx, x, y, w, h int, p PlaybackState) {
	current := nativeEQPresetName(p.Equalizer)
	box(g, x, y, w, 64, radiusLG, panel)
	icon(g, x+14, y+20, 24, icons.SlidersHorizontal, coral)
	u.cardTitle(g, x+50, y+6, max(1, w-300), 26, "Ecualizador")
	state := "Desactivado"
	label := "Activar"
	tone := line
	if p.EqualizerOn {
		state = "Activo"
		label = "Desactivar"
		tone = active
	}
	u.caption(g, x+50, y+33, max(1, w-300), 22, state+" · "+current, muted)
	cells := geom.ActionCells(image.Rect(x+w-242, y+13, x+w-12, y+51), 2, 8)
	if u.playbackAction(g, "eq-enable", cells[0], nil, label, tone) {
		u.send(func(s *LibraryService) error {
			st := s.NativePlayback()
			s.SetEqualizer(!st.EqualizerOn, st.Equalizer)
			return nil
		})
	}
	if u.playbackAction(g, "eq-reset", cells[1], nil, "Restablecer", line) {
		u.send(func(s *LibraryService) error {
			st := s.NativePlayback()
			s.SetEqualizer(st.EqualizerOn, make([]float64, 10))
			return nil
		})
	}
	y0 := y
	y += 76
	u.cardTitle(g, x, y, w-110, 26, "Preajustes")
	if u.button(g, "eq-return", x+w-102, y, 102, 28, icons.ArrowLeft, "Ajustes", ink{}) {
		u.navigate("Ajustes")
	}
	y += 32
	cols := 5
	if w < 600 {
		cols = 3
	}
	for i, preset := range nativeEQPresets {
		cells := geom.ActionCells(image.Rect(x, y+i/cols*38, x+w, y+i/cols*38+32), cols, 6)
		fill := surfaceRaised()
		if preset.name == current {
			fill = active
		}
		if u.playbackAction(g, "eq-preset-"+preset.id, cells[i%cols], nil, preset.name, fill) {
			u.setNativePreset(preset.id)
		}
	}
	y += (len(nativeEQPresets)+cols-1)/cols*38 + 8
	remaining := y0 + h - y
	if w >= 570 && remaining >= 184 {
		u.nativeEQGraph(g, x, y, w, remaining, p)
		return
	}
	area(g, x, y, w, max(0, remaining), func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, 10, func(g ctx, i int) dim {
			rowW := w - 14
			box(g, 0, 2, rowW, 40, radiusMD, panel)
			gain := eqGain(p, i)
			u.text(g, 10, 0, 72, 44, nativeEQFrequencies[i], nativeTextStyle{Size: typeUI, Bold: true})
			area(g, 84, 0, rowW-160, 44, func(g ctx) { u.eqBandSlider(g, &u.eqSliders[i], i, gain, layout.Horizontal) })
			u.playbackAlignedText(g, rowW-70, 0, 60, 44, fmt.Sprintf("%+.1f dB", gain), nativeTextStyle{Size: typeCaption, Color: coral, Align: text.End})
			return dim{Size: image.Pt(px(g, rowW), px(g, 46))}
		})
	})
}

func (u *ui) nativeEQGraph(g ctx, x, y, w, h int, p PlaybackState) {
	box(g, x, y, w, h, radiusLG, panel)
	q := geom.EQScaleGeometry(w, h)
	for _, gain := range []float64{12, 6, 0, -6, -12} {
		yy := y + q.GainY(gain)
		c := line
		if gain == 0 {
			c = lineStrong()
		}
		box(g, x+q.Plot.Min.X, yy, q.Plot.Dx(), 1, 0, c)
		u.playbackAlignedText(g, x+4, yy-10, 34, 20, fmt.Sprintf("%+g", gain), nativeTextStyle{Size: typeMicro, Color: muted, Align: text.End})
	}
	for i, r := range q.Bands {
		gain := eqGain(p, i)
		c := muted
		if gain != 0 {
			c = coral
		}
		u.playbackAlignedText(g, x+r.Min.X, y+5, r.Dx(), 27, fmt.Sprintf("%+.1f dB", gain), nativeTextStyle{Size: typeMicro, Color: c, Bold: true, Align: text.Middle})
		sliderW := min(38, r.Dx())
		area(g, x+r.Min.X+(r.Dx()-sliderW)/2, y+r.Min.Y, sliderW, r.Dy(), func(g ctx) {
			u.eqBandSlider(g, &u.eqSliders[i], i, gain, layout.Vertical)
		})
		u.playbackAlignedText(g, x+r.Min.X, y+r.Max.Y+8, r.Dx(), 30, nativeEQFrequencies[i], nativeTextStyle{Size: typeCaption, Color: fg, Align: text.Middle})
	}
}
