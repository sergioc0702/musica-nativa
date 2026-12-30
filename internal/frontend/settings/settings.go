// Package settings draws preferences, diagnostics and update controls.
package settings

import (
	"fmt"
	"image"

	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	lyricsview "musica-nativa/internal/frontend/lyrics"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

type nativeSettingEntry struct {
	id, title, detail, actionLabel string
	glyph                          []byte
	selected                       bool
	action                         func()
}

type nativeSettingSection struct {
	title, detail string
	entries       []nativeSettingEntry
}

func nativeSettingsSections(u *ui.State, p ui.PlaybackState) []nativeSettingSection {
	var sections []nativeSettingSection
	heading := func(title, detail string) {
		sections = append(sections, nativeSettingSection{title: title, detail: detail})
	}
	add := func(id, title, detail, label string, glyph []byte, selected bool, action func()) {
		last := &sections[len(sections)-1]
		last.entries = append(last.entries, nativeSettingEntry{id: id, title: title, detail: detail, actionLabel: label, glyph: glyph, selected: selected, action: action})
	}
	update := u.UpdateState.Snapshot()
	heading("Aplicación", "Versión y mantenimiento")
	add("native-update", "Actualizaciones", "Gio "+ui.AppVersion+" · "+nativeUpdatePhaseLabel(update.Phase), "Abrir", icons.RefreshCw, false, func() { u.Navigate("Actualizaciones") })
	heading("Biblioteca", "Tu colección y contenido local")
	add("library-folders", "Carpetas de música", fmt.Sprintf("%d carpetas configuradas", len(u.Library.Folders)), "Gestionar", icons.FolderOpen, false, func() { u.Navigate("Carpetas") })
	add("library-refresh", "Actualizar biblioteca", "Detecta canciones nuevas y cambios.", "Escanear", icons.RefreshCw, false, func() { u.Send(func(s ui.Service) error { s.RefreshLibrary(); return nil }) })
	add("lyrics", "Letras", "Búsquedas, sincronización y lotes.", "Configurar", icons.Library, false, func() { lyricsview.OpenSettings(u) })
	heading("Apariencia", "Personaliza el reproductor")
	theme := u.ActiveTheme()
	add("theme-design", "Tema", ui.DesignName(theme.Design)+" · Diseño de la interfaz", "Cambiar", icons.Disc3, false, func() { u.Navigate("Diseños") })
	add("theme-edit", "Paleta de colores", ui.PaletteName(theme)+" · "+ui.DesignName(theme.Design), "Elegir", icons.Palette, false, func() { u.Navigate("Temas") })
	if u.HasScene() {
		detail, label := "Se detienen al pausar u ocultar la ventana.", "Desactivar"
		if u.Library.AnimationsDisabled {
			detail, label = "Modo estático: sin movimiento decorativo.", "Activar"
		} else if u.AnimationSystemReduced {
			detail = "Movimiento reducido por las preferencias de Windows."
		}
		add("theme-motion", "Animaciones nativas", detail, label, icons.ChartNoAxesColumnIncreasing, !u.Library.AnimationsDisabled, func() { commands.SetAnimationsDisabled(u, !u.Library.AnimationsDisabled) })
	}
	heading("Reproducción", "Calidad y modo de salida")
	eqDetail := "10 bandas · Desactivado"
	if p.EqualizerOn {
		eqDetail = "10 bandas · Activado"
	}
	add("eq", "Ecualizador", eqDetail, "Configurar", icons.SlidersHorizontal, false, func() { u.Navigate("Ecualizador") })
	for _, m := range []string{"shared", "exclusive"} {
		mode, dev := m, p.DeviceID
		title, detail := "Salida compartida", "Convive con el sonido de Windows."
		if mode == "exclusive" {
			title = "Salida exclusiva"
			detail = "Entrega el dispositivo al reproductor."
		}
		selected := p.OutputMode == mode || (p.OutputMode == "" && mode == "shared")
		label := "Seleccionar"
		if selected {
			label = "Activa"
		}
		add("mode:"+mode, title, detail, label, icons.Volume2, selected, func() { u.Send(func(s ui.Service) error { s.SetAudioOptions(mode, dev); return nil }) })
	}
	heading("Dispositivo de salida", "Elige dónde escuchar")
	mode := p.OutputMode
	if mode == "" {
		mode = "shared"
	}
	label := "Seleccionar"
	if p.DeviceID == "" {
		label = "Activo"
	}
	add("default-output", "Predeterminado de Windows", "Dispositivo de salida del sistema", label, icons.Speaker, p.DeviceID == "", func() { u.Send(func(s ui.Service) error { s.SetAudioOptions(mode, ""); return nil }) })
	for _, d := range u.Library.OutputDevices {
		id := d.ID
		selected := id == p.DeviceID
		label := "Seleccionar"
		if selected {
			label = "Activo"
		}
		add("device:"+id, d.Name, "Dispositivo de audio", label, icons.Speaker, selected, func() { u.Send(func(s ui.Service) error { s.SetAudioOptions(mode, id); return nil }) })
	}
	heading("Sistema", "Herramientas y ayuda")
	add("diagnostics", "Diagnóstico", "Biblioteca, motor y avisos del escaneo.", "Abrir", icons.ChartNoAxesColumnIncreasing, false, func() { u.Navigate("Diagnóstico") })
	add("shortcuts", "Atajos de teclado", "Consulta los controles disponibles.", "Abrir", icons.Keyboard, false, func() { u.Navigate("Atajos") })
	// Pair short settings first; group audio and device rows together.
	return []nativeSettingSection{sections[0], sections[2], sections[1], sections[5], sections[3], sections[4]}
}

func SettingsPanel(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	if w < 1 || h < 1 {
		return
	}
	sections := nativeSettingsSections(u, p)
	// Use a centered maximum width, leaving breathing room on wide monitors.
	contentWidth := min(w, 1240)
	x += (w - contentWidth) / 2
	ui.Area(g, x, y, contentWidth, h, func(g ui.Context) {
		width := max(1, contentWidth-14)
		bands := geom.SettingsBands(width)
		material.List(u.Material, &u.SettingsList).Layout(g, len(bands), func(g ui.Context, i int) ui.Dimensions {
			band := bands[i]
			height := 0
			for j, idx := range band {
				section := sections[idx]
				r := geom.SettingsSectionGeometry(width, len(band), j)
				sectionHeight := geom.SettingsSectionHeight(len(section.entries))
				ui.Area(g, r.Min.X, 0, r.Dx(), sectionHeight, func(g ui.Context) {
					nativeSettingsGroup(u, g, r.Dx(), section)
				})
				height = max(height, sectionHeight)
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, height+12))}
		})
	})
}

func nativeSettingsGroup(u *ui.State, g ui.Context, w int, section nativeSettingSection) {
	h := geom.SettingsSectionHeight(len(section.entries))
	ui.FramedBox(g, 0, 0, w, h, ui.RadiusXL, 1, ui.Panel, ui.Line)
	u.Text(g, 16, 7, w-32, 25, section.title, ui.TextStyle{Size: ui.TypeSubheading, Bold: true})
	u.Caption(g, 16, 32, w-32, 19, section.detail, ui.Muted)
	ui.Divider(g, 14, 54, w-28)
	for i, row := range section.entries {
		y := geom.SettingsHeaderHeight + i*geom.SettingsRowHeight
		ui.Area(g, 8, y, w-16, geom.SettingsRowHeight, func(g ui.Context) {
			nativeSettingsRow(u, g, w-16, row)
		})
		if i+1 < len(section.entries) {
			ui.Divider(g, 58, y+geom.SettingsRowHeight-1, w-74)
		}
	}
}

func nativeSettingsRow(u *ui.State, g ui.Context, w int, row nativeSettingEntry) {
	q := geom.SettingsRowGeometry(w)
	if row.selected {
		ui.Box(g, 0, 2, w, q.Card.Dy()-4, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 7))
	}
	// An entire row is a keyboard-accessible clickable, with its original ID.
	hit := u.Button(g, "settings:"+row.id, 0, 0, w, q.Card.Dy(), nil, "", ui.Ink{}, row.title+" · "+row.actionLabel)
	ui.Box(g, q.Icon.Min.X, q.Icon.Min.Y, q.Icon.Dx(), q.Icon.Dy(), ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 12))
	ui.Icon(g, q.Icon.Min.X+8, q.Icon.Min.Y+8, 20, row.glyph, ui.Coral)
	u.Text(g, q.Copy.Min.X, q.Copy.Min.Y, q.Copy.Dx(), 25, row.title, ui.TextStyle{Size: ui.TypeBody, Bold: true})
	u.Caption(g, q.Copy.Min.X, q.Copy.Min.Y+25, q.Copy.Dx(), 22, row.detail, ui.Muted)
	if row.selected {
		ui.Box(g, q.Action.Max.X-72, q.Action.Min.Y+5, 70, 28, ui.RadiusPill, ui.Active)
		u.PlaybackAlignedText(g, q.Action.Max.X-72, q.Action.Min.Y+5, 70, 28, row.actionLabel, ui.TextStyle{Size: ui.TypeMicro, Color: ui.Coral, Bold: true, Align: text.Middle})
	} else {
		color := ui.Muted
		if row.id == "native-update" {
			color = ui.Coral
		}
		if q.Action.Dx() >= 88 {
			u.PlaybackAlignedText(g, q.Action.Min.X, q.Action.Min.Y, q.Action.Dx()-20, q.Action.Dy(), row.actionLabel, ui.TextStyle{Size: ui.TypeMicro, Color: color, Align: text.End})
		}
		ui.Icon(g, q.Action.Max.X-17, q.Action.Min.Y+(q.Action.Dy()-16)/2, 16, icons.ChevronRight, color)
	}
	if hit && row.action != nil {
		row.action()
	}
}

func nativeUpdatePhaseLabel(phase string) string {
	switch phase {
	case "checking":
		return "Buscando"
	case "available":
		return "Actualización disponible"
	case "current":
		return "Al día"
	case "downloading":
		return "Descargando y verificando"
	case "restarting":
		return "Reiniciando"
	case "error":
		return "No se pudo completar"
	default:
		return "Sin comprobar"
	}
}

func UpdatePanel(u *ui.State, g ui.Context, x, y, w, h int) {
	v := u.UpdateState.Snapshot()
	if u.UpdateConfirmVersion != v.Version || v.Busy {
		u.UpdateConfirmVersion = ""
	}
	if u.Button(g, "updates-back", x, y, 112, 36, icons.ArrowLeft, "Ajustes", ui.Line) {
		u.Navigate("Ajustes")
		return
	}
	u.Text(g, x+126, y, w-126, 36, "Canal estable · Windows x64 · GitHub", ui.TextStyle{Size: ui.TypeUI, Color: ui.Muted})
	y += 46
	// The two versions are distinct: no comparison result is invented.
	cells := geom.ActionCells(image.Rect(x, y, x+w, y+78), 2, 10)
	versions := []string{ui.AppVersion, v.Version}
	if versions[1] == "" {
		versions[1] = "Sin comprobar"
		switch v.Phase {
		case "current":
			versions[1] = "Al día"
		case "checking":
			versions[1] = "Consultando"
		case "error":
			versions[1] = "No comprobada"
		case "restarting":
			versions[1] = "Verificada"
		}
	}
	labels := []string{"VERSIÓN ACTUAL", "VERSIÓN DISPONIBLE"}
	for i, r := range cells {
		fill := ui.Panel
		if i == 1 && v.Version != "" {
			fill = palette.BlendTheme(ui.Panel, ui.Coral, 10)
		}
		ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusLG, fill)
		u.Text(g, r.Min.X+12, r.Min.Y+6, r.Dx()-24, 24, labels[i], ui.TextStyle{Size: ui.TypeMicro, Color: ui.Muted, Bold: true})
		color := ui.Foreground
		if i == 1 && v.Version != "" {
			color = ui.Coral
		}
		u.Text(g, r.Min.X+12, r.Min.Y+31, r.Dx()-24, 39, versions[i], ui.TextStyle{Size: ui.TypeSection, Color: color, Bold: true})
	}
	y += 90
	ui.Box(g, x, y, w, 84, ui.RadiusLG, ui.Panel)
	ui.Icon(g, x+12, y+12, 24, icons.RefreshCw, ui.Coral)
	statusW := w - 59
	if v.Bytes > 0 && !v.Busy {
		statusW -= 130
	}
	u.CardTitle(g, x+47, y+3, statusW, 26, nativeUpdatePhaseLabel(v.Phase))
	statusH := 42
	if !v.Checked.IsZero() && v.Phase != "error" {
		statusH = 26
		u.Caption(g, x+47, y+57, w-59, 22, "Última comprobación: "+v.Checked.Format("02/01/2006 15:04"), ui.Muted)
	}
	u.Text(g, x+47, y+29, w-59, statusH, v.Status, ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Lines: 2})
	if v.Bytes > 0 && !v.Busy {
		u.PlaybackAlignedText(g, x+w-134, y+4, 122, 24, fmt.Sprintf("%.1f MiB", float64(v.Bytes)/(1<<20)), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.End})
	}
	y += 94
	if v.Busy {
		msg := "La operación está en curso. No cierres la aplicación durante la actualización."
		if v.Phase == "checking" {
			msg = "Consultando el canal estable. No se descargará ningún ejecutable."
		}
		u.Caption(g, x, y, w, 40, msg, ui.Muted)
		return
	}
	if u.UpdateConfirmVersion != "" && v.Version != "" {
		ui.Box(g, x, y, w, 80, ui.RadiusLG, palette.BlendTheme(ui.Panel, ui.Coral, 8))
		u.Caption(g, x+12, y+4, w-24, 28, "Se descargará "+v.Version+", se verificará y Gio se reiniciará. Tu biblioteca se conserva.", ui.Foreground)
		a := geom.ActionCells(image.Rect(x+12, y+36, x+w-12, y+72), 2, 8)
		if u.PlaybackAction(g, "updates-cancel", a[0], nil, "Cancelar", ui.SurfaceRaised()) {
			u.UpdateConfirmVersion = ""
			g.Execute(op.InvalidateCmd{})
		}
		if u.PlaybackAction(g, "updates-confirm:"+v.Version, a[1], nil, "Confirmar actualización", ui.Coral) {
			version := u.UpdateConfirmVersion
			u.UpdateConfirmVersion = ""
			applyNativeUpdate(u, version)
			g.Execute(op.InvalidateCmd{})
		}
		return
	}
	actions := geom.ActionCells(image.Rect(x, y, x+w, y+40), 2, 8)
	checkTone := ui.Coral
	if v.Version != "" {
		checkTone = ui.SurfaceRaised()
	}
	if u.PlaybackAction(g, "updates-check", actions[0], icons.RefreshCw, "Buscar actualizaciones", checkTone) {
		CheckUpdates(u)
		g.Execute(op.InvalidateCmd{})
	}
	if v.Version != "" {
		if u.PlaybackAction(g, "updates-prepare:"+v.Version, actions[1], icons.Download, "Descargar e instalar", ui.Coral) {
			u.UpdateConfirmVersion = v.Version
			g.Execute(op.InvalidateCmd{})
		}
	} else {
		ui.Box(g, actions[1].Min.X, actions[1].Min.Y, actions[1].Dx(), actions[1].Dy(), ui.RadiusMD, ui.Panel)
		disabled := "Comprueba las versiones primero"
		if v.Phase == "current" {
			disabled = "Sin actualización disponible"
		}
		u.PlaybackAlignedText(g, actions[1].Min.X, actions[1].Min.Y, actions[1].Dx(), actions[1].Dy(), disabled, ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.Middle})
	}
	if h > 330 {
		u.Caption(g, x, y+48, w, 28, "Descarga HTTPS · Comprobación SHA-256 · Copia de seguridad y recuperación", ui.Muted)
	}
}
