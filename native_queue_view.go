//go:build gio

package main

import (
	"fmt"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

func (s *LibraryService) nativeQueueViewState() (shuffle bool, at, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.mode.Shuffle, s.queue.at, len(s.queue.ids)
}

func nativeQueueHeaderTrack(rows []song, path string, at, total int) (song, int) {
	if path == "" {
		return song{}, -1
	}
	if len(rows) == total && at >= 0 && at < len(rows) && rows[at].Path == path {
		return rows[at], at
	}
	// A stale UI snapshot can still identify the song, but should not display
	// a guessed ordinal (particularly for duplicate occurrences).
	for _, t := range rows {
		if t.Path == path {
			return t, -1
		}
	}
	return song{}, -1
}

func (u *ui) queuePanel(g ctx, x, y, w, h int, p PlaybackState) {
	if len(u.queue) == 0 {
		u.playbackEmpty(g, x, y, w, "Tu cola está vacía", "Reproduce una canción o añade una lista para comenzar.", icons.AVPlaylistPlay)
		return
	}
	q := nativeQueueHeaderGeometry(w, h)
	shuffle, at, total := u.service.nativeQueueViewState()
	note := "Selecciona una pista para reproducirla o cambiar su posición."
	if u.query != "" {
		note = "Borra la búsqueda para editar el orden."
	}
	if shuffle {
		note = "Desactiva aleatorio para reordenar la cola."
	}
	current, position := nativeQueueHeaderTrack(u.queue, p.Path, at, total)
	if current.ID != "" {
		state := "AHORA EN TU COLA"
		if p.IsPlaying {
			state = "REPRODUCIENDO"
		}
		side := ""
		if position >= 0 {
			side = fmt.Sprintf("%d de %d pistas", position+1, total)
		}
		u.playbackTrackCard(g, x, y, w, q.Card.Dy(), current, state, side)
	} else {
		box(g, x, y, w, q.Card.Dy(), radiusLG, panel)
		icon(g, x+16, y+(q.Card.Dy()-30)/2, 30, icons.AVPlaylistPlay, coral)
		u.cardTitle(g, x+58, y+4, w-74, 28, "En espera")
		u.caption(g, x+58, y+32, w-74, 24, fmt.Sprintf("%d canciones en el orden actual", len(u.queue)), muted)
	}
	if !q.Title.Empty() {
		u.cardTitle(g, x, y+q.Title.Min.Y, w, q.Title.Dy(), "Orden de reproducción")
	}
	u.caption(g, x, y+q.Note.Min.Y, w, q.Note.Dy(), note, muted)
	cells := nativeActionCells(q.Actions.Add(imagePoint(x, y)), 4, 8)
	labels := []string{"Reproducir", "Subir", "Bajar", "Quitar"}
	ids := []string{"queue-play", "queue-up", "queue-down", "queue-remove"}
	actions := []string{"play", "up", "down", "remove"}
	glyphs := [][]byte{icons.AVPlayArrow, icons.NavigationArrowUpward, icons.NavigationArrowDownward, icons.ContentRemove}
	for i, label := range labels {
		fill := surfaceRaised()
		if i == 0 {
			fill = coral
		}
		if u.playbackAction(g, ids[i], cells[i], glyphs[i], label, fill) {
			if i == 0 {
				u.playNativeQueueAt(u.selected)
			} else {
				u.queueEdit(actions[i])
			}
		}
	}
	if len(u.rows) > 0 {
		u.table(g, x, y+q.Table.Min.Y, w, q.Table.Dy(), p)
	} else {
		u.playbackEmpty(g, x, y+q.Table.Min.Y, w, "Sin coincidencias", "Prueba otro término de búsqueda.", icons.ActionSearch)
	}
}
