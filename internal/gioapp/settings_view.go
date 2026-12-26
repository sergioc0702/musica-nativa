//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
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

func (u *ui) nativeSettingsSections(p PlaybackState) []nativeSettingSection {
	var sections []nativeSettingSection
	heading := func(title, detail string) {
		sections = append(sections, nativeSettingSection{title: title, detail: detail})
	}
	add := func(id, title, detail, label string, glyph []byte, selected bool, action func()) {
		last := &sections[len(sections)-1]
		last.entries = append(last.entries, nativeSettingEntry{id: id, title: title, detail: detail, actionLabel: label, glyph: glyph, selected: selected, action: action})
	}
	update := nativeUpdateUI.snapshot()
	heading("Aplicación", "Versión y mantenimiento")
	add("native-update", "Actualizaciones", "Gio "+appVersion+" · "+nativeUpdatePhaseLabel(update.Phase), "Abrir", icons.RefreshCw, false, func() { u.navigate("Actualizaciones") })
	heading("Biblioteca", "Tu colección y contenido local")
	add("library-folders", "Carpetas de música", fmt.Sprintf("%d carpetas configuradas", len(u.library.Folders)), "Gestionar", icons.FolderOpen, false, func() { u.navigate("Carpetas") })
	add("library-refresh", "Actualizar biblioteca", "Detecta canciones nuevas y cambios.", "Escanear", icons.RefreshCw, false, func() { u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil }) })
	add("lyrics", "Letras", "Búsquedas, sincronización y lotes.", "Configurar", icons.Library, false, u.openNativeLyricSettings)
	heading("Apariencia", "Personaliza el reproductor")
	theme := u.activeNativeTheme()
	add("theme-design", "Tema", nativeDesignName(theme.Design)+" · Diseño de la interfaz", "Cambiar", icons.Disc3, false, func() { u.navigate("Diseños") })
	add("theme-edit", "Paleta de colores", nativePaletteName(theme)+" · "+nativeDesignName(theme.Design), "Elegir", icons.Palette, false, func() { u.navigate("Temas") })
	if u.hasNativeScene() {
		detail, label := "Se detienen al pausar u ocultar la ventana.", "Desactivar"
		if u.library.AnimationsDisabled {
			detail, label = "Modo estático: sin movimiento decorativo.", "Activar"
		} else if u.animationSystemReduced {
			detail = "Movimiento reducido por las preferencias de Windows."
		}
		add("theme-motion", "Animaciones nativas", detail, label, icons.ChartNoAxesColumnIncreasing, !u.library.AnimationsDisabled, func() { u.setNativeAnimationsDisabled(!u.library.AnimationsDisabled) })
	}
	heading("Reproducción", "Calidad y modo de salida")
	eqDetail := "10 bandas · Desactivado"
	if p.EqualizerOn {
		eqDetail = "10 bandas · Activado"
	}
	add("eq", "Ecualizador", eqDetail, "Configurar", icons.SlidersHorizontal, false, func() { u.navigate("Ecualizador") })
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
		add("mode:"+mode, title, detail, label, icons.Volume2, selected, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, dev); return nil }) })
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
	add("default-output", "Predeterminado de Windows", "Dispositivo de salida del sistema", label, icons.Speaker, p.DeviceID == "", func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, ""); return nil }) })
	for _, d := range u.library.OutputDevices {
		id := d.ID
		selected := id == p.DeviceID
		label := "Seleccionar"
		if selected {
			label = "Activo"
		}
		add("device:"+id, d.Name, "Dispositivo de audio", label, icons.Speaker, selected, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, id); return nil }) })
	}
	heading("Sistema", "Herramientas y ayuda")
	add("diagnostics", "Diagnóstico", "Biblioteca, motor y avisos del escaneo.", "Abrir", icons.ChartNoAxesColumnIncreasing, false, func() { u.navigate("Diagnóstico") })
	add("shortcuts", "Atajos de teclado", "Consulta los controles disponibles.", "Abrir", icons.Keyboard, false, func() { u.navigate("Atajos") })
	// Pair short settings first; group audio and device rows together.
	return []nativeSettingSection{sections[0], sections[2], sections[1], sections[5], sections[3], sections[4]}
}
func (u *ui) settingsPanel(g ctx, x, y, w, h int, p PlaybackState) {
	if w < 1 || h < 1 {
		return
	}
	sections := u.nativeSettingsSections(p)
	// Use a centered maximum width, leaving breathing room on wide monitors.
	contentWidth := min(w, 1240)
	x += (w - contentWidth) / 2
	area(g, x, y, contentWidth, h, func(g ctx) {
		width := max(1, contentWidth-14)
		bands := geom.SettingsBands(width)
		material.List(u.th, &u.settingsList).Layout(g, len(bands), func(g ctx, i int) dim {
			band := bands[i]
			height := 0
			for j, idx := range band {
				section := sections[idx]
				r := geom.SettingsSectionGeometry(width, len(band), j)
				sectionHeight := geom.SettingsSectionHeight(len(section.entries))
				area(g, r.Min.X, 0, r.Dx(), sectionHeight, func(g ctx) {
					u.nativeSettingsGroup(g, r.Dx(), section)
				})
				height = max(height, sectionHeight)
			}
			return dim{Size: image.Pt(px(g, width), px(g, height+12))}
		})
	})
}

func (u *ui) nativeSettingsGroup(g ctx, w int, section nativeSettingSection) {
	h := geom.SettingsSectionHeight(len(section.entries))
	framedBox(g, 0, 0, w, h, radiusXL, 1, panel, line)
	u.text(g, 16, 7, w-32, 25, section.title, nativeTextStyle{Size: typeSubheading, Bold: true})
	u.caption(g, 16, 32, w-32, 19, section.detail, muted)
	divider(g, 14, 54, w-28)
	for i, row := range section.entries {
		y := geom.SettingsHeaderHeight + i*geom.SettingsRowHeight
		area(g, 8, y, w-16, geom.SettingsRowHeight, func(g ctx) {
			u.nativeSettingsRow(g, w-16, row)
		})
		if i+1 < len(section.entries) {
			divider(g, 58, y+geom.SettingsRowHeight-1, w-74)
		}
	}
}

func (u *ui) nativeSettingsRow(g ctx, w int, row nativeSettingEntry) {
	q := geom.SettingsRowGeometry(w)
	if row.selected {
		box(g, 0, 2, w, q.Card.Dy()-4, radiusMD, blendTheme(panel, coral, 7))
	}
	// An entire row is a keyboard-accessible clickable, with its original ID.
	hit := u.button(g, "settings:"+row.id, 0, 0, w, q.Card.Dy(), nil, "", ink{}, row.title+" · "+row.actionLabel)
	box(g, q.Icon.Min.X, q.Icon.Min.Y, q.Icon.Dx(), q.Icon.Dy(), radiusMD, blendTheme(panel, coral, 12))
	icon(g, q.Icon.Min.X+8, q.Icon.Min.Y+8, 20, row.glyph, coral)
	u.text(g, q.Copy.Min.X, q.Copy.Min.Y, q.Copy.Dx(), 25, row.title, nativeTextStyle{Size: typeBody, Bold: true})
	u.caption(g, q.Copy.Min.X, q.Copy.Min.Y+25, q.Copy.Dx(), 22, row.detail, muted)
	if row.selected {
		box(g, q.Action.Max.X-72, q.Action.Min.Y+5, 70, 28, radiusPill, active)
		u.playbackAlignedText(g, q.Action.Max.X-72, q.Action.Min.Y+5, 70, 28, row.actionLabel, nativeTextStyle{Size: typeMicro, Color: coral, Bold: true, Align: text.Middle})
	} else {
		color := muted
		if row.id == "native-update" {
			color = coral
		}
		if q.Action.Dx() >= 88 {
			u.playbackAlignedText(g, q.Action.Min.X, q.Action.Min.Y, q.Action.Dx()-20, q.Action.Dy(), row.actionLabel, nativeTextStyle{Size: typeMicro, Color: color, Align: text.End})
		}
		icon(g, q.Action.Max.X-17, q.Action.Min.Y+(q.Action.Dy()-16)/2, 16, icons.ChevronRight, color)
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
func (u *ui) nativeUpdatePanel(g ctx, x, y, w, h int) {
	v := nativeUpdateUI.snapshot()
	if u.updateConfirmVersion != v.Version || v.Busy {
		u.updateConfirmVersion = ""
	}
	if u.button(g, "updates-back", x, y, 112, 36, icons.ArrowLeft, "Ajustes", line) {
		u.navigate("Ajustes")
		return
	}
	u.text(g, x+126, y, w-126, 36, "Canal estable · Windows x64 · GitHub", nativeTextStyle{Size: typeUI, Color: muted})
	y += 46
	// The two versions are distinct: no comparison result is invented.
	cells := geom.ActionCells(image.Rect(x, y, x+w, y+78), 2, 10)
	versions := []string{appVersion, v.Version}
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
		fill := panel
		if i == 1 && v.Version != "" {
			fill = blendTheme(panel, coral, 10)
		}
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusLG, fill)
		u.text(g, r.Min.X+12, r.Min.Y+6, r.Dx()-24, 24, labels[i], nativeTextStyle{Size: typeMicro, Color: muted, Bold: true})
		color := fg
		if i == 1 && v.Version != "" {
			color = coral
		}
		u.text(g, r.Min.X+12, r.Min.Y+31, r.Dx()-24, 39, versions[i], nativeTextStyle{Size: typeSection, Color: color, Bold: true})
	}
	y += 90
	box(g, x, y, w, 84, radiusLG, panel)
	icon(g, x+12, y+12, 24, icons.RefreshCw, coral)
	statusW := w - 59
	if v.Bytes > 0 && !v.Busy {
		statusW -= 130
	}
	u.cardTitle(g, x+47, y+3, statusW, 26, nativeUpdatePhaseLabel(v.Phase))
	statusH := 42
	if !v.Checked.IsZero() && v.Phase != "error" {
		statusH = 26
		u.caption(g, x+47, y+57, w-59, 22, "Última comprobación: "+v.Checked.Format("02/01/2006 15:04"), muted)
	}
	u.text(g, x+47, y+29, w-59, statusH, v.Status, nativeTextStyle{Size: typeCaption, Color: muted, Lines: 2})
	if v.Bytes > 0 && !v.Busy {
		u.playbackAlignedText(g, x+w-134, y+4, 122, 24, fmt.Sprintf("%.1f MiB", float64(v.Bytes)/(1<<20)), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
	}
	y += 94
	if v.Busy {
		msg := "La operación está en curso. No cierres la aplicación durante la actualización."
		if v.Phase == "checking" {
			msg = "Consultando el canal estable. No se descargará ningún ejecutable."
		}
		u.caption(g, x, y, w, 40, msg, muted)
		return
	}
	if u.updateConfirmVersion != "" && v.Version != "" {
		box(g, x, y, w, 80, radiusLG, blendTheme(panel, coral, 8))
		u.caption(g, x+12, y+4, w-24, 28, "Se descargará "+v.Version+", se verificará y Gio se reiniciará. Tu biblioteca se conserva.", fg)
		a := geom.ActionCells(image.Rect(x+12, y+36, x+w-12, y+72), 2, 8)
		if u.playbackAction(g, "updates-cancel", a[0], nil, "Cancelar", surfaceRaised()) {
			u.updateConfirmVersion = ""
			g.Execute(op.InvalidateCmd{})
		}
		if u.playbackAction(g, "updates-confirm:"+v.Version, a[1], nil, "Confirmar actualización", coral) {
			version := u.updateConfirmVersion
			u.updateConfirmVersion = ""
			u.applyNativeUpdate(version)
			g.Execute(op.InvalidateCmd{})
		}
		return
	}
	actions := geom.ActionCells(image.Rect(x, y, x+w, y+40), 2, 8)
	checkTone := coral
	if v.Version != "" {
		checkTone = surfaceRaised()
	}
	if u.playbackAction(g, "updates-check", actions[0], icons.RefreshCw, "Buscar actualizaciones", checkTone) {
		u.checkNativeUpdates()
		g.Execute(op.InvalidateCmd{})
	}
	if v.Version != "" {
		if u.playbackAction(g, "updates-prepare:"+v.Version, actions[1], icons.Download, "Descargar e instalar", coral) {
			u.updateConfirmVersion = v.Version
			g.Execute(op.InvalidateCmd{})
		}
	} else {
		box(g, actions[1].Min.X, actions[1].Min.Y, actions[1].Dx(), actions[1].Dy(), radiusMD, panel)
		disabled := "Comprueba las versiones primero"
		if v.Phase == "current" {
			disabled = "Sin actualización disponible"
		}
		u.playbackAlignedText(g, actions[1].Min.X, actions[1].Min.Y, actions[1].Dx(), actions[1].Dy(), disabled, nativeTextStyle{Size: typeCaption, Color: muted, Align: text.Middle})
	}
	if h > 330 {
		u.caption(g, x, y+48, w, 28, "Descarga HTTPS · Comprobación SHA-256 · Copia de seguridad y recuperación", muted)
	}
}
