package window

import (
	"image"

	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/ui"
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

func drawNativeSidebar(u *ui.State, g ui.Context, r image.Rectangle, windowWidth int) {
	scenes.DrawThemeChrome(u, g, r, ui.Panel, false)
	compact := r.Dx() < 100
	bx := r.Min.X + 12
	if compact {
		bx = r.Min.X + (r.Dx()-36)/2
	}
	if u.MixtapeChrome {
		if compact {
			scenes.DrawMixtapeBadge(u, g, bx, r.Min.Y+13, 36)
		} else {
			scenes.MixtapeHand(u, g, image.Rect(bx, r.Min.Y+5, r.Max.X-8, r.Min.Y+57), "Mixtape", 43, ui.Foreground)
		}
	} else {
		ui.DrawBrand(g, bx, r.Min.Y+13, 36)
	}
	if !compact && !u.MixtapeChrome {
		u.Text(g, bx+45, r.Min.Y+10, r.Dx()-65, 26, "Música", ui.TextStyle{Size: ui.TypeSubheading, Bold: true})
		u.Text(g, bx+45, r.Min.Y+36, r.Dx()-65, 17, "N A T I V A", ui.TextStyle{Size: ui.TypeMicro, Color: ui.Coral, Bold: true})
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
		if u.Button(g, "sidebar-collapse", x, r.Min.Y+54, 28, 26, ic, "", ui.Ink{}, label) {
			u.Shell.Collapsed = !u.Shell.Collapsed
		}
	}
	chosen := nativeSidebarPage(u.Page, u.GroupAlbum)
	y := r.Min.Y + 87
	if !compact {
		u.Caption(g, r.Min.X+12, y-14, r.Dx()-24, 18, "BIBLIOTECA", ui.Muted)
		y += 12
	}
	for i, item := range nativeNavItems {
		if i == 4 && !compact {
			u.Caption(g, r.Min.X+12, y+2, r.Dx()-24, 19, "TU COLECCIÓN", ui.Muted)
			y += 22
		}
		drawNativeNavRow(u, g, r, y, item, chosen, compact)
		if u.MixtapeChrome && r.Dy() < 475 {
			y += 34
		} else {
			y += 42
		}
	}
	if u.HasScene() && y+38 <= r.Max.Y-56 {
		drawNativeNavRow(u, g, r, y, nativeNavItem{"Escena", icons.ChartNoAxesColumnIncreasing}, chosen, compact)
		y += 42
	}
	ui.Divider(g, r.Min.X+10, r.Max.Y-55, r.Dx()-20)
	drawNativeNavRow(u, g, r, r.Max.Y-48, nativeNavItem{"Ajustes", icons.Settings}, chosen, compact)
	// Keep the notice in the sidebar until the offer is resolved. Playback
	// and the current page are never interrupted by a network check.
	v := u.UpdateState.Snapshot()
	if !v.Busy && v.Version != "" {
		if y <= r.Max.Y-98 {
			label := "Actualizar"
			if compact {
				label = ""
			}
			if u.Button(g, "update-notice", r.Min.X+6, r.Max.Y-98, r.Dx()-12, 38, icons.RefreshCw, label, ui.Coral, "Actualización disponible "+v.Version) {
				u.Navigate("Actualizaciones")
			}
		} else {
			// Short windows retain access to Settings and show a visible badge.
			ui.Box(g, r.Max.X-16, r.Max.Y-42, 8, 8, ui.RadiusPill, ui.Coral)
		}
	}
}

func drawNativeNavRow(u *ui.State, g ui.Context, r image.Rectangle, y int, item nativeNavItem, chosen string, compact bool) {
	x, w := r.Min.X+6, r.Dx()-12
	h := 38
	if u.MixtapeChrome && r.Dy() < 475 {
		h = 32
	}
	fill := ui.Ink{}
	if item.page == chosen {
		fill = ui.Active
	}
	clicked := false
	if compact {
		clicked = u.Button(g, item.page, x, y, w, h, item.icon, "", fill, item.page)
	} else {
		clicked = u.ButtonLeading(g, item.page, x, y, w, h, item.icon, item.page, fill, item.page)
	}
	if item.page == chosen {
		marker := ui.Coral
		if u.BrutalistaChrome {
			marker = ui.AccentOn()
		}
		ui.Box(g, x+2, y+8, 3, 22, ui.RadiusPill, marker)
	}
	if clicked {
		u.Navigate(item.page)
	}
}
