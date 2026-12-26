//go:build !wails

package gioapp

import (
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
)

func (u *ui) drawNativeHeader(g ctx, r image.Rectangle, rightVisible bool) {
	if u.mixtapeChrome && r.Dx() >= 560 {
		if u.button(g, "mixtape:palette", r.Max.X-42, r.Min.Y+14, 42, 42, icons.Palette, "", line, "Elegir paleta Mixtape") {
			u.navigate("Temas")
		}
		r.Max.X -= 50
	}
	h := geom.HeaderGeometry(r)
	s := h.Search
	focus := g.Focused(&u.search)
	searchColor := muted
	if focus {
		searchColor = coral
	}
	u.inputField(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), 56, &u.search, "Buscar en tu biblioteca", typeBody)
	icon(g, s.Min.X+16, s.Min.Y+10, 22, icons.Search, searchColor)
	b := h.Clear
	if u.search.Text() != "" {
		if u.button(g, "search-clear", b.Min.X+18, b.Min.Y, 32, b.Dy(), icons.X, "", ink{}, "Limpiar búsqueda") {
			u.search.SetText("")
		}
	} else {
		framedBox(g, b.Min.X, b.Min.Y, b.Dx(), b.Dy(), radiusSM, 1, surfaceSunken(), line)
		if u.terminalChrome {
			u.text(g, b.Min.X+3, b.Min.Y, b.Dx()-6, b.Dy(), "Ctrl K", nativeTextStyle{Size: 11, Color: muted})
		} else {
			u.caption(g, b.Min.X+8, b.Min.Y, b.Dx()-10, b.Dy(), "Ctrl K", muted)
		}
	}
	if u.search.Text() != u.query {
		if u.page == "Inicio" || u.page == "Escena" {
			u.navigate("Canciones")
		}
		u.filter()
	}
	a := h.Import
	label := "Añadir música"
	if u.terminalChrome || u.mixtapeChrome {
		label = "Añadir"
	}
	if u.button(g, "add", a.Min.X, a.Min.Y, a.Dx(), a.Dy(), icons.Plus, label, coral, "Añadir música") {
		u.chooseFolder()
	}
	t := h.Toggle
	fill := line
	if rightVisible {
		fill = active
	}
	if u.button(g, "now-playing-toggle", t.Min.X, t.Min.Y, t.Dx(), t.Dy(), icons.Disc3, "", fill, "Mostrar u ocultar reproducción") {
		if rightVisible {
			u.shell.rightMode = -1
		} else {
			u.shell.rightMode = 1
		}
	}
}
