//go:build gio

package main

import (
	"fmt"
	"gioui.org/layout"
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
	box(g, x, y, w-122, 40, 9, line)
	area(g, x+12, y, w-142, 40, func(g ctx) {
		ed := material.Editor(u.th, &u.playlistName, "Nombre de la lista")
		ed.Color = fg
		ed.HintColor = muted
		layout.W.Layout(g, func(g ctx) dim { g.Constraints.Min.Y = 0; return ed.Layout(g) })
	})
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
	u.label(g, x, y+51, w-110, 36, 16, title, fg, true)
	if u.playlistPendingTrack != "" && u.button(g, "canceladd", x+w-102, y+51, 102, 34, nil, "Cancelar", line) {
		u.playlistPendingTrack = ""
	}
	area(g, x, y+94, w, h-94, func(g ctx) {
		material.List(u.th, &u.playlistList).Layout(g, len(u.library.Playlists), func(g ctx, i int) dim {
			pl := u.library.Playlists[i]
			tail := 110
			label := pl.Name + " (" + fmt.Sprint(pl.TrackCount) + ")"
			if u.button(g, "pl:"+pl.ID, 0, 2, w-tail-16, 42, icons.AVQueueMusic, label, line) {
				if u.playlistPendingTrack != "" {
					id, track := pl.ID, u.playlistPendingTrack
					u.addNativePlaylistTrack(id, track)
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
			if u.button(g, "del:"+pl.ID, w-tail-10, 2, tail-8, 42, nil, deleteLabel, line) {
				if deleting {
					id := pl.ID
					u.changeLibrary(func(s *LibraryService) error { return s.DeletePlaylist(id) })
					u.confirmPlaylistDelete = false
				} else {
					u.playlistID = pl.ID
					u.confirmPlaylistDelete = true
				}
			}
			return dim{Size: imagePoint(px(g, w-14), px(g, 48))}
		})
	})
}
func imagePoint(x, y int) (p image.Point) { p.X = x; p.Y = y; return }
func (u *ui) settingsPanel(g ctx, x, y, w, h int, p PlaybackState) {
	type entry struct {
		label  string
		action func()
		eq     int
	}
	var rows []entry
	rows = append(rows, entry{"Actualizar biblioteca", func() { u.send(func(s *LibraryService) error { s.RefreshLibrary(); return nil }) }, -1})
	for _, t := range u.library.Themes {
		label := "Tema: " + t.Name
		if t.ID == u.library.ActiveTheme {
			label += " (activo)"
		}
		id := t.ID
		rows = append(rows, entry{label, func() { u.changeLibrary(func(s *LibraryService) error { return s.ApplyTheme(id) }) }, -1})
	}
	for _, mode := range []string{"shared", "exclusive"} {
		label := "Salida: compartida"
		if mode == "exclusive" {
			label = "Salida: exclusiva"
		}
		if p.OutputMode == mode {
			label += " (activa)"
		}
		m, dev := mode, p.DeviceID
		rows = append(rows, entry{label, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(m, dev); return nil }) }, -1})
	}
	for _, d := range u.library.OutputDevices {
		label := "Dispositivo: " + d.Name
		if d.ID == p.DeviceID {
			label += " (activo)"
		}
		mode, id := p.OutputMode, d.ID
		rows = append(rows, entry{label, func() { u.send(func(s *LibraryService) error { s.SetAudioOptions(mode, id); return nil }) }, -1})
	}
	eqLabel := "Activar ecualizador"
	if p.EqualizerOn {
		eqLabel = "Desactivar ecualizador"
	}
	rows = append(rows, entry{eqLabel, func() {
		on, bands := !p.EqualizerOn, append([]float64(nil), p.Equalizer...)
		u.send(func(s *LibraryService) error { s.SetEqualizer(on, bands); return nil })
	}, -1})
	if len(p.Equalizer) == 10 {
		for i, f := range []string{"31 Hz", "62 Hz", "125 Hz", "250 Hz", "500 Hz", "1 kHz", "2 kHz", "4 kHz", "8 kHz", "16 kHz"} {
			rows = append(rows, entry{f, nil, i})
		}
	}
	area(g, x, y, w, h, func(g ctx) {
		material.List(u.th, &u.settingsList).Layout(g, len(rows), func(g ctx, i int) dim {
			row := rows[i]
			if row.eq < 0 {
				if u.button(g, fmt.Sprint("setting", i), 0, 2, w-15, 42, nil, row.label, line) {
					row.action()
				}
			} else {
				b := row.eq
				u.label(g, 6, 0, 80, 42, 14, row.label, fg, true)
				v := &u.eqSliders[b]
				area(g, 94, 0, w-200, 42, func(g ctx) {
					if v.Update(g) {
						gain := float64(v.Value)*24 - 12
						u.send(func(s *LibraryService) error {
							state := s.player.State()
							if len(state.Equalizer) != 10 {
								return fmt.Errorf("ecualizador no disponible")
							}
							state.Equalizer[b] = gain
							s.SetEqualizer(state.EqualizerOn, state.Equalizer)
							return nil
						})
					} else if !v.Dragging() {
						v.Value = float32((p.Equalizer[b] + 12) / 24)
					}
					slider := material.Slider(u.th, v)
					slider.Color = coral
					slider.Layout(g)
				})
				u.label(g, w-95, 0, 78, 42, 14, fmt.Sprintf("%+.1f dB", p.Equalizer[b]), muted, false)
			}
			return dim{Size: imagePoint(px(g, w-14), px(g, 48))}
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
