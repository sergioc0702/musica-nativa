package commands

import (
	"strings"

	"musica-nativa/internal/frontend/ui"
)

func TrackIDs(rows []ui.Song) []string {
	out := make([]string, 0, len(rows))
	for _, t := range rows {
		out = append(out, t.ID)
	}
	return out
}

func QueueEdit(u *ui.State, action string) {
	if u.Page != "Cola" || u.Query != "" || u.Selected < 0 || u.Selected >= len(u.Rows) {
		u.Message = "Selecciona una pista sin filtro antes de editar la cola."
		return
	}
	ids, row := TrackIDs(u.Rows), u.Selected
	u.Send(func(s ui.Service) error { return s.EditQueue(ids, row, action) })
	u.QueueDirty = true
	if action == "up" && row > 0 {
		u.Selected = row - 1
	}
	if action == "down" && row < len(ids)-1 {
		u.Selected = row + 1
	}
}

func PlayQueueAt(u *ui.State, i int) {
	if i < 0 || i >= len(u.Rows) {
		return
	}
	id := u.Rows[i].ID
	if u.Query != "" {
		u.Send(func(s ui.Service) error { return s.PlayTrack(id) })
		return
	}
	PlayQueueSnapshot(u, u.Rows, i)
}

func PlayQueueSnapshot(u *ui.State, rows []ui.Song, i int) {
	if i < 0 || i >= len(rows) {
		return
	}
	id := rows[i].ID
	expected := TrackIDs(rows)
	u.Send(func(s ui.Service) error { return s.PlayQueueSnapshot(expected, i, id) })
	u.QueueDirty = true
}

func clearFilterForQueue(u *ui.State) {
	if strings.TrimSpace(u.Search.Text()) != "" {
		u.Search.SetText("")
		u.Filter()
	}
}
