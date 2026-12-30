package lyrics

import (
	"fmt"
	"image"
	"time"

	"gioui.org/op"

	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func publishNativeLyricTool(u *ui.State, r ui.LyricToolResult) {
	select {
	case u.Lyrics.Tools.Results <- r:
	case <-u.Stop:
	}
}

func nativeLyricEnqueue(u *ui.State, job session.Command) bool {
	select {
	case u.Jobs <- job:
		return true
	default:
		u.Message = "Espera un momento"
		return false
	}
}

func OpenSettings(u *ui.State) {
	if !u.Lyrics.Tools.Settings || u.Page != "Letras" {
		u.Lyrics.Tools.Back = u.Page
		u.Lyrics.Tools.Settings = true
		u.Lyrics.Tools.Loaded = false
	}
	u.Navigate("Letras")
	ChangeLyricPreferences(u, "read")
}

func ChangeLyricPreferences(u *ui.State, action string) {
	t := &u.Lyrics.Tools
	if t.Busy {
		return
	}
	t.Busy = nativeLyricEnqueue(u, func(s ui.Service) error {
		r := ui.LyricToolResult{Preferences: true}
		switch action {
		case "toggle":
			s.SetLyricsOnline(!s.LyricsOnline())
		case "start":
			_, r.Err = s.StartLyricsBatch()
		case "cancel":
			s.CancelLyricsBatch()
		}
		r.Online = s.LyricsOnline()
		publishNativeLyricTool(u, r)
		return nil
	})
}

func SearchLyrics(u *ui.State) {
	if !u.Lyrics.Loaded || u.Lyrics.Editing || u.Lyrics.Timing.Open {
		return
	}
	id := u.Lyrics.TrackID
	if id == "" {
		return
	}
	u.Lyrics.Generation++
	gen := u.Lyrics.Generation
	sent := nativeLyricEnqueue(u, func(s ui.Service) error {
		var l ui.Lyrics
		var e error
		if !s.LyricsOnline() {
			e = fmt.Errorf("Activa la búsqueda en Ajustes de letras")
		} else {
			l, e = s.SearchLyricsAgain(id)
		}
		select {
		case u.Lyrics.Results <- ui.LyricResult{ID: id, Generation: gen, Lyrics: l, Err: e, Saved: false}:
		case <-u.Stop:
		}
		return nil
	})
	if sent {
		u.Lyrics.Loaded = false
		u.Lyrics.Tools.Searching = true
		u.Message = "Buscando letra en línea…"
	}
}

func nativeLyricSettingsPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	t := &u.Lyrics.Tools
	u.CardTitle(g, x, y, w-114, 32, "Búsqueda de letras")
	if u.Button(g, "lyrics_prefs_back", x+w-110, y, 110, 34, icons.ArrowLeft, "Volver", ui.Line) {
		t.Settings = false
		back := t.Back
		if back == "" {
			back = "Ajustes"
		}
		u.Navigate(back)
		return
	}
	if !t.Loaded {
		u.PlaybackEmpty(g, x, y+46, w, "Cargando preferencias", "Espera un momento.", icons.Settings)
		return
	}
	ui.Box(g, x, y+46, w, 78, ui.RadiusLG, ui.Panel)
	ui.Icon(g, x+12, y+68, 24, icons.Languages, ui.Coral)
	title := "Búsqueda en línea desactivada"
	label := "Activar"
	fill := ui.Line
	if t.Online {
		title = "Búsqueda en línea activada"
		label = "Desactivar"
		fill = ui.Active
	}
	u.Text(g, x+48, y+52, w-182, 29, title, ui.TextStyle{Size: ui.TypeTitle, Bold: true})
	u.Text(g, x+48, y+81, w-182, 36, "Solo consulta metadatos al solicitar una búsqueda.", ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Lines: 2})
	if u.Button(g, "lyrics_online_toggle", x+w-122, y+66, 110, 38, nil, label, fill) && !t.Busy {
		ChangeLyricPreferences(u, "toggle")
	}
	progress := u.LyricsBatchStatus()
	phase := map[string]string{"idle": "Sin iniciar", "running": "Buscando", "cancelling": "Cancelando", "cancelled": "Cancelado", "complete": "Finalizado", "error": "Error"}[progress.Phase]
	if phase == "" {
		phase = progress.Phase
	}
	ui.Box(g, x, y+136, w, 168, ui.RadiusLG, ui.Panel)
	u.CardTitle(g, x+12, y+142, w-24, 28, "Biblioteca completa")
	u.Caption(g, x+12, y+170, w-24, 22, fmt.Sprintf("%s · %d/%d procesadas", phase, progress.Processed, progress.Total), ui.Muted)
	barW := w - 24
	ui.Box(g, x+12, y+198, barW, 7, ui.RadiusPill, ui.SurfaceSunken())
	if progress.Total > 0 {
		ui.Box(g, x+12, y+198, barW*min(progress.Total, progress.Processed)/progress.Total, 7, ui.RadiusPill, ui.Coral)
	}
	cells := geom.ActionCells(image.Rect(x+12, y+215, x+w-12, y+258), 4, 6)
	values := []int{progress.Synced, progress.Kept, progress.Pending, progress.Errors}
	labels := []string{"Sincronizadas", "Conservadas", "Pendientes", "Errores"}
	for i, r := range cells {
		ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusMD, ui.SurfaceRaised())
		u.Text(g, r.Min.X+8, r.Min.Y+2, r.Dx()-16, 22, fmt.Sprint(values[i]), ui.TextStyle{Size: ui.TypeTitle, Bold: true, Color: ui.Foreground})
		u.Caption(g, r.Min.X+8, r.Min.Y+22, r.Dx()-16, 19, labels[i], ui.Muted)
	}
	if progress.Phase == "running" || progress.Phase == "cancelling" {
		if u.Button(g, "lyrics_batch_cancel", x+12, y+265, w-24, 32, nil, "Cancelar búsqueda por lotes", ui.Line) && !t.Busy {
			ChangeLyricPreferences(u, "cancel")
		}
		g.Execute(op.InvalidateCmd{At: g.Now.Add(300 * time.Millisecond)})
	} else {
		fill := ui.Line
		if t.Online {
			fill = ui.Coral
		}
		if u.Button(g, "lyrics_batch_start", x+12, y+265, w-24, 32, nil, "Buscar en toda la biblioteca", fill) && !t.Busy {
			ChangeLyricPreferences(u, "start")
		}
	}
	if progress.Message != "" {
		u.Message = progress.Message
	}
}
