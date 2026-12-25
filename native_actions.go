//go:build gio

package main

import (
	"fmt"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
	"strings"
)

type playlistViewResult struct {
	id         string
	generation uint64
	rows       []song
	err        error
}

func (u *ui) changeLibrary(action command) {
	u.send(func(s *LibraryService) error {
		if err := action(s); err != nil {
			return err
		}
		u.reload()
		return nil
	})
}
func (u *ui) loadPlaylist(id string) {
	u.playlistGeneration++
	generation := u.playlistGeneration
	u.send(func(s *LibraryService) error {
		tracks, err := s.GetPlaylistTracks(id)
		select {
		case u.playlistResults <- playlistViewResult{id, generation, tracks, err}:
		case <-u.stop:
		}
		return nil
	})
}
func (u *ui) openPlaylist(id string) {
	u.playlistID = id
	u.playlistRows = nil
	u.confirmPlaylistDelete = false
	u.navigate("Lista")
	u.loadPlaylist(id)
}
func (u *ui) removeSelectedFromPlaylist() {
	if u.selected < 0 || u.selected >= len(u.rows) || u.playlistID == "" {
		return
	}
	id, track := u.playlistID, u.rows[u.selected].ID
	u.changeLibrary(func(s *LibraryService) error { return s.RemoveTrackFromPlaylist(id, track) })
}
func (u *ui) trackActions(g ctx, x, y, w int, t song) {
	iconFav := icons.ActionFavoriteBorder
	if t.Favorite {
		iconFav = icons.ActionFavorite
	}
	if u.button(g, "heart", x, y, 38, 35, iconFav, "", line) {
		u.toggleNativeFavorite(t.ID)
	}
	if u.button(g, "addqueue", x+44, y, 38, 35, icons.AVQueueMusic, "", line) {
		id := t.ID
		u.send(func(s *LibraryService) error { return s.AddToQueue(id) })
	}
	if u.button(g, "addtoplaylist", x+88, y, 38, 35, icons.AVPlaylistAdd, "", line) {
		u.playlistPendingTrack = t.ID
		u.navigate("Playlists")
	}
	mode := u.service.PlayMode().Repeat
	fill := line
	ic := icons.AVRepeat
	if mode != RepeatOff {
		fill = active
	}
	if mode == RepeatOne {
		ic = icons.AVRepeatOne
	}
	if w >= 171 && u.button(g, "repeat", x+132, y, 38, 35, ic, "", fill) {
		u.control("repeat", 0)
	}
}
func (u *ui) playlistsPanel(g ctx, x, y, w, h int) {
	u.inputField(g, x, y, w-122, 40, 12, &u.playlistName, "Nombre de la lista", typeBody)
	if u.button(g, "createpl", x+w-110, y, 110, 40, icons.ContentAdd, "Crear", coral) {
		name := strings.TrimSpace(u.playlistName.Text())
		if name == "" {
			u.msg = "Escribe un nombre"
		} else {
			u.createNativePlaylist(name)
			u.playlistName.SetText("")
		}
	}
	title := "Tus listas"
	if t, ok := u.byID[u.playlistPendingTrack]; ok {
		title = "Añadir: " + t.Title
	}
	u.cardTitle(g, x, y+51, w-110, 36, title)
	if u.playlistPendingTrack != "" && u.button(g, "canceladd", x+w-102, y+51, 102, 36, nil, "Cancelar", line) {
		u.playlistPendingTrack = ""
	}
	if len(u.library.Playlists) == 0 {
		u.emptyState(g, x, y+98, w, "Crea tu primera lista", "Organiza canciones por estado de ánimo, artista o cualquier idea.")
		return
	}
	cols, tw, rows := nativeCardGrid(max(1, w-16), len(u.library.Playlists), 210)
	area(g, x, y+94, w, h-94, func(g ctx) {
		material.List(u.th, &u.playlistList).Layout(g, rows, func(g ctx, row int) dim {
			for i := row * cols; i < min(len(u.library.Playlists), (row+1)*cols); i++ {
				pl := u.library.Playlists[i]
				xx := (i % cols) * (tw + spaceMD)
				card(g, xx, 2, tw, 132, radiusLG, surfaceRaised())
				box(g, xx+12, 14, 48, 48, radiusLG, blendTheme(panel, coral, 18))
				if len(pl.Covers) == 0 {
					icon(g, xx+24, 26, 24, icons.AVQueueMusic, coral)
				} else {
					for j, id := range pl.Covers[:min(4, len(pl.Covers))] {
						u.artRounded(g, xx+12+(j%2)*24, 14+(j/2)*24, 24, song{CoverID: id}, 96, 3)
					}
				}
				u.cardTitle(g, xx+69, 8, tw-80, 35, pl.Name)
				u.caption(g, xx+69, 43, tw-82, 24, fmt.Sprintf("%d canciones", pl.TrackCount), muted)
				action := "Abrir"
				if u.playlistPendingTrack != "" {
					action = "Añadir"
				}
				if u.button(g, "pl:"+pl.ID, xx+10, 85, tw-112, 36, icons.NavigationChevronRight, action, coral) {
					if u.playlistPendingTrack != "" {
						u.addNativePlaylistTrack(pl.ID, u.playlistPendingTrack)
						u.playlistPendingTrack = ""
						u.msg = "Pista añadida a " + pl.Name
					} else {
						u.openPlaylist(pl.ID)
					}
				}
				deleting := u.confirmPlaylistDelete && u.playlistID == pl.ID
				deleteLabel := "Eliminar"
				if deleting {
					deleteLabel = "Confirmar"
				}
				if u.button(g, "del:"+pl.ID, xx+tw-98, 85, 88, 36, nil, deleteLabel, line) {
					if deleting {
						id := pl.ID
						u.changeLibrary(func(s *LibraryService) error { return s.DeletePlaylist(id) })
						u.confirmPlaylistDelete = false
					} else {
						u.playlistID = pl.ID
						u.confirmPlaylistDelete = true
					}
				}
			}
			return dim{Size: imagePoint(px(g, w-14), px(g, 144))}
		})
	})
}
func imagePoint(x, y int) (p image.Point) { p.X = x; p.Y = y; return }

// Stable action identities matter: the update action appears only after
// checking, and must never inherit focus or a pending click from another row.
func (u *ui) settingsPanel(g ctx, x, y, w, h int, p PlaybackState) {
	type entry struct {
		id, label string
		action    func()
	}
	var rows []entry
	add := func(id, label string, action func()) { rows = append(rows, entry{id, label, action}) }
	add("heading-library", "Biblioteca", nil)
	add("library-folders", "Gestionar carpetas", func() { u.navigate("Carpetas") })
	add("library-refresh", "Actualizar biblioteca", func() { u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil }) })
	add("lyrics", "Letras: búsquedas y lotes", u.openNativeLyricSettings)
	add("heading-theme", "Apariencia", nil)
	add("theme-edit", "Personalizar temas e imágenes", func() { u.navigate("Temas") })

	for _, t := range u.library.Themes {
		label := "Tema: " + t.Name
		if t.ID == u.library.ActiveTheme {
			label += " (activo)"
		}
		id := t.ID
		add("theme:"+id, label, func() { u.changeLibrary(func(s *LibraryService) error { return s.ApplyTheme(id) }) })
	}
	add("heading-audio", "Audio", nil)
	add("eq", "Ecualizador y preajustes", func() { u.navigate("Ecualizador") })
	for _, m := range []string{"shared", "exclusive"} {
		label := "Salida: compartida"
		if m == "exclusive" {
			label = "Salida: exclusiva"
		}
		if p.OutputMode == m {
			label += " (activa)"
		}
		mode, dev := m, p.DeviceID
		add("mode:"+mode, label, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, dev); return nil }) })
	}
	add("default-output", "Dispositivo: predeterminado de Windows", func() {
		mode := p.OutputMode
		if mode == "" {
			mode = "shared"
		}
		u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, ""); return nil })
	})
	for _, d := range u.library.OutputDevices {
		label := "Dispositivo: " + d.Name
		if d.ID == p.DeviceID {
			label += " (activo)"
		}
		mode, id := p.OutputMode, d.ID
		add("device:"+id, label, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, id); return nil }) })
	}
	add("heading-system", "Sistema", nil)
	add("diagnostics", "Diagnóstico y escaneo", func() { u.navigate("Diagnóstico") })
	add("shortcuts", "Atajos de teclado", func() { u.navigate("Atajos") })
	add("native-update-check", nativeUpdateStatus(), u.checkNativeUpdates)
	if nativeUpdateAvailable() {
		add("native-update-apply", "Descargar, instalar y reiniciar Gio", u.applyNativeUpdate)
	}
	area(g, x, y, w, h, func(g ctx) {
		material.List(u.th, &u.settingsList).Layout(g, len(rows), func(g ctx, i int) dim {
			row := rows[i]
			if row.action == nil {
				u.sectionTitle(g, 0, 10, w-14, 35, row.label)
				return dim{Size: imagePoint(px(g, w-14), px(g, 49))}
			}
			if u.buttonLeading(g, "settings:"+row.id, 0, 2, w-15, 46, icons.NavigationChevronRight, row.label, line) {
				row.action()
			}
			return dim{Size: imagePoint(px(g, w-14), px(g, 52))}
		})
	})
}
func (u *ui) toggleNativeFavorite(id string) {
	if id != "" {
		u.changeLibrary(func(s *LibraryService) error { return s.ToggleFavorite(id) })
	}
}
func (u *ui) createNativePlaylist(name string) {
	name = strings.TrimSpace(name)
	if name != "" {
		u.changeLibrary(func(s *LibraryService) error { _, e := s.CreatePlaylist(name); return e })
	}
}
func (u *ui) addNativePlaylistTrack(id, track string) {
	if id != "" && track != "" {
		u.changeLibrary(func(s *LibraryService) error { return s.AddTrackToPlaylist(id, track) })
	}
}
func (u *ui) findNativePlaylist(name string) string {
	for _, p := range u.library.Playlists {
		if p.Name == name {
			return p.ID
		}
	}
	return ""
}
