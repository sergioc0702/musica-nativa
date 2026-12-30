// Package lyrics displays lyrics and handles text and timing edits.
package lyrics

import (
	"image"
	"sort"
	"strings"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"

	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

// requestLyrics keeps the current result valid when the queue rejects a job.
// Only the UI thread advances the generation or changes the editor.
func requestLyrics(u *ui.State, id string, saved bool, request func(ui.Service) (ui.Lyrics, error)) bool {
	generation := u.Lyrics.Generation + 1
	results, stop := u.Lyrics.Results, u.Stop
	if !u.Send(func(s ui.Service) error {
		l, err := request(s)
		select {
		case results <- ui.LyricResult{ID: id, Generation: generation, Lyrics: l, Err: err, Saved: saved}:
		case <-stop:
		}
		return nil
	}) {
		return false
	}
	u.Lyrics.Generation = generation
	return true
}

func OpenLyrics(u *ui.State, id string) {
	if u.Lyrics.TrackID == id && u.Page == "Letras" && !u.Lyrics.Tools.Settings && (u.Lyrics.Timing.Open || u.Lyrics.Editing) {
		return
	}
	if !requestLyrics(u, id, false, func(s ui.Service) (ui.Lyrics, error) {
		return s.LocalLyrics(id)
	}) {
		return
	}
	u.Lyrics.Tools.Settings = false
	u.Lyrics.Tools.Searching = false
	if u.Lyrics.TrackID != id {
		u.Lyrics.Timing.Open = false
		u.Lyrics.Timing.Saving = false
	}
	u.Lyrics.TrackID = id
	u.Lyrics.Data = ui.Lyrics{}
	u.Lyrics.Editor.SetText("")
	u.Lyrics.Editing = false
	u.Lyrics.Loaded = false
	u.Lyrics.Active = -1
	u.Navigate("Letras")
}

func SaveLyrics(u *ui.State) {
	id, text := u.Lyrics.TrackID, u.Lyrics.Editor.Text()
	if id == "" || strings.TrimSpace(text) == "" {
		u.Message = "Escribe o pega una letra para guardar"
		u.Lyrics.Timing.Saving = false
		return
	}
	if !requestLyrics(u, id, true, func(s ui.Service) (ui.Lyrics, error) {
		return s.SaveLyrics(id, text)
	}) {
		u.Lyrics.Timing.Saving = false
	}
}

func LyricActiveLine(lines []ui.LyricLine, ms int64) int {
	return sort.Search(len(lines), func(i int) bool { return lines[i].TimeMs > ms }) - 1
}

func LyricsPanel(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	if u.Lyrics.Tools.Settings {
		nativeLyricSettingsPanel(u, g, x, y, w, h)
		return
	}
	if u.Lyrics.Timing.Open {
		TimingPanel(u, g, x, y, w, h, p)
		return
	}
	t := u.ByID[u.Lyrics.TrackID]
	if !u.Lyrics.Editing && p.Path != "" && p.Path != t.Path {
		for _, track := range u.Library.Tracks {
			if track.Path == p.Path {
				OpenLyrics(u, track.ID)
				if u.Lyrics.TrackID != track.ID {
					u.PlaybackEmpty(g, x, y, w, "Letras", u.Message, icons.Hourglass)
				}
				return
			}
		}
	}
	if t.ID == "" {
		u.PlaybackEmpty(g, x, y, w, "Elige una canción", "Abre las letras desde una pista o comienza a reproducir música.", icons.Library)
		if u.Button(g, "toollyrics", x, y+162, min(180, w), 40, nil, "Ajustes de letras", ui.Line) {
			OpenSettings(u)
		}
		return
	}
	l := u.Lyrics.Data
	mode := "LETRA LOCAL"
	if l.Synced {
		mode = "LETRA SINCRONIZADA"
	}
	if u.Lyrics.Editing {
		mode = "EDITOR DE TEXTO"
	}
	u.PlaybackTrackCard(g, x, y, w, 82, t, mode, "")
	if u.Lyrics.Editing {
		nativeLyricTextEditor(u, g, x, y+94, w, h-94)
		return
	}
	y += 94
	h -= 94
	cells := geom.ActionCells(image.Rect(x, y, x+w, y+38), 4, 8)
	if u.Lyrics.Loaded && u.PlaybackAction(g, "editlyrics", cells[0], icons.Pencil, "Editar texto", ui.SurfaceRaised()) {
		u.Lyrics.Editing = true
		return
	}
	if u.Lyrics.Loaded && u.PlaybackAction(g, "timinglyrics", cells[1], icons.Clock3, "Sincronizar", ui.Coral) {
		BeginTiming(u)
		return
	}
	if u.Lyrics.Loaded && u.PlaybackAction(g, "searchlyrics", cells[2], icons.Search, "Buscar", ui.SurfaceRaised()) {
		SearchLyrics(u)
	}
	if u.PlaybackAction(g, "toollyrics", cells[3], icons.Settings, "Ajustes", ui.SurfaceRaised()) {
		OpenSettings(u)
		return
	}
	if !u.Lyrics.Loaded {
		title := "Cargando letra local"
		if u.Lyrics.Tools.Searching {
			title = "Buscando en línea"
		}
		u.PlaybackEmpty(g, x, y+52, w, title, "Espera un momento.", icons.Hourglass)
		return
	}
	if !l.Found {
		message := l.Message
		if message == "" {
			message = "Puedes añadir texto o LRC, o buscar letras en línea."
		}
		u.PlaybackEmpty(g, x, y+52, w, "Sin letra disponible", message, icons.Library)
		return
	}
	if l.Instrumental {
		u.PlaybackEmpty(g, x, y+52, w, "Pista instrumental", "No contiene letra para mostrar.", icons.Library)
		return
	}
	source := map[string]string{"manual": "Edición local", "lrc": "Archivo LRC", "tags": "Metadatos", "lrclib": "LRCLIB"}[l.Source]
	if source == "" {
		source = l.Source
	}
	status := "Texto sin sincronizar"
	if l.Synced {
		status = "Sigue la reproducción"
	}
	u.Caption(g, x, y+47, w, 27, status+" · "+source, ui.Muted)
	active := -1
	if l.Synced && p.Path == t.Path {
		active = LyricActiveLine(l.Lines, p.PositionMs)
	}
	if active != u.Lyrics.Active {
		u.Lyrics.Active = active
		if active >= 0 {
			u.Lyrics.List.ScrollTo(max(0, active-1))
		}
	}
	ui.Area(g, x, y+77, w, h-77, func(g ui.Context) {
		material.List(u.Material, &u.Lyrics.List).Layout(g, len(l.Lines), func(g ui.Context, i int) ui.Dimensions {
			rowH := 72
			DrawLyricRow(u, g, w, rowH, l.Lines[i], l.Synced, i == active, p.PositionMs)
			return ui.Dimensions{Size: image.Pt(ui.Px(g, w-14), ui.Px(g, rowH))}
		})
	})
}

func nativeLyricTextEditor(u *ui.State, g ui.Context, x, y, w, h int) {
	u.CardTitle(g, x, y, w-200, 30, "Editar letra")
	cells := geom.ActionCells(image.Rect(x+w-226, y, x+w, y+36), 2, 8)
	if u.PlaybackAction(g, "cancellyrics", cells[0], nil, "Cancelar", ui.SurfaceRaised()) {
		u.Lyrics.Editing = false
		u.Lyrics.Editor.SetText(u.Lyrics.Data.Text)
		return
	}
	if u.PlaybackAction(g, "savelyrics", cells[1], icons.Save, "Guardar", ui.Coral) {
		SaveLyrics(u)
	}
	u.Caption(g, x, y+42, w, 28, "Texto normal o LRC · Ejemplo: [00:01.000] Texto de prueba", ui.Muted)
	u.InputField(g, x, y+78, w, max(1, h-78), ui.SpaceLG, &u.Lyrics.Editor, "Escribe o pega la letra local", ui.TypeBody)
}

// The viewer and the floating panel share geometry and active state styling.
// Enhanced LRC still displays its stored words, never fabricates timing marks.
func DrawLyricRow(u *ui.State, g ui.Context, w, h int, l ui.LyricLine, synced, selected bool, position int64) {
	q := geom.LyricRowGeometry(w, h, synced)
	color := ui.Muted
	if selected {
		ui.Box(g, q.Card.Min.X, q.Card.Min.Y, q.Card.Dx(), q.Card.Dy(), ui.RadiusLG, palette.BlendTheme(ui.Panel, ui.Coral, 13))
		ui.Box(g, 3, 12, 3, h-24, ui.RadiusPill, ui.Coral)
		color = ui.Foreground
	}
	if synced {
		c := ui.Muted
		if selected {
			c = ui.Coral
		}
		u.Text(g, q.Time.Min.X, q.Time.Min.Y, q.Time.Dx(), q.Time.Dy(), ui.Clock(int(l.TimeMs/1000)), ui.TextStyle{Size: ui.TypeCaption, Color: c, Bold: selected})
	}
	copy := q.Copy
	size := ui.TypeSubheading
	if selected {
		size = ui.TypeSection
	}
	if w < 440 {
		size = ui.TypeBody
		if selected {
			size = ui.TypeTitle
		}
	}
	if selected && len(l.Words) > 0 {
		nativeKaraokeCopy(u, g, copy, l, position, size)
		return
	}
	u.Text(g, copy.Min.X, copy.Min.Y, copy.Dx(), copy.Dy(), l.Text, ui.TextStyle{Size: size, Color: color, Bold: selected, Lines: 2})
}

func nativeKaraokeCopy(u *ui.State, g ui.Context, r image.Rectangle, l ui.LyricLine, position int64, size int) {
	var sung, pending strings.Builder
	for _, word := range l.Words {
		if word.TimeMs <= position {
			sung.WriteString(word.Text)
		} else {
			pending.WriteString(word.Text)
		}
	}
	// Flex keeps the two colored text runs inside the row. Long lines use the
	// separate text rows when the complete line needs more room.
	if len([]rune(l.Text))*size/2 > r.Dx() {
		u.Text(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy()/2, sung.String(), ui.TextStyle{Size: size, Color: ui.Coral, Bold: true})
		u.Text(g, r.Min.X, r.Min.Y+r.Dy()/2, r.Dx(), r.Dy()/2, pending.String(), ui.TextStyle{Size: size, Color: ui.Foreground})
		return
	}
	ui.Area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ui.Context) {
		draw := func(s string, c ui.Ink) layout.Widget {
			return func(g ui.Context) ui.Dimensions {
				label := material.Label(u.Material, unit.Sp(size), s)
				label.Color = c
				label.MaxLines = 1
				return label.Layout(g)
			}
		}
		layout.W.Layout(g, func(g ui.Context) ui.Dimensions {
			g.Constraints.Min = image.Point{}
			return layout.Flex{Alignment: layout.Middle}.Layout(g, layout.Rigid(draw(sung.String(), ui.Coral)), layout.Flexed(1, draw(pending.String(), ui.Foreground)))
		})
	})
}
