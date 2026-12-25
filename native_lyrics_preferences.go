//go:build gio

package main

import (
	"fmt"
	"gioui.org/op"
	"time"
)

type nativeLyricTools struct {
	settings, loaded, online, busy, searching bool
	back                                      string
	results                                   chan nativeLyricToolResult
}
type nativeLyricToolResult struct {
	preferences bool
	online      bool
	message     string
	err         error
}

func (u *ui) publishNativeLyricTool(r nativeLyricToolResult) {
	select {
	case u.lyricTools.results <- r:
	case <-u.stop:
	}
}
func (u *ui) nativeLyricEnqueue(job command) bool {
	select {
	case u.jobs <- job:
		return true
	default:
		u.msg = "Espera un momento"
		return false
	}
}
func (u *ui) openNativeLyricSettings() {
	if !u.lyricTools.settings || u.page != "Letras" {
		u.lyricTools.back = u.page
		u.lyricTools.settings = true
		u.lyricTools.loaded = false
	}
	u.navigate("Letras")
	u.changeNativeLyricPrefs("read")
}
func (u *ui) changeNativeLyricPrefs(action string) {
	t := &u.lyricTools
	if t.busy {
		return
	}
	t.busy = u.nativeLyricEnqueue(func(s *LibraryService) error {
		r := nativeLyricToolResult{preferences: true}
		switch action {
		case "toggle":
			s.SetLyricsOnline(!s.LyricsOnline())
		case "start":
			_, r.err = s.StartLyricsBatch()
		case "cancel":
			s.CancelLyricsBatch()
		}
		r.online = s.LyricsOnline()
		u.publishNativeLyricTool(r)
		return nil
	})
}
func (u *ui) searchNativeLyrics() {
	if !u.lyricLoaded || u.lyricEditing || u.timing.open {
		return
	}
	id := u.lyricTrackID
	if id == "" {
		return
	}
	u.lyricGeneration++
	gen := u.lyricGeneration
	sent := u.nativeLyricEnqueue(func(s *LibraryService) error {
		var l Lyrics
		var e error
		if !s.LyricsOnline() {
			e = fmt.Errorf("Activa la búsqueda en Ajustes de letras")
		} else {
			l, e = s.SearchLyricsAgain(id)
		}
		select {
		case u.lyricResults <- nativeLyricResult{id, gen, l, e, false}:
		case <-u.stop:
		}
		return nil
	})
	if sent {
		u.lyricLoaded = false
		u.lyricTools.searching = true
		u.msg = "Buscando letra en línea…"
	}
}
func (u *ui) nativeLyricToolResult(r nativeLyricToolResult) {
	if r.preferences {
		u.lyricTools.loaded = true
		u.lyricTools.online = r.online
		u.lyricTools.busy = false
	}
	if r.err != nil {
		u.msg = r.err.Error()
	} else if r.message != "" {
		u.msg = r.message
	}
}
func (u *ui) nativeLyricSettingsPanel(g ctx, x, y, w, h int) {
	t := &u.lyricTools
	u.sectionTitle(g, x, y, w, 32, "Letras: búsquedas y lotes")
	if u.button(g, "lyrics_prefs_back", x, y+38, w/3, 36, nil, "Volver", line) {
		t.settings = false
		back := t.back
		if back == "" {
			back = "Ajustes"
		}
		u.navigate(back)
		return
	}
	if !t.loaded {
		u.text(g, x, y+84, w, 32, "Cargando preferencias…", nativeTextStyle{Size: typeBody, Color: muted})
		return
	}
	status := "Búsqueda en línea: desactivada"
	if t.online {
		status = "Búsqueda en línea: activada"
	}
	if u.buttonLeading(g, "lyrics_online_toggle", x, y+82, w-5, 37, nil, status, line) && !t.busy {
		u.changeNativeLyricPrefs("toggle")
	}
	u.text(g, x, y+122, w, 28, "Solo se consultan metadatos de pistas cuando solicitas una búsqueda.", nativeTextStyle{Size: typeCaption, Color: muted})
	progress := u.service.LyricsBatchStatus()
	phase := map[string]string{"idle": "Sin iniciar", "running": "Buscando", "cancelling": "Cancelando", "cancelled": "Cancelado", "complete": "Finalizado", "error": "Error"}[progress.Phase]
	u.text(g, x, y+158, w, 28, fmt.Sprintf("%s · %d/%d procesadas", phase, progress.Processed, progress.Total), nativeTextStyle{Size: typeUI, Color: fg, Bold: true})
	box(g, x, y+193, w-5, 8, 4, surfaceSunken())
	if progress.Total > 0 {
		box(g, x, y+193, (w-5)*progress.Processed/progress.Total, 8, 4, coral)
	}
	u.text(g, x, y+208, w, 28, fmt.Sprintf("Sincronizadas: %d · conservadas: %d · pendientes: %d · errores: %d", progress.Synced, progress.Kept, progress.Pending, progress.Errors), nativeTextStyle{Size: typeCaption, Color: muted})
	if progress.Phase == "running" || progress.Phase == "cancelling" {
		if u.button(g, "lyrics_batch_cancel", x, y+243, w-5, 36, nil, "Cancelar búsqueda por lotes", line) && !t.busy {
			u.changeNativeLyricPrefs("cancel")
		}
		g.Execute(op.InvalidateCmd{At: g.Now.Add(300 * time.Millisecond)})
	} else {
		fill := line
		if t.online {
			fill = coral
		}
		if u.button(g, "lyrics_batch_start", x, y+243, w-5, 36, nil, "Buscar letras en toda la biblioteca", fill) && !t.busy {
			u.changeNativeLyricPrefs("start")
		}
	}
	if progress.Message != "" {
		u.msg = progress.Message
	}
}
