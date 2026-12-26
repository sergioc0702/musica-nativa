//go:build !wails

package gioapp

import (
	"gioui.org/io/key"
	"strings"
)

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
	u.send(func(s *LibraryService) error { return s.NativeEditQueue(ids, row, action) })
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
	u.send(func(s *LibraryService) error { return s.NativePlayQueueSnapshot(expected, i, id) })
	u.queueDirty = true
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
	path := u.playbackState().Path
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
	p := u.playbackState()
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
