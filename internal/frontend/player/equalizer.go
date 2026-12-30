package player

import (
	"fmt"
	"image"
	"slices"

	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget/material"

	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/ui"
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

func EQPreset(id string) []float64 {
	for _, p := range nativeEQPresets {
		if p.id == id {
			return slices.Clone(p.bands)
		}
	}
	return nil
}

func SetPreset(u *ui.State, id string) {
	bands := EQPreset(id)
	if bands == nil {
		return
	}
	u.Send(func(s ui.Service) error { s.SetEqualizer(true, bands); return nil })
}

func nativeEQPresetName(bands []float64) string {
	for _, preset := range nativeEQPresets {
		if slices.Equal(preset.bands, bands) {
			return preset.name
		}
	}
	return "Personalizado"
}

func EqualizerPanel(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	current := nativeEQPresetName(p.Equalizer)
	ui.Box(g, x, y, w, 64, ui.RadiusLG, ui.Panel)
	ui.Icon(g, x+14, y+20, 24, icons.SlidersHorizontal, ui.Coral)
	u.CardTitle(g, x+50, y+6, max(1, w-300), 26, "Ecualizador")
	state := "Desactivado"
	label := "Activar"
	tone := ui.Line
	if p.EqualizerOn {
		state = "Activo"
		label = "Desactivar"
		tone = ui.Active
	}
	u.Caption(g, x+50, y+33, max(1, w-300), 22, state+" · "+current, ui.Muted)
	cells := geom.ActionCells(image.Rect(x+w-242, y+13, x+w-12, y+51), 2, 8)
	if u.PlaybackAction(g, "eq-enable", cells[0], nil, label, tone) {
		u.Send(func(s ui.Service) error {
			s.ToggleEqualizer()
			return nil
		})
	}
	if u.PlaybackAction(g, "eq-reset", cells[1], nil, "Restablecer", ui.Line) {
		u.Send(func(s ui.Service) error {
			s.ResetEqualizer()
			return nil
		})
	}
	y0 := y
	y += 76
	u.CardTitle(g, x, y, w-110, 26, "Preajustes")
	if u.Button(g, "eq-return", x+w-102, y, 102, 28, icons.ArrowLeft, "Ajustes", ui.Ink{}) {
		u.Navigate("Ajustes")
	}
	y += 32
	cols := 5
	if w < 600 {
		cols = 3
	}
	for i, preset := range nativeEQPresets {
		cells := geom.ActionCells(image.Rect(x, y+i/cols*38, x+w, y+i/cols*38+32), cols, 6)
		fill := ui.SurfaceRaised()
		if preset.name == current {
			fill = ui.Active
		}
		if u.PlaybackAction(g, "eq-preset-"+preset.id, cells[i%cols], nil, preset.name, fill) {
			SetPreset(u, preset.id)
		}
	}
	y += (len(nativeEQPresets)+cols-1)/cols*38 + 8
	remaining := y0 + h - y
	if w >= 570 && remaining >= 184 {
		nativeEQGraph(u, g, x, y, w, remaining, p)
		return
	}
	ui.Area(g, x, y, w, max(0, remaining), func(g ui.Context) {
		material.List(u.Material, &u.ExtraList).Layout(g, 10, func(g ui.Context, i int) ui.Dimensions {
			rowW := w - 14
			ui.Box(g, 0, 2, rowW, 40, ui.RadiusMD, ui.Panel)
			gain := ui.EQGain(p, i)
			u.Text(g, 10, 0, 72, 44, ui.EQFrequencies[i], ui.TextStyle{Size: ui.TypeUI, Bold: true})
			ui.Area(g, 84, 0, rowW-160, 44, func(g ui.Context) { u.EQBandSlider(g, &u.EQSliders[i], i, gain, layout.Horizontal) })
			u.PlaybackAlignedText(g, rowW-70, 0, 60, 44, fmt.Sprintf("%+.1f dB", gain), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Coral, Align: text.End})
			return ui.Dimensions{Size: image.Pt(ui.Px(g, rowW), ui.Px(g, 46))}
		})
	})
}

func nativeEQGraph(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	ui.Box(g, x, y, w, h, ui.RadiusLG, ui.Panel)
	q := geom.EQScaleGeometry(w, h)
	for _, gain := range []float64{12, 6, 0, -6, -12} {
		yy := y + q.GainY(gain)
		c := ui.Line
		if gain == 0 {
			c = ui.LineStrong()
		}
		ui.Box(g, x+q.Plot.Min.X, yy, q.Plot.Dx(), 1, 0, c)
		u.PlaybackAlignedText(g, x+4, yy-10, 34, 20, fmt.Sprintf("%+g", gain), ui.TextStyle{Size: ui.TypeMicro, Color: ui.Muted, Align: text.End})
	}
	for i, r := range q.Bands {
		gain := ui.EQGain(p, i)
		c := ui.Muted
		if gain != 0 {
			c = ui.Coral
		}
		u.PlaybackAlignedText(g, x+r.Min.X, y+5, r.Dx(), 27, fmt.Sprintf("%+.1f dB", gain), ui.TextStyle{Size: ui.TypeMicro, Color: c, Bold: true, Align: text.Middle})
		sliderW := min(38, r.Dx())
		ui.Area(g, x+r.Min.X+(r.Dx()-sliderW)/2, y+r.Min.Y, sliderW, r.Dy(), func(g ui.Context) {
			u.EQBandSlider(g, &u.EQSliders[i], i, gain, layout.Vertical)
		})
		u.PlaybackAlignedText(g, x+r.Min.X, y+r.Max.Y+8, r.Dx(), 30, ui.EQFrequencies[i], ui.TextStyle{Size: ui.TypeCaption, Color: ui.Foreground, Align: text.Middle})
	}
}
