//go:build gio

package main

import (
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
)

type nativeNavItem struct {
	page string
	icon []byte
}

var nativeNavItems = []nativeNavItem{
	{"Inicio", icons.ActionHome},
	{"Canciones", icons.AVMusicVideo},
	{"Álbumes", icons.AVAlbum},
	{"Artistas", icons.AVMic},
	{"Favoritos", icons.ActionFavoriteBorder},
	{"Playlists", icons.AVQueueMusic},
}

func nativeSidebarPage(page string, album bool) string {
	switch page {
	case "Grupo":
		if album {
			return "Álbumes"
		}
		return "Artistas"
	case "Lista":
		return "Playlists"
	case "Editar tema", "Temas", "Carpetas", "Diagnóstico", "Atajos", "Ecualizador", "Actualizaciones":
		return "Ajustes"
	default:
		return page
	}
}
func (u *ui) drawNativeSidebar(g ctx, r image.Rectangle, windowWidth int) {
	box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusXL, panel)
	compact := r.Dx() < 100
	bx := r.Min.X + 12
	if compact {
		bx = r.Min.X + (r.Dx()-36)/2
	}
	box(g, bx, r.Min.Y+13, 36, 36, radiusLG, coral)
	icon(g, bx+7, r.Min.Y+20, 22, icons.AVEqualizer, accentOn())
	if !compact {
		u.text(g, bx+45, r.Min.Y+10, r.Dx()-65, 26, "Música", nativeTextStyle{Size: typeSubheading, Bold: true})
		u.text(g, bx+45, r.Min.Y+36, r.Dx()-65, 17, "N A T I V A", nativeTextStyle{Size: typeMicro, Color: coral, Bold: true})
	}
	if windowWidth >= 1130 {
		ic := icons.NavigationChevronLeft
		label := "Contraer menú"
		if compact {
			ic = icons.NavigationChevronRight
			label = "Expandir menú"
		}
		x := r.Max.X - 33
		if compact {
			x = r.Min.X + (r.Dx()-28)/2
		}
		if u.button(g, "sidebar-collapse", x, r.Min.Y+54, 28, 26, ic, "", ink{}, label) {
			u.shell.collapsed = !u.shell.collapsed
		}
	}
	chosen := nativeSidebarPage(u.page, u.groupAlbum)
	y := r.Min.Y + 87
	if !compact {
		u.caption(g, r.Min.X+12, y-14, r.Dx()-24, 18, "BIBLIOTECA", muted)
		y += 12
	}
	for i, item := range nativeNavItems {
		if i == 4 && !compact {
			u.caption(g, r.Min.X+12, y+2, r.Dx()-24, 19, "TU COLECCIÓN", muted)
			y += 22
		}
		u.drawNativeNavRow(g, r, y, item, chosen, compact)
		y += 42
	}
	divider(g, r.Min.X+10, r.Max.Y-55, r.Dx()-20)
	u.drawNativeNavRow(g, r, r.Max.Y-48, nativeNavItem{"Ajustes", icons.ActionSettings}, chosen, compact)
}
func (u *ui) drawNativeNavRow(g ctx, r image.Rectangle, y int, item nativeNavItem, chosen string, compact bool) {
	x, w := r.Min.X+6, r.Dx()-12
	fill := ink{}
	if item.page == chosen {
		fill = active
	}
	clicked := false
	if compact {
		clicked = u.button(g, item.page, x, y, w, 38, item.icon, "", fill, item.page)
	} else {
		clicked = u.buttonLeading(g, item.page, x, y, w, 38, item.icon, item.page, fill, item.page)
	}
	if item.page == chosen {
		box(g, x+2, y+8, 3, 22, radiusPill, coral)
	}
	if clicked {
		u.navigate(item.page)
	}
}
