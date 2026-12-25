//go:build gio

package main

import (
	"fmt"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
	"path/filepath"
)

func (u *ui) folderPanel(g ctx, x, y, w, h int) {
	cells := nativeActionCells(image.Rect(x, y, x+w, y+38), 3, 8)
	if u.playbackAction(g, "folders-return", cells[0], icons.NavigationArrowBack, "Ajustes", line) {
		u.navigate("Ajustes")
		return
	}
	if u.playbackAction(g, "folders-add", cells[1], icons.ContentAdd, "Añadir carpeta", coral) {
		u.chooseFolder()
	}
	if u.playbackAction(g, "folders-refresh", cells[2], icons.NavigationRefresh, "Actualizar", surfaceRaised()) {
		u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil })
	}
	u.caption(g, x, y+43, w, 28, "Quitar una carpeta retira sus pistas del catálogo, nunca borra archivos.", muted)
	if len(u.library.Folders) == 0 {
		u.emptyState(g, x, y+78, w, "No hay carpetas", "Añade una ubicación para empezar a escuchar música.")
		return
	}
	area(g, x, y+78, w, h-78, func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, len(u.library.Folders), func(g ctx, i int) dim {
			path := u.library.Folders[i]
			width := w - 14
			confirm := u.folderRemove == path
			fill := panel
			if confirm {
				fill = blendTheme(panel, coral, 8)
			}
			box(g, 0, 0, width, 74, radiusLG, fill)
			box(g, 12, 18, 38, 38, radiusMD, blendTheme(panel, coral, 12))
			icon(g, 19, 25, 24, icons.FileFolderOpen, coral)
			textW := width - 190
			if confirm {
				textW = width - 294
			}
			u.cardTitle(g, 62, 4, textW, 30, filepath.Base(path))
			u.text(g, 62, 34, textW, 33, path, nativeTextStyle{Size: typeCaption, Color: muted, Lines: 2})
			if confirm {
				if u.button(g, "folder-cancel:"+path, width-218, 19, 98, 36, nil, "Cancelar", surfaceRaised()) {
					u.folderRemove = ""
					u.msg = ""
					g.Execute(op.InvalidateCmd{})
				}
				if u.button(g, "folder-remove:"+path, width-112, 19, 100, 36, nil, "Confirmar", coral) {
					u.removeNativeFolder(path)
				}
			} else {
				if u.button(g, "folder-remove:"+path, width-112, 19, 100, 36, icons.ContentRemove, "Quitar", line) {
					u.removeNativeFolder(path)
					u.msg = "Confirma retirar esta carpeta del catálogo."
					g.Execute(op.InvalidateCmd{})
				}
			}
			return dim{Size: image.Pt(px(g, width), px(g, 82))}
		})
	})
}

type nativeShortcutEntry struct{ group, keys, detail string }

var nativeShortcuts = []nativeShortcutEntry{
	{"Reproducción", "", ""},
	{"", "Espacio", "Reproducir o pausar"},
	{"", "Ctrl + → / ←", "Siguiente / anterior"},
	{"", "→ / ←", "Avanzar o retroceder 5 segundos"},
	{"", "Ctrl + ↑ / ↓", "Subir o bajar volumen"},
	{"", "S / R", "Aleatorio / repetir"},
	{"Biblioteca y navegación", "", ""},
	{"", "↑ / ↓", "Seleccionar pista"},
	{"", "Inicio / Fin", "Primera / última pista"},
	{"", "Enter", "Reproducir selección"},
	{"", "Ctrl + K", "Buscar en la biblioteca"},
	{"", "E / L / C", "Ecualizador / letras / cola"},
	{"", "?", "Mostrar atajos"},
	{"", "Esc", "Quitar foco, cerrar panel o regresar"},
	{"Editor de sincronización", "", ""},
	{"", "M / W", "Marcar línea / palabra mientras se reproduce la pista"},
}

func (u *ui) shortcutsPanel(g ctx, x, y, w, h int) {
	if u.button(g, "shortcuts-return", x, y, 112, 36, icons.NavigationArrowBack, "Ajustes", line) {
		u.navigate("Ajustes")
		return
	}
	u.caption(g, x+126, y, w-126, 36, "Los atajos dependen del foco y de la vista activa.", muted)
	area(g, x, y+46, w, h-46, func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, len(nativeShortcuts), func(g ctx, i int) dim {
			v := nativeShortcuts[i]
			width := w - 14
			if v.group != "" {
				u.sectionTitle(g, 0, 3, width, 34, v.group)
				return dim{Size: image.Pt(px(g, width), px(g, 42))}
			}
			box(g, 0, 0, width, 44, radiusMD, panel)
			keyW := min(188, width/3)
			framedBox(g, 10, 7, keyW, 30, radiusSM, 1, surfaceRaised(), lineStrong())
			u.playbackAlignedText(g, 10, 7, keyW, 30, v.keys, nativeTextStyle{Size: typeUI, Color: coral, Bold: true, Align: text.Middle})
			u.text(g, keyW+22, 0, width-keyW-36, 44, v.detail, nativeTextStyle{Size: typeUI, Color: fg, Lines: 2})
			return dim{Size: image.Pt(px(g, width), px(g, 50))}
		})
	})
}

func nativeScanPhase(p ScanProgress) string {
	switch p.Phase {
	case "scanning":
		return "Escaneo en curso"
	case "done":
		if len(p.Issues) > 0 {
			return "Finalizado con avisos"
		}
		return "Escaneo finalizado"
	case "cancelled":
		return "Escaneo detenido"
	case "":
		return "Sin actividad reciente"
	default:
		return p.Phase
	}
}
func (u *ui) diagnosticPanel(g ctx, x, y, w, h int, p PlaybackState) {
	if u.button(g, "diagnostic-return", x, y, 112, 36, icons.NavigationArrowBack, "Ajustes", line) {
		u.navigate("Ajustes")
		return
	}
	if u.button(g, "diagnostic-refresh", x+w-186, y, 186, 36, icons.NavigationRefresh, "Escanear biblioteca", coral) {
		u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil })
	}
	u.caption(g, x+126, y, w-324, 36, "Gio "+appVersion+" · Windows x64", muted)
	cells := nativeActionCells(image.Rect(x, y+48, x+w, y+118), 3, 8)
	labels := []string{"Canciones", "Carpetas", "Salidas de audio"}
	values := []int{len(u.library.Tracks), len(u.library.Folders), len(u.library.OutputDevices)}
	for i, r := range cells {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusLG, panel)
		u.caption(g, r.Min.X+12, r.Min.Y+4, r.Dx()-24, 24, labels[i], muted)
		u.text(g, r.Min.X+12, r.Min.Y+27, r.Dx()-24, 37, fmt.Sprint(values[i]), nativeTextStyle{Size: typeSection, Bold: true, Color: coral})
	}
	scan := u.scanProgress
	box(g, x, y+128, w, 100, radiusLG, panel)
	mode := "Compartida"
	if p.OutputMode == "exclusive" {
		mode = "Exclusiva"
	}
	u.cardTitle(g, x+12, y+132, w-24, 26, nativeScanPhase(scan))
	u.caption(g, x+12, y+158, w-24, 24, fmt.Sprintf("%d detectadas · Salida %s", scan.Discovered, mode), muted)
	if scan.Total > 0 {
		width := w - 24
		box(g, x+12, y+184, width, 6, radiusPill, surfaceSunken())
		box(g, x+12, y+184, width*max(0, min(scan.Discovered, scan.Total))/scan.Total, 6, radiusPill, coral)
	}
	detail := scan.Message
	if detail == "" {
		detail = "Escanea la biblioteca para comprobar los archivos."
	}
	u.caption(g, x+12, y+196, w-24, 24, detail, muted)
	u.cardTitle(g, x, y+238, w, 25, fmt.Sprintf("Avisos del escaneo · %d", len(scan.Issues)))
	if len(scan.Issues) == 0 {
		u.caption(g, x, y+270, w, 38, "No hay avisos registrados.", muted)
		return
	}
	n := min(25, len(scan.Issues))
	count := n
	if len(scan.Issues) > n {
		count++
	}
	area(g, x, y+268, w, h-268, func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, count, func(g ctx, i int) dim {
			width := w - 14
			msg := fmt.Sprintf("%d avisos adicionales", len(scan.Issues)-n)
			if i < n {
				msg = scan.Issues[i]
			}
			box(g, 0, 0, width, 52, radiusMD, blendTheme(panel, coral, 6))
			icon(g, 10, 15, 20, icons.AlertWarning, coral)
			u.text(g, 42, 4, width-54, 44, msg, nativeTextStyle{Size: typeUI, Lines: 2, Color: fg})
			return dim{Size: image.Pt(px(g, width), px(g, 58))}
		})
	})
}
