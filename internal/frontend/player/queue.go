package player

import (
	"fmt"
	"image"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	libraryview "musica-nativa/internal/frontend/library"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/ui"
)

func nativeQueueHeaderTrack(rows []ui.Song, path string, at, total int) (ui.Song, int) {
	if path == "" {
		return ui.Song{}, -1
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
	return ui.Song{}, -1
}

func QueuePanel(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	if len(u.Queue) == 0 {
		u.PlaybackEmpty(g, x, y, w, "Tu cola está vacía", "Reproduce una canción o añade una lista para comenzar.", icons.ListStart)
		return
	}
	q := geom.QueueHeaderGeometry(w, h)
	shuffle, at, total := u.Service.QueueViewState()
	note := "Selecciona una pista para reproducirla o cambiar su posición."
	if u.Query != "" {
		note = "Borra la búsqueda para editar el orden."
	}
	if shuffle {
		note = "Desactiva aleatorio para reordenar la cola."
	}
	current, position := nativeQueueHeaderTrack(u.Queue, p.Path, at, total)
	if current.ID != "" {
		state := "AHORA EN TU COLA"
		if p.IsPlaying {
			state = "REPRODUCIENDO"
		}
		side := ""
		if position >= 0 {
			side = fmt.Sprintf("%d de %d pistas", position+1, total)
		}
		u.PlaybackTrackCard(g, x, y, w, q.Card.Dy(), current, state, side)
	} else {
		ui.Box(g, x, y, w, q.Card.Dy(), ui.RadiusLG, ui.Panel)
		ui.Icon(g, x+16, y+(q.Card.Dy()-30)/2, 30, icons.ListStart, ui.Coral)
		u.CardTitle(g, x+58, y+4, w-74, 28, "En espera")
		u.Caption(g, x+58, y+32, w-74, 24, fmt.Sprintf("%d canciones en el orden actual", len(u.Queue)), ui.Muted)
	}
	if !q.Title.Empty() {
		u.CardTitle(g, x, y+q.Title.Min.Y, w, q.Title.Dy(), "Orden de reproducción")
	}
	u.Caption(g, x, y+q.Note.Min.Y, w, q.Note.Dy(), note, ui.Muted)
	cells := geom.ActionCells(q.Actions.Add(image.Pt(x, y)), 4, 8)
	labels := []string{"Reproducir", "Subir", "Bajar", "Quitar"}
	ids := []string{"queue-play", "queue-up", "queue-down", "queue-remove"}
	actions := []string{"play", "up", "down", "remove"}
	glyphs := [][]byte{icons.PlayFilled, icons.ArrowUp, icons.ArrowDown, icons.Minus}
	for i, label := range labels {
		fill := ui.SurfaceRaised()
		if i == 0 {
			fill = ui.Coral
		}
		if u.PlaybackAction(g, ids[i], cells[i], glyphs[i], label, fill) {
			if i == 0 {
				commands.PlayQueueAt(u, u.Selected)
			} else {
				commands.QueueEdit(u, actions[i])
			}
		}
	}
	if len(u.Rows) > 0 {
		libraryview.Table(u, g, x, y+q.Table.Min.Y, w, q.Table.Dy(), p)
	} else {
		u.PlaybackEmpty(g, x, y+q.Table.Min.Y, w, "Sin coincidencias", "Prueba otro término de búsqueda.", icons.Search)
	}
}
