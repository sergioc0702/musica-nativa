//go:build !wails

package gioapp

import (
	"image"
	icons "musica-nativa/internal/lucideicons"
)

type nativeNavItem struct {
	page string
	icon []byte
}

var nativeNavItems = []nativeNavItem{
	{"Inicio", icons.House},
	{"Canciones", icons.Music2},
	{"Álbumes", icons.Disc3},
	{"Artistas", icons.Mic},
	{"Favoritos", icons.Heart},
	{"Playlists", icons.ListMusic},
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
	case "Editar tema", "Temas", "Diseños", "Carpetas", "Diagnóstico", "Atajos", "Ecualizador", "Actualizaciones":
		return "Ajustes"
	default:
		return page
	}
}
func (u *ui) drawNativeSidebar(g ctx, r image.Rectangle, windowWidth int) {
	u.drawThemeChrome(g, r, panel, false)
	compact := r.Dx() < 100
	bx := r.Min.X + 12
	if compact {
		bx = r.Min.X + (r.Dx()-36)/2
	}
	if u.mixtapeChrome {
		if compact {
			u.drawMixtapeBadge(g, bx, r.Min.Y+13, 36)
		} else {
			u.mixtapeHand(g, image.Rect(bx, r.Min.Y+5, r.Max.X-8, r.Min.Y+57), "Mixtape", 43, fg)
		}
	} else {
		nativeDrawBrand(g, bx, r.Min.Y+13, 36)
	}
	if !compact && !u.mixtapeChrome {
		u.text(g, bx+45, r.Min.Y+10, r.Dx()-65, 26, "Música", nativeTextStyle{Size: typeSubheading, Bold: true})
		u.text(g, bx+45, r.Min.Y+36, r.Dx()-65, 17, "N A T I V A", nativeTextStyle{Size: typeMicro, Color: coral, Bold: true})
	}
	if windowWidth >= 1130 {
		ic := icons.ChevronLeft
		label := "Contraer menú"
		if compact {
			ic = icons.ChevronRight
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
		if u.mixtapeChrome && r.Dy() < 475 {
			y += 34
		} else {
			y += 42
		}
	}
	if u.hasNativeScene() && y+38 <= r.Max.Y-56 {
		u.drawNativeNavRow(g, r, y, nativeNavItem{"Escena", icons.ChartNoAxesColumnIncreasing}, chosen, compact)
		y += 42
	}
	divider(g, r.Min.X+10, r.Max.Y-55, r.Dx()-20)
	u.drawNativeNavRow(g, r, r.Max.Y-48, nativeNavItem{"Ajustes", icons.Settings}, chosen, compact)
	// Keep the notice in the sidebar until the offer is resolved. Playback
	// and the current page are never interrupted by a network check.
	v := nativeUpdateUI.snapshot()
	if !v.Busy && v.Version != "" {
		if y <= r.Max.Y-98 {
			label := "Actualizar"
			if compact {
				label = ""
			}
			if u.button(g, "update-notice", r.Min.X+6, r.Max.Y-98, r.Dx()-12, 38, icons.RefreshCw, label, coral, "Actualización disponible "+v.Version) {
				u.navigate("Actualizaciones")
			}
		} else {
			// Short windows retain access to Settings and show a visible badge.
			box(g, r.Max.X-16, r.Max.Y-42, 8, 8, radiusPill, coral)
		}
	}
}
func (u *ui) drawNativeNavRow(g ctx, r image.Rectangle, y int, item nativeNavItem, chosen string, compact bool) {
	x, w := r.Min.X+6, r.Dx()-12
	h := 38
	if u.mixtapeChrome && r.Dy() < 475 {
		h = 32
	}
	fill := ink{}
	if item.page == chosen {
		fill = active
	}
	clicked := false
	if compact {
		clicked = u.button(g, item.page, x, y, w, h, item.icon, "", fill, item.page)
	} else {
		clicked = u.buttonLeading(g, item.page, x, y, w, h, item.icon, item.page, fill, item.page)
	}
	if item.page == chosen {
		marker := coral
		if u.brutalistaChrome {
			marker = accentOn()
		}
		box(g, x+2, y+8, 3, 22, radiusPill, marker)
	}
	if clicked {
		u.navigate(item.page)
	}
}
