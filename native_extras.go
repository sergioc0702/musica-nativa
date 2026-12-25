//go:build gio

package main

import (
	"fmt"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"math"
	"slices"
	"strings"
)

type nativePreset struct {
	id, name string
	bands    []float64
}

var nativeEQPresets = []nativePreset{
	{"flat", "Plano", []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
	{"bass", "Graves", []float64{6, 5.5, 4.5, 3, 1, 0, 0, 0, 0, 0}},
	{"treble", "Agudos", []float64{0, 0, 0, 0, 0, .5, 1.5, 3, 4.5, 5.5}},
	{"vocal", "Voz", []float64{-2, -2, -1, 0, 1.5, 3, 3.5, 2.5, 1, 0}},
	{"rock", "Rock", []float64{4.5, 3.5, 2, .5, -1, -1, .5, 2, 3.5, 4.5}},
	{"pop", "Pop", []float64{-1, 0, 1.5, 3, 3.5, 2.5, 1, 0, -.5, -1}},
	{"electronic", "Electrónica", []float64{5, 4.5, 2.5, 0, -1.5, -.5, 1, 2.5, 3.5, 4}},
	{"jazz", "Jazz", []float64{3, 2, 1, 1.5, -1, -1, 0, 1, 2, 3}},
	{"classical", "Clásica", []float64{3.5, 2.5, 1.5, 1, -.5, -.5, 0, 1.5, 2.5, 3}},
	{"acoustic", "Acústico", []float64{3, 2.5, 2, 1, 1.5, 1.5, 2, 2.5, 2, 1.5}},
}

func nativeEQPreset(id string) []float64 {
	for _, p := range nativeEQPresets {
		if p.id == id {
			return slices.Clone(p.bands)
		}
	}
	return nil
}
func (u *ui) setNativePreset(id string) {
	bands := nativeEQPreset(id)
	if bands == nil {
		return
	}
	u.send(func(s *LibraryService) error { s.SetEqualizer(true, bands); return nil })
}
func (u *ui) equalizerPanel(g ctx, x, y, w, h int, p PlaybackState) {
	y0 := y
	if u.button(g, "eq-return", x, y0, 112, 36, icons.NavigationArrowBack, "Ajustes", line) {
		u.navigate("Ajustes")
	}
	label := "Activar"
	if p.EqualizerOn {
		label = "Desactivar"
	}
	if u.button(g, "eq-enable", x+118, y0, 140, 36, icons.AVEqualizer, label, coral) {
		u.send(func(s *LibraryService) error {
			st := s.player.State()
			s.SetEqualizer(!st.EqualizerOn, st.Equalizer)
			return nil
		})
	}
	if u.button(g, "eq-reset", x+264, y0, 140, 36, icons.AVReplay, "Restablecer", line) {
		u.send(func(s *LibraryService) error {
			st := s.player.State()
			s.SetEqualizer(st.EqualizerOn, make([]float64, 10))
			return nil
		})
	}
	y += 48
	current := "Personalizado"
	for _, a := range nativeEQPresets {
		if slices.Equal(a.bands, p.Equalizer) {
			current = a.name
			break
		}
	}
	u.text(g, x, y, w, 28, "Preajuste: "+current, nativeTextStyle{Size: typeBody, Color: fg, Bold: true})
	y += 32
	cols := 5
	if w < 600 {
		cols = 3
	}
	cell := (w - 6*(cols-1)) / cols
	for i, preset := range nativeEQPresets {
		fill := line
		if preset.name == current {
			fill = active
		}
		if u.button(g, "eq-preset-"+preset.id, x+(i%cols)*(cell+6), y+(i/cols)*38, cell, 32, nil, preset.name, fill) {
			u.setNativePreset(preset.id)
		}
	}
	y += (len(nativeEQPresets)+cols-1)/cols*38 + 10
	if w >= 570 && y0+h-y >= 194 {
		u.nativeEQGraph(g, x, y, w, y0+h-y, p)
		return
	}
	// Direct ten-band controls, snap to the same half-decibel increments as the web entry.
	area(g, x, y, w, max(0, y0+h-y), func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, 10, func(g ctx, i int) dim {
			f := []string{"31 Hz", "62 Hz", "125 Hz", "250 Hz", "500 Hz", "1 kHz", "2 kHz", "4 kHz", "8 kHz", "16 kHz"}[i]
			gain := 0.0
			if i < len(p.Equalizer) {
				gain = p.Equalizer[i]
			}
			u.text(g, 6, 0, 80, 42, f, nativeTextStyle{Size: typeUI, Color: fg, Bold: true})
			v := &u.eqSliders[i]
			area(g, 94, 0, w-200, 42, func(g ctx) {
				if v.Update(g) {
					next := math.Round((float64(v.Value)*24-12)*2) / 2
					u.send(func(s *LibraryService) error {
						st := s.player.State()
						if len(st.Equalizer) != 10 {
							return fmt.Errorf("ecualizador no disponible")
						}
						bands := slices.Clone(st.Equalizer)
						bands[i] = next
						s.SetEqualizer(st.EqualizerOn, bands)
						return nil
					})
				} else if !v.Dragging() {
					v.Value = float32((gain + 12) / 24)
				}
				style := material.Slider(u.th, v)
				style.Color = coral
				style.Layout(g)
			})
			u.text(g, w-95, 0, 78, 42, fmt.Sprintf("%+.1f dB", gain), nativeTextStyle{Size: typeUI, Color: muted})
			return dim{Size: imagePoint(px(g, w-14), px(g, 48))}
		})
	})
}
func (u *ui) folderPanel(g ctx, x, y, w, h int) {
	if u.button(g, "folders-return", x, y, 112, 36, icons.NavigationArrowBack, "Ajustes", line) {
		u.navigate("Ajustes")
	}
	if u.button(g, "folders-add", x+118, y, 152, 36, icons.ContentAdd, "Añadir carpeta", coral) {
		u.chooseFolder()
	}
	if u.button(g, "folders-refresh", x+276, y, 130, 36, icons.NavigationRefresh, "Actualizar", line) {
		u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil })
	}
	u.text(g, x, y+43, w, 28, "Quitar una carpeta solo retira sus pistas de la biblioteca; no borra archivos.", nativeTextStyle{Size: typeUI, Color: muted})
	if len(u.library.Folders) == 0 {
		u.emptyState(g, x, y+78, w, "No hay carpetas", "Añade una para empezar.")
		return
	}
	area(g, x, y+78, w, h-78, func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, len(u.library.Folders), func(g ctx, i int) dim {
			path := u.library.Folders[i]
			u.text(g, 10, 3, w-150, 42, path, nativeTextStyle{Size: typeUI, Color: fg, Bold: true})
			confirm := u.folderRemove == path
			label := "Quitar"
			if confirm {
				label = "Confirmar"
			}
			if u.button(g, fmt.Sprintf("folder-remove-%d", i), w-136, 2, 120, 42, icons.ContentRemove, label, line) {
				u.removeNativeFolder(path)
			}
			return dim{Size: imagePoint(px(g, w-14), px(g, 48))}
		})
	})
}
func editQueueOrder(q *playQueue, expected []string, row int, action string) error {
	if !slices.Equal(expected, q.ids) || row < 0 || row >= len(q.ids) {
		return fmt.Errorf("La cola cambió. Selecciona la pista de nuevo.")
	}
	if q.mode.Shuffle {
		return fmt.Errorf("Desactiva el modo aleatorio antes de editar el orden.")
	}
	switch action {
	case "up", "down":
		other := row - 1
		if action == "down" {
			other = row + 1
		}
		if other < 0 || other >= len(q.ids) {
			return nil
		}
		q.ids[row], q.ids[other] = q.ids[other], q.ids[row]
		if q.at == row {
			q.at = other
		} else if q.at == other {
			q.at = row
		}
	case "remove":
		if row == q.at {
			return fmt.Errorf("No quites la pista actual; cambia a otra primero.")
		}
		q.ids = slices.Delete(q.ids, row, row+1)
		if row < q.at {
			q.at--
		}
	default:
		return fmt.Errorf("Acción desconocida")
	}
	q.ordered = slices.Clone(q.ids)
	return nil
}
func (s *LibraryService) nativeEditQueue(expected []string, row int, action string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return editQueueOrder(s.queue, expected, row, action)
}
func nativeTrackIDs(rows []song) []string {
	out := make([]string, 0, len(rows))
	for _, t := range rows {
		out = append(out, t.ID)
	}
	return out
}
func (u *ui) queueEdit(action string) {
	if u.page != "Cola" || u.query != "" || u.selected < 0 || u.selected >= len(u.rows) {
		u.msg = "Selecciona una pista sin filtro antes de editar la cola."
		return
	}
	ids, row := nativeTrackIDs(u.rows), u.selected
	u.send(func(s *LibraryService) error { return s.nativeEditQueue(ids, row, action) })
	u.queueDirty = true
	if action == "up" && row > 0 {
		u.selected = row - 1
	}
	if action == "down" && row < len(ids)-1 {
		u.selected = row + 1
	}
}
func (u *ui) playNativeQueueAt(i int) {
	if i < 0 || i >= len(u.rows) {
		return
	}
	id := u.rows[i].ID
	if u.query != "" {
		u.send(func(s *LibraryService) error { return s.PlayTrack(id) })
		return
	}
	u.playNativeQueueSnapshot(u.rows, i)
}
func (u *ui) playNativeQueueSnapshot(rows []song, i int) {
	if i < 0 || i >= len(rows) {
		return
	}
	id := rows[i].ID
	expected := nativeTrackIDs(rows)
	u.send(func(s *LibraryService) error {
		s.mu.Lock()
		if !slices.Equal(s.queue.ids, expected) {
			s.mu.Unlock()
			return fmt.Errorf("Cola actualizada; selecciona otra vez.")
		}
		old := s.queue.at
		s.queue.at = i
		s.mu.Unlock()
		if e := s.playTrackWithoutQueueChange(id); e != nil {
			s.mu.Lock()
			if slices.Equal(s.queue.ids, expected) && s.queue.at == i {
				s.queue.at = old
			}
			s.mu.Unlock()
			return e
		}
		return nil
	})
	u.queueDirty = true
}
func (u *ui) queuePanel(g ctx, x, y, w, h int, p PlaybackState) {
	note := "Selecciona una pista y pulsa Reproducir. Edita con Subir/Bajar/Quitar."
	if u.query != "" {
		note = "Borra la búsqueda para editar el orden."
	}
	if u.service.PlayMode().Shuffle {
		note = "Desactiva aleatorio para reordenar la cola."
	}
	u.text(g, x, y, w, 28, note, nativeTextStyle{Size: typeUI, Color: muted})
	labels := []string{"Reproducir", "Subir", "Bajar", "Quitar"}
	ids := []string{"queue-play", "queue-up", "queue-down", "queue-remove"}
	actions := []string{"play", "up", "down", "remove"}
	width := (w - 18) / 4
	for i, label := range labels {
		if u.button(g, ids[i], x+i*(width+6), y+32, width, 34, nil, label, line) {
			if actions[i] == "play" {
				u.playNativeQueueAt(u.selected)
			} else {
				u.queueEdit(actions[i])
			}
		}
	}
	if len(u.rows) > 0 {
		u.table(g, x, y+74, w, h-74, p)
	}
}

var nativeShortcutRows = [][2]string{
	{"Espacio", "Reproducir / pausar"}, {"Ctrl + → / ←", "Siguiente / anterior"}, {"→ / ←", "Adelantar / retroceder 5 segundos"},
	{"Ctrl + ↑ / ↓", "Subir / bajar volumen"}, {"↑ / ↓", "Seleccionar pista"}, {"Enter", "Reproducir selección"},
	{"S / R", "Aleatorio / repetir"}, {"E / L / C", "Ecualizador / letras / cola"}, {"Ctrl + K", "Buscar"}, {"?", "Mostrar atajos"}, {"Esc", "Volver / cerrar"},
}

func (u *ui) shortcutsPanel(g ctx, x, y, w, h int) {
	if u.button(g, "shortcuts-return", x, y, 130, 35, icons.NavigationArrowBack, "Volver", line) {
		u.navigate("Ajustes")
	}
	area(g, x, y+45, w, h-45, func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, len(nativeShortcutRows), func(g ctx, i int) dim {
			r := nativeShortcutRows[i]
			u.text(g, 5, 0, w/3, 44, r[0], nativeTextStyle{Size: typeBody, Color: coral, Bold: true})
			u.text(g, w/3+5, 0, w*2/3-15, 44, r[1], nativeTextStyle{Size: typeUI, Color: fg})
			return dim{Size: imagePoint(px(g, w-14), px(g, 48))}
		})
	})
}
func (u *ui) toggleNativeSpecial(page string) {
	if u.page == page {
		u.navigate("Canciones")
	} else {
		u.navigate(page)
	}
}
func (u *ui) shortcutLyrics() {
	if u.page == "Letras" {
		u.navigate("Canciones")
		return
	}
	if !u.libraryLoaded {
		return
	}
	path := u.service.player.State().Path
	for _, t := range u.library.Tracks {
		if t.Path == path {
			u.openLyrics(t.ID)
			return
		}
	}
	if u.selected >= 0 && u.selected < len(u.rows) {
		u.openLyrics(u.rows[u.selected].ID)
	}
}
func (u *ui) clearFilterForQueue() {
	if strings.TrimSpace(u.search.Text()) != "" {
		u.search.SetText("")
		u.filter()
	}
}

func (u *ui) removeNativeFolder(path string) {
	if u.folderRemove != path {
		u.folderRemove = path
		return
	}
	u.folderRemove = ""
	u.changeLibrary(func(s *LibraryService) error { return s.RemoveMusicFolder(path) })
}
func (u *ui) handleNativeExtraKeys(g ctx) bool {
	if !u.libraryLoaded {
		return false
	}
	ev, ok := g.Event(
		key.Filter{Name: key.NameRightArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameLeftArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameUpArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameDownArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameRightArrow}, key.Filter{Name: key.NameLeftArrow},
		key.Filter{Name: "S"}, key.Filter{Name: "R"}, key.Filter{Name: "E"}, key.Filter{Name: "L"}, key.Filter{Name: "C"}, key.Filter{Name: "?", Optional: key.ModShift})
	if !ok {
		return false
	}
	e, ok := ev.(key.Event)
	if !ok || e.State != key.Press {
		return true
	}
	p := u.service.player.State()
	switch e.Name {
	case key.NameRightArrow:
		if e.Modifiers.Contain(key.ModCtrl) {
			u.control("next", 0)
		} else {
			u.control("seek", int(min(p.DurationMs, p.PositionMs+5000)))
		}
	case key.NameLeftArrow:
		if e.Modifiers.Contain(key.ModCtrl) {
			u.control("prev", 0)
		} else {
			u.control("seek", int(max(0, p.PositionMs-5000)))
		}
	case key.NameUpArrow:
		u.control("volume", min(100, p.Volume+5))
	case key.NameDownArrow:
		u.control("volume", max(0, p.Volume-5))
	case "S":
		u.control("shuffle", 0)
	case "R":
		u.control("repeat", 0)
	case "E":
		u.toggleNativeSpecial("Ecualizador")
	case "L":
		u.shortcutLyrics()
	case "C":
		u.toggleNativeSpecial("Cola")
	case "?":
		u.toggleNativeSpecial("Atajos")
	}
	return true
}

func (u *ui) diagnosticPanel(g ctx, x, y, w, h int, p PlaybackState) {
	if u.button(g, "diagnostic-return", x, y, 112, 36, icons.NavigationArrowBack, "Ajustes", line) {
		u.navigate("Ajustes")
	}
	if u.button(g, "diagnostic-refresh", x+118, y, 180, 36, icons.NavigationRefresh, "Actualizar biblioteca", line) {
		u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil })
	}
	rows := []string{"Versión: " + u.library.Version + " (Gio / Win64)", fmt.Sprintf("Pistas: %d · Carpetas: %d · Dispositivos: %d", len(u.library.Tracks), len(u.library.Folders), len(u.library.OutputDevices)),
		"Salida: " + p.OutputMode, fmt.Sprintf("Escaneo: %s · detectadas: %d · total: %d", u.scanProgress.Phase, u.scanProgress.Discovered, u.scanProgress.Total), u.scanProgress.Message}
	for _, issue := range u.scanProgress.Issues[:min(25, len(u.scanProgress.Issues))] {
		rows = append(rows, "Aviso: "+issue)
	}
	if len(u.scanProgress.Issues) > 25 {
		rows = append(rows, fmt.Sprintf("%d avisos adicionales", len(u.scanProgress.Issues)-25))
	}
	area(g, x, y+45, w, h-45, func(g ctx) {
		material.List(u.th, &u.extraList).Layout(g, len(rows), func(g ctx, i int) dim {
			u.text(g, 10, 0, w-25, 44, rows[i], nativeTextStyle{Size: typeUI, Color: fg})
			return dim{Size: imagePoint(px(g, w-14), px(g, 48))}
		})
	})
}

func (u *ui) nativeEQGraph(g ctx, x, y, w, h int, p PlaybackState) {
	card(g, x, y, w, h, radiusLG, surfaceSunken())
	frequencies := [10]string{"31", "62", "125", "250", "500", "1k", "2k", "4k", "8k", "16k"}
	height := max(80, h-72)
	start := x + 37
	cell := max(1, (w-47)/10)
	for j, label := range []string{"+12", "0", "−12"} {
		yy := y + 29 + j*(height/2)
		u.caption(g, x+4, yy-10, 33, 22, label, muted)
		divider(g, start, yy, w-47)
	}
	for i, frequency := range frequencies {
		xx := start + i*cell
		gain := 0.0
		if i < len(p.Equalizer) {
			gain = p.Equalizer[i]
		}
		u.text(g, xx, y+4, cell, 24, fmt.Sprintf("%+.1f", gain), nativeTextStyle{Size: typeMicro, Color: fg})
		area(g, xx+max(0, (cell-36)/2), y+29, min(36, cell), height, func(g ctx) {
			v := &u.eqSliders[i]
			if v.Update(g) {
				next := math.Round((float64(v.Value)*24-12)*2) / 2
				u.send(func(s *LibraryService) error {
					st := s.player.State()
					if len(st.Equalizer) != 10 {
						return fmt.Errorf("Ecualizador no disponible")
					}
					bands := slices.Clone(st.Equalizer)
					bands[i] = next
					s.SetEqualizer(st.EqualizerOn, bands)
					return nil
				})
			} else if !v.Dragging() {
				v.Value = float32((gain + 12) / 24)
			}
			style := material.Slider(u.th, v)
			style.Axis = layout.Vertical
			style.Color = coral
			style.Layout(g)
		})
		u.caption(g, xx, y+height+36, cell, 27, frequency+" Hz", muted)
	}
}
