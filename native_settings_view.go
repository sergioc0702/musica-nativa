//go:build gio

package main

import (
	"fmt"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
)

type nativeSettingEntry struct {
	id, title, detail, actionLabel string
	glyph                          []byte
	selected, heading              bool
	action                         func()
}

func (u *ui) nativeSettingsEntries(p PlaybackState) []nativeSettingEntry {
	var entries []nativeSettingEntry
	heading := func(title string) { entries = append(entries, nativeSettingEntry{title: title, heading: true}) }
	add := func(id, title, detail, label string, glyph []byte, selected bool, action func()) {
		entries = append(entries, nativeSettingEntry{id, title, detail, label, glyph, selected, false, action})
	}
	update := nativeUpdateUI.snapshot()
	heading("Aplicación")
	add("native-update", "Actualizaciones", "Gio "+appVersion+" · "+nativeUpdatePhaseLabel(update.Phase), "Abrir", icons.NavigationRefresh, update.Phase == "available", func() { u.navigate("Actualizaciones") })
	heading("Biblioteca")
	add("library-folders", "Carpetas de música", fmt.Sprintf("%d carpetas configuradas", len(u.library.Folders)), "Gestionar", icons.FileFolderOpen, false, func() { u.navigate("Carpetas") })
	add("library-refresh", "Actualizar biblioteca", "Detecta canciones nuevas y cambios.", "Escanear", icons.NavigationRefresh, false, func() { u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil }) })
	add("lyrics", "Letras", "Búsquedas, sincronización y lotes.", "Configurar", icons.AVLibraryMusic, false, u.openNativeLyricSettings)
	heading("Apariencia")
	add("theme-edit", "Temas y fondos", u.activeNativeTheme().Name+" · Tema actual", "Galería", icons.ImagePalette, false, func() { u.navigate("Temas") })
	for _, t := range u.library.Themes {
		id := t.ID
		selected := id == u.library.ActiveTheme
		label := "Usar"
		detail := "Tema personalizado"
		if t.BuiltIn {
			detail = "Tema incluido"
		}
		if selected {
			label = "En uso"
		}
		add("theme:"+id, t.Name, detail, label, icons.ImagePalette, selected, func() { u.applyNativeTheme(id) })
	}
	heading("Audio")
	add("eq", "Ecualizador", "10 bandas y preajustes", "Configurar", icons.AVEqualizer, p.EqualizerOn, func() { u.navigate("Ecualizador") })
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
		add("mode:"+mode, title, detail, label, icons.AVVolumeUp, selected, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, dev); return nil }) })
	}
	mode := p.OutputMode
	if mode == "" {
		mode = "shared"
	}
	label := "Seleccionar"
	if p.DeviceID == "" {
		label = "Activo"
	}
	add("default-output", "Predeterminado de Windows", "Dispositivo de salida del sistema", label, icons.HardwareSpeaker, p.DeviceID == "", func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, ""); return nil }) })
	for _, d := range u.library.OutputDevices {
		id := d.ID
		selected := id == p.DeviceID
		label := "Seleccionar"
		if selected {
			label = "Activo"
		}
		add("device:"+id, d.Name, "Dispositivo de audio", label, icons.HardwareSpeaker, selected, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, id); return nil }) })
	}
	heading("Sistema")
	add("diagnostics", "Diagnóstico", "Biblioteca, motor y avisos del escaneo.", "Abrir", icons.ActionAssessment, false, func() { u.navigate("Diagnóstico") })
	add("shortcuts", "Atajos de teclado", "Consulta los controles disponibles.", "Abrir", icons.HardwareKeyboard, false, func() { u.navigate("Atajos") })
	return entries
}
func (u *ui) settingsPanel(g ctx, x, y, w, h int, p PlaybackState) {
	rows := u.nativeSettingsEntries(p)
	area(g, x, y, w, h, func(g ctx) {
		material.List(u.th, &u.settingsList).Layout(g, len(rows), func(g ctx, i int) dim {
			row := rows[i]
			width := w - 14
			if row.heading {
				u.sectionTitle(g, 0, 5, width, 32, row.title)
				return dim{Size: image.Pt(px(g, width), px(g, 39))}
			}
			q := nativeSettingsRowGeometry(width)
			fill := panel
			if row.selected {
				fill = blendTheme(panel, coral, 6)
			}
			box(g, 0, 0, width, q.Card.Dy(), radiusLG, fill)
			box(g, q.Icon.Min.X, q.Icon.Min.Y, q.Icon.Dx(), q.Icon.Dy(), radiusMD, blendTheme(panel, coral, 12))
			icon(g, q.Icon.Min.X+7, q.Icon.Min.Y+7, 22, row.glyph, coral)
			u.text(g, q.Copy.Min.X, q.Copy.Min.Y, q.Copy.Dx(), 27, row.title, nativeTextStyle{Size: typeTitle, Bold: true})
			u.caption(g, q.Copy.Min.X, q.Copy.Min.Y+29, q.Copy.Dx(), 21, row.detail, muted)
			tone := surfaceRaised()
			if row.selected {
				tone = active
			}
			if row.id == "native-update" {
				tone = coral
			}
			if u.playbackAction(g, "settings:"+row.id, q.Action, nil, row.actionLabel, tone) && row.action != nil {
				row.action()
			}
			return dim{Size: image.Pt(px(g, width), px(g, q.Card.Dy()+6))}
		})
	})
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
	if u.button(g, "updates-back", x, y, 112, 36, icons.NavigationArrowBack, "Ajustes", line) {
		u.navigate("Ajustes")
		return
	}
	u.text(g, x+126, y, w-126, 36, "Canal estable · Windows x64 · GitHub", nativeTextStyle{Size: typeUI, Color: muted})
	y += 46
	// The two versions are distinct: no comparison result is invented.
	cells := nativeActionCells(image.Rect(x, y, x+w, y+78), 2, 10)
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
	icon(g, x+12, y+12, 24, icons.NavigationRefresh, coral)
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
		a := nativeActionCells(image.Rect(x+12, y+36, x+w-12, y+72), 2, 8)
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
	actions := nativeActionCells(image.Rect(x, y, x+w, y+40), 2, 8)
	checkTone := coral
	if v.Version != "" {
		checkTone = surfaceRaised()
	}
	if u.playbackAction(g, "updates-check", actions[0], icons.NavigationRefresh, "Buscar actualizaciones", checkTone) {
		u.checkNativeUpdates()
		g.Execute(op.InvalidateCmd{})
	}
	if v.Version != "" {
		if u.playbackAction(g, "updates-prepare:"+v.Version, actions[1], icons.FileFileDownload, "Descargar e instalar", coral) {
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
