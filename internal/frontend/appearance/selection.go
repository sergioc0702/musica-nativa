package appearance

import (
	"fmt"
	"image"
	"sort"

	"gioui.org/text"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/mixtape"
	"musica-nativa/internal/domain/themes/standard"
	"musica-nativa/internal/domain/themes/terminal"
	"musica-nativa/internal/domain/themes/vaporwave"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

type nativeDesignChoice struct {
	ID, Name string
	Count    int
	Preview  ui.Theme
}

func PalettesForDesign(themes []ui.Theme, id string) []ui.Theme {
	var out []ui.Theme
	for _, t := range themes {
		if t.Design == id {
			out = append(out, t)
		}
	}
	return out
}

func DesignChoices(themes []ui.Theme) []nativeDesignChoice {
	var out []nativeDesignChoice
	byID := map[string]int{}
	for _, t := range themes {
		if !t.BuiltIn {
			continue
		}
		if _, ok := byID[t.Design]; !ok {
			byID[t.Design] = len(out)
			out = append(out, nativeDesignChoice{ID: t.Design, Name: ui.DesignName(t.Design), Preview: t})
		}
		i := byID[t.Design]
		if t.ID == standard.DefaultID || t.ID == brutalista.DefaultID || t.ID == terminal.DefaultID || t.ID == mixtape.DefaultID || t.ID == vaporwave.DefaultID {
			out[i].Preview = t
		}
	}
	for _, t := range themes {
		if i, ok := byID[t.Design]; ok {
			out[i].Count++
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func NewPaletteDraft(u *ui.State) ui.Theme {
	t := u.ActiveTheme()
	t.ID, t.Name, t.BackgroundImage, t.BuiltIn = "", "Mi paleta", "", false
	return t
}

func ApplyDesign(u *ui.State, id string) {
	if u.ActiveTheme().Design == id {
		return
	}
	if commands.ChangeLibrary(u, func(s ui.Service) error { return s.ApplyDesign(id) }) {
		u.ThemeUI.DeleteID = ""
		u.Message = "Aplicando diseño..."
	}
}

func DesignPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	if u.Button(g, "design:settings", x, y, 112, 38, icons.ArrowLeft, "Ajustes", ui.Line) {
		u.Navigate("Ajustes")
		return
	}
	if u.Button(g, "design:palettes", x+w-164, y, 164, 38, icons.Palette, "Ver paletas", ui.Coral, "Paleta de colores") {
		u.Navigate("Temas")
		return
	}
	active := u.ActiveTheme()
	choices := DesignChoices(u.Library.Themes)
	u.Caption(g, x, y+42, w, 26, "Elige la estructura visual. Cambia los colores por separado.", ui.Muted)
	ui.Area(g, x, y+76, w, max(1, h-76), func(g ui.Context) {
		width := max(1, w-14)
		cols, cw := geom.ThemeGridGeometry(width)
		rows := (len(choices) + cols - 1) / cols
		material.List(u.Material, &u.ThemeUI.List).Layout(g, rows, func(g ui.Context, row int) ui.Dimensions {
			for i := row * cols; i < min(len(choices), (row+1)*cols); i++ {
				nativeDesignCard(u, g, (i%cols)*(cw+ui.SpaceMD), cw, choices[i], active)
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 240))}
		})
	})
}

func nativeDesignCard(u *ui.State, g ui.Context, x, w int, d nativeDesignChoice, current ui.Theme) {
	q := geom.ThemeCardGeometry(w, false)
	origin := image.Pt(x, 0)
	chosen := d.ID == current.Design
	preview := d.Preview
	fill, border := ui.Panel, ui.LineStrong()
	if chosen {
		preview = current
		fill = palette.BlendTheme(ui.Panel, ui.Coral, 7)
		border = ui.AccentBorder()
	}
	ui.FramedBox(g, x, 0, w, q.Card.Dy(), ui.RadiusXL, 1, fill, border)
	drawNativeThemeSample(u, g, q.Preview.Add(origin), preview, nil)
	r := q.Copy.Add(origin)
	nameW := r.Dx()
	if chosen {
		nameW -= 88
	}
	u.CardTitle(g, r.Min.X, r.Min.Y, nameW, 28, d.Name)
	if chosen {
		ui.Box(g, r.Max.X-82, r.Min.Y+2, 82, 25, ui.RadiusPill, ui.Active)
		u.PlaybackAlignedText(g, r.Max.X-82, r.Min.Y+2, 82, 25, "ACTIVO", ui.TextStyle{Size: ui.TypeMicro, Color: ui.Coral, Align: text.Middle, Bold: true})
	}
	detail := fmt.Sprintf("%d paletas · Vista de referencia", d.Count)
	if chosen {
		detail = fmt.Sprintf("%d paletas · %s", d.Count, ui.PaletteName(preview))
	}
	u.Caption(g, r.Min.X, r.Min.Y+28, r.Dx(), 23, detail, ui.Muted)
	a := image.Rect(q.Actions[0].Min.X, q.Actions[0].Min.Y, q.Actions[len(q.Actions)-1].Max.X, q.Actions[0].Max.Y).Add(origin)
	label, actionIcon := "Seleccionar tema", icons.ChevronRight
	id := "design:use:" + d.ID
	if chosen {
		label, actionIcon = "Elegir paleta", icons.Palette
		id = "design:colors:" + d.ID
	}
	if u.PlaybackAction(g, id, a, actionIcon, label, ui.Coral) {
		if chosen {
			u.Navigate("Temas")
		} else {
			ApplyDesign(u, d.ID)
		}
	}
}
