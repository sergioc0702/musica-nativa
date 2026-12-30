package commands

import (
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/ui"
)

func Slider(u *ui.State, g ui.Context, x, y, w int, v *widget.Float, name string, value, total int) {
	ui.Area(g, x, y, w, 36, func(g ui.Context) {
		if v.Update(g) {
			Control(u, name, int(v.Value*float32(total)+.5))
		} else if !v.Dragging() {
			v.Value = float32(value) / float32(max(1, total))
		}
		if u.HasScene() && !u.VaporwaveChrome {
			ui.BrutalistaSlider(g, w, 36, v, false, name)
		} else {
			s := material.Slider(u.Material, v)
			s.Color = ui.Coral
			s.Layout(g)
		}
	})
}
