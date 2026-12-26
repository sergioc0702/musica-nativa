//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/op"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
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
	u.cardTitle(g, x, y, w-114, 32, "Búsqueda de letras")
	if u.button(g, "lyrics_prefs_back", x+w-110, y, 110, 34, icons.ArrowLeft, "Volver", line) {
		t.settings = false
		back := t.back
		if back == "" {
			back = "Ajustes"
		}
		u.navigate(back)
		return
	}
	if !t.loaded {
		u.playbackEmpty(g, x, y+46, w, "Cargando preferencias", "Espera un momento.", icons.Settings)
		return
	}
	box(g, x, y+46, w, 78, radiusLG, panel)
	icon(g, x+12, y+68, 24, icons.Languages, coral)
	title := "Búsqueda en línea desactivada"
	label := "Activar"
	fill := line
	if t.online {
		title = "Búsqueda en línea activada"
		label = "Desactivar"
		fill = active
	}
	u.text(g, x+48, y+52, w-182, 29, title, nativeTextStyle{Size: typeTitle, Bold: true})
	u.text(g, x+48, y+81, w-182, 36, "Solo consulta metadatos al solicitar una búsqueda.", nativeTextStyle{Size: typeCaption, Color: muted, Lines: 2})
	if u.button(g, "lyrics_online_toggle", x+w-122, y+66, 110, 38, nil, label, fill) && !t.busy {
		u.changeNativeLyricPrefs("toggle")
	}
	progress := u.lyricsBatchStatus()
	phase := map[string]string{"idle": "Sin iniciar", "running": "Buscando", "cancelling": "Cancelando", "cancelled": "Cancelado", "complete": "Finalizado", "error": "Error"}[progress.Phase]
	if phase == "" {
		phase = progress.Phase
	}
	box(g, x, y+136, w, 168, radiusLG, panel)
	u.cardTitle(g, x+12, y+142, w-24, 28, "Biblioteca completa")
	u.caption(g, x+12, y+170, w-24, 22, fmt.Sprintf("%s · %d/%d procesadas", phase, progress.Processed, progress.Total), muted)
	barW := w - 24
	box(g, x+12, y+198, barW, 7, radiusPill, surfaceSunken())
	if progress.Total > 0 {
		box(g, x+12, y+198, barW*min(progress.Total, progress.Processed)/progress.Total, 7, radiusPill, coral)
	}
	cells := geom.ActionCells(image.Rect(x+12, y+215, x+w-12, y+258), 4, 6)
	values := []int{progress.Synced, progress.Kept, progress.Pending, progress.Errors}
	labels := []string{"Sincronizadas", "Conservadas", "Pendientes", "Errores"}
	for i, r := range cells {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusMD, surfaceRaised())
		u.text(g, r.Min.X+8, r.Min.Y+2, r.Dx()-16, 22, fmt.Sprint(values[i]), nativeTextStyle{Size: typeTitle, Bold: true, Color: fg})
		u.caption(g, r.Min.X+8, r.Min.Y+22, r.Dx()-16, 19, labels[i], muted)
	}
	if progress.Phase == "running" || progress.Phase == "cancelling" {
		if u.button(g, "lyrics_batch_cancel", x+12, y+265, w-24, 32, nil, "Cancelar búsqueda por lotes", line) && !t.busy {
			u.changeNativeLyricPrefs("cancel")
		}
		g.Execute(op.InvalidateCmd{At: g.Now.Add(300 * time.Millisecond)})
	} else {
		fill := line
		if t.online {
			fill = coral
		}
		if u.button(g, "lyrics_batch_start", x+12, y+265, w-24, 32, nil, "Buscar en toda la biblioteca", fill) && !t.busy {
			u.changeNativeLyricPrefs("start")
		}
	}
	if progress.Message != "" {
		u.msg = progress.Message
	}
}
