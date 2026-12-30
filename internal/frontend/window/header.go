package window

import (
	"image"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/ui"
)

func drawNativeHeader(u *ui.State, g ui.Context, r image.Rectangle, rightVisible bool) {
	if u.MixtapeChrome && r.Dx() >= 560 {
		if u.Button(g, "mixtape:palette", r.Max.X-42, r.Min.Y+14, 42, 42, icons.Palette, "", ui.Line, "Elegir paleta Mixtape") {
			u.Navigate("Temas")
		}
		r.Max.X -= 50
	}
	h := geom.HeaderGeometry(r)
	s := h.Search
	focus := g.Focused(&u.Search)
	searchColor := ui.Muted
	if focus {
		searchColor = ui.Coral
	}
	u.InputField(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), 56, &u.Search, "Buscar en tu biblioteca", ui.TypeBody)
	ui.Icon(g, s.Min.X+16, s.Min.Y+10, 22, icons.Search, searchColor)
	b := h.Clear
	if u.Search.Text() != "" {
		if u.Button(g, "search-clear", b.Min.X+18, b.Min.Y, 32, b.Dy(), icons.X, "", ui.Ink{}, "Limpiar búsqueda") {
			u.Search.SetText("")
		}
	} else {
		ui.FramedBox(g, b.Min.X, b.Min.Y, b.Dx(), b.Dy(), ui.RadiusSM, 1, ui.SurfaceSunken(), ui.Line)
		if u.TerminalChrome {
			u.Text(g, b.Min.X+3, b.Min.Y, b.Dx()-6, b.Dy(), "Ctrl K", ui.TextStyle{Size: 11, Color: ui.Muted})
		} else {
			u.Caption(g, b.Min.X+8, b.Min.Y, b.Dx()-10, b.Dy(), "Ctrl K", ui.Muted)
		}
	}
	if u.Search.Text() != u.Query {
		if u.Page == "Inicio" || u.Page == "Escena" {
			u.Navigate("Canciones")
		}
		u.Filter()
	}
	a := h.Import
	label := "Añadir música"
	if u.TerminalChrome || u.MixtapeChrome {
		label = "Añadir"
	}
	if u.Button(g, "add", a.Min.X, a.Min.Y, a.Dx(), a.Dy(), icons.Plus, label, ui.Coral, "Añadir música") {
		commands.ChooseFolder(u)
	}
	t := h.Toggle
	fill := ui.Line
	if rightVisible {
		fill = ui.Active
	}
	if u.Button(g, "now-playing-toggle", t.Min.X, t.Min.Y, t.Dx(), t.Dy(), icons.Disc3, "", fill, "Mostrar u ocultar reproducción") {
		if rightVisible {
			u.Shell.RightMode = -1
		} else {
			u.Shell.RightMode = 1
		}
	}
}
