//go:build gio

package main

import (
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
)

func (u *ui) drawNativeHeader(g ctx, r image.Rectangle, rightVisible bool) {
	h := nativeHeaderGeometry(r)
	s := h.Search
	focus := g.Focused(&u.search)
	searchColor := muted
	if focus {
		searchColor = coral
	}
	u.inputField(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), 56, &u.search, "Buscar en tu biblioteca", typeBody)
	icon(g, s.Min.X+16, s.Min.Y+10, 22, icons.ActionSearch, searchColor)
	b := h.Clear
	if u.search.Text() != "" {
		if u.button(g, "search-clear", b.Min.X+18, b.Min.Y, 32, b.Dy(), icons.NavigationClose, "", ink{}, "Limpiar búsqueda") {
			u.search.SetText("")
		}
	} else {
		framedBox(g, b.Min.X, b.Min.Y, b.Dx(), b.Dy(), radiusSM, 1, surfaceSunken(), line)
		u.caption(g, b.Min.X+8, b.Min.Y, b.Dx()-10, b.Dy(), "Ctrl K", muted)
	}
	if u.search.Text() != u.query {
		if u.page == "Inicio" {
			u.page = "Canciones"
		}
		u.filter()
	}
	a := h.Import
	if u.button(g, "add", a.Min.X, a.Min.Y, a.Dx(), a.Dy(), icons.ContentAdd, "Añadir música", coral) {
		u.chooseFolder()
	}
	t := h.Toggle
	fill := line
	if rightVisible {
		fill = active
	}
	if u.button(g, "now-playing-toggle", t.Min.X, t.Min.Y, t.Dx(), t.Dy(), icons.AVAlbum, "", fill, "Mostrar u ocultar reproducción") {
		if rightVisible {
			u.shell.rightMode = -1
		} else {
			u.shell.rightMode = 1
		}
	}
}
