package settings

import (
	"fmt"
	"image"
	"path/filepath"

	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

func FolderPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	cells := geom.ActionCells(image.Rect(x, y, x+w, y+38), 3, 8)
	if u.PlaybackAction(g, "folders-return", cells[0], icons.ArrowLeft, "Ajustes", ui.Line) {
		u.Navigate("Ajustes")
		return
	}
	if u.PlaybackAction(g, "folders-add", cells[1], icons.Plus, "Añadir carpeta", ui.Coral) {
		commands.ChooseFolder(u)
	}
	if u.PlaybackAction(g, "folders-refresh", cells[2], icons.RefreshCw, "Actualizar", ui.SurfaceRaised()) {
		u.Send(func(s ui.Service) error { s.RefreshLibrary(); return nil })
	}
	u.Caption(g, x, y+43, w, 28, "Quitar una carpeta retira sus pistas del catálogo, nunca borra archivos.", ui.Muted)
	if len(u.Library.Folders) == 0 {
		u.EmptyState(g, x, y+78, w, "No hay carpetas", "Añade una ubicación para empezar a escuchar música.")
		return
	}
	ui.Area(g, x, y+78, w, h-78, func(g ui.Context) {
		material.List(u.Material, &u.ExtraList).Layout(g, len(u.Library.Folders), func(g ui.Context, i int) ui.Dimensions {
			path := u.Library.Folders[i]
			width := w - 14
			confirm := u.FolderRemove == path
			fill := ui.Panel
			if confirm {
				fill = palette.BlendTheme(ui.Panel, ui.Coral, 8)
			}
			ui.Box(g, 0, 0, width, 74, ui.RadiusLG, fill)
			ui.Box(g, 12, 18, 38, 38, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 12))
			ui.Icon(g, 19, 25, 24, icons.FolderOpen, ui.Coral)
			textW := width - 190
			if confirm {
				textW = width - 294
			}
			u.CardTitle(g, 62, 4, textW, 30, filepath.Base(path))
			u.Text(g, 62, 34, textW, 33, path, ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Lines: 2})
			if confirm {
				if u.Button(g, "folder-cancel:"+path, width-218, 19, 98, 36, nil, "Cancelar", ui.SurfaceRaised()) {
					u.FolderRemove = ""
					u.Message = ""
					g.Execute(op.InvalidateCmd{})
				}
				if u.Button(g, "folder-remove:"+path, width-112, 19, 100, 36, nil, "Confirmar", ui.Coral) {
					commands.RemoveFolder(u, path)
				}
			} else {
				if u.Button(g, "folder-remove:"+path, width-112, 19, 100, 36, icons.Minus, "Quitar", ui.Line) {
					commands.RemoveFolder(u, path)
					u.Message = "Confirma retirar esta carpeta del catálogo."
					g.Execute(op.InvalidateCmd{})
				}
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 82))}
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

func ShortcutsPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	if u.Button(g, "shortcuts-return", x, y, 112, 36, icons.ArrowLeft, "Ajustes", ui.Line) {
		u.Navigate("Ajustes")
		return
	}
	u.Caption(g, x+126, y, w-126, 36, "Los atajos dependen del foco y de la vista activa.", ui.Muted)
	ui.Area(g, x, y+46, w, h-46, func(g ui.Context) {
		material.List(u.Material, &u.ExtraList).Layout(g, len(nativeShortcuts), func(g ui.Context, i int) ui.Dimensions {
			v := nativeShortcuts[i]
			width := w - 14
			if v.group != "" {
				u.SectionTitle(g, 0, 3, width, 34, v.group)
				return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 42))}
			}
			ui.Box(g, 0, 0, width, 44, ui.RadiusMD, ui.Panel)
			keyW := min(188, width/3)
			ui.FramedBox(g, 10, 7, keyW, 30, ui.RadiusSM, 1, ui.SurfaceRaised(), ui.LineStrong())
			u.PlaybackAlignedText(g, 10, 7, keyW, 30, v.keys, ui.TextStyle{Size: ui.TypeUI, Color: ui.Coral, Bold: true, Align: text.Middle})
			u.Text(g, keyW+22, 0, width-keyW-36, 44, v.detail, ui.TextStyle{Size: ui.TypeUI, Color: ui.Foreground, Lines: 2})
			return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 50))}
		})
	})
}

func nativeScanPhase(p ui.ScanProgress) string {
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

func DiagnosticPanel(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	if u.Button(g, "diagnostic-return", x, y, 112, 36, icons.ArrowLeft, "Ajustes", ui.Line) {
		u.Navigate("Ajustes")
		return
	}
	if u.Button(g, "diagnostic-refresh", x+w-186, y, 186, 36, icons.RefreshCw, "Escanear biblioteca", ui.Coral) {
		u.Send(func(s ui.Service) error { s.RefreshLibrary(); return nil })
	}
	u.Caption(g, x+126, y, w-324, 36, "Gio "+ui.AppVersion+" · Windows x64", ui.Muted)
	cells := geom.ActionCells(image.Rect(x, y+48, x+w, y+118), 3, 8)
	labels := []string{"Canciones", "Carpetas", "Salidas de audio"}
	values := []int{len(u.Library.Tracks), len(u.Library.Folders), len(u.Library.OutputDevices)}
	for i, r := range cells {
		ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusLG, ui.Panel)
		u.Caption(g, r.Min.X+12, r.Min.Y+4, r.Dx()-24, 24, labels[i], ui.Muted)
		u.Text(g, r.Min.X+12, r.Min.Y+27, r.Dx()-24, 37, fmt.Sprint(values[i]), ui.TextStyle{Size: ui.TypeSection, Bold: true, Color: ui.Coral})
	}
	scan := u.ScanProgress
	ui.Box(g, x, y+128, w, 100, ui.RadiusLG, ui.Panel)
	mode := "Compartida"
	if p.OutputMode == "exclusive" {
		mode = "Exclusiva"
	}
	u.CardTitle(g, x+12, y+132, w-24, 26, nativeScanPhase(scan))
	u.Caption(g, x+12, y+158, w-24, 24, fmt.Sprintf("%d detectadas · Salida %s", scan.Discovered, mode), ui.Muted)
	if scan.Total > 0 {
		width := w - 24
		ui.Box(g, x+12, y+184, width, 6, ui.RadiusPill, ui.SurfaceSunken())
		ui.Box(g, x+12, y+184, width*max(0, min(scan.Discovered, scan.Total))/scan.Total, 6, ui.RadiusPill, ui.Coral)
	}
	detail := scan.Message
	if detail == "" {
		detail = "Escanea la biblioteca para comprobar los archivos."
	}
	u.Caption(g, x+12, y+196, w-24, 24, detail, ui.Muted)
	u.CardTitle(g, x, y+238, w, 25, fmt.Sprintf("Avisos del escaneo · %d", len(scan.Issues)))
	if len(scan.Issues) == 0 {
		u.Caption(g, x, y+270, w, 38, "No hay avisos registrados.", ui.Muted)
		return
	}
	n := min(25, len(scan.Issues))
	count := n
	if len(scan.Issues) > n {
		count++
	}
	ui.Area(g, x, y+268, w, h-268, func(g ui.Context) {
		material.List(u.Material, &u.ExtraList).Layout(g, count, func(g ui.Context, i int) ui.Dimensions {
			width := w - 14
			msg := fmt.Sprintf("%d avisos adicionales", len(scan.Issues)-n)
			if i < n {
				msg = scan.Issues[i]
			}
			ui.Box(g, 0, 0, width, 52, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 6))
			ui.Icon(g, 10, 15, 20, icons.TriangleAlert, ui.Coral)
			u.Text(g, 42, 4, width-54, 44, msg, ui.TextStyle{Size: ui.TypeUI, Lines: 2, Color: ui.Foreground})
			return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 58))}
		})
	})
}
