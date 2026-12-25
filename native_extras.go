//go:build gio

package main

import (
	"fmt"
	"gioui.org/io/key"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"slices"
	"strings"
)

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
