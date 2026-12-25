//go:build gio

package main

import (
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
	"sort"
	"strings"
)

type nativeLyricResult struct {
	id         string
	generation uint64
	lyrics     Lyrics
	err        error
	saved      bool
}

func (u *ui) openLyrics(id string) {
	if u.lyricTrackID == id && u.page == "Letras" && !u.lyricTools.settings && (u.timing.open || u.lyricEditing) {
		return
	}
	u.lyricTools.settings = false
	u.lyricTools.searching = false
	if u.lyricTrackID != id {
		u.timing.open = false
		u.timing.saving = false
	}

	u.lyricTrackID = id
	u.lyricGeneration++
	generation := u.lyricGeneration
	u.lyricData = Lyrics{}
	u.lyricEditor.SetText("")
	u.lyricEditing = false
	u.lyricLoaded = false
	u.lyricActive = -1
	u.navigate("Letras")
	u.send(func(s *LibraryService) error {
		l, err := s.lyricsForTrack(id, false)
		select {
		case u.lyricResults <- nativeLyricResult{id, generation, l, err, false}:
		case <-u.stop:
		}
		return nil
	})
}
func (u *ui) saveNativeLyrics() {
	id, text := u.lyricTrackID, u.lyricEditor.Text()
	if id == "" || strings.TrimSpace(text) == "" {
		u.msg = "Escribe o pega una letra para guardar"
		return
	}
	u.lyricGeneration++
	generation := u.lyricGeneration
	sent := u.nativeLyricEnqueue(func(s *LibraryService) error {
		l, err := s.SaveLyrics(id, text)
		select {
		case u.lyricResults <- nativeLyricResult{id, generation, l, err, true}:
		case <-u.stop:
		}
		return nil
	})
	if !sent {
		u.timing.saving = false
	}
}
func lyricActiveLine(lines []LyricLine, ms int64) int {
	return sort.Search(len(lines), func(i int) bool { return lines[i].TimeMs > ms }) - 1
}
func (u *ui) lyricsPanel(g ctx, x, y, w, h int, p PlaybackState) {
	if u.lyricTools.settings {
		u.nativeLyricSettingsPanel(g, x, y, w, h)
		return
	}
	if u.timing.open {
		u.timingPanel(g, x, y, w, h, p)
		return
	}
	t := u.byID[u.lyricTrackID]
	if !u.lyricEditing && p.Path != "" && p.Path != t.Path {
		for _, track := range u.library.Tracks {
			if track.Path == p.Path {
				u.openLyrics(track.ID)
				return
			}
		}
	}
	if t.ID == "" {
		u.playbackEmpty(g, x, y, w, "Elige una canción", "Abre las letras desde una pista o comienza a reproducir música.", icons.AVLibraryMusic)
		if u.button(g, "toollyrics", x, y+162, min(180, w), 40, nil, "Ajustes de letras", line) {
			u.openNativeLyricSettings()
		}
		return
	}
	l := u.lyricData
	mode := "LETRA LOCAL"
	if l.Synced {
		mode = "LETRA SINCRONIZADA"
	}
	if u.lyricEditing {
		mode = "EDITOR DE TEXTO"
	}
	u.playbackTrackCard(g, x, y, w, 82, t, mode, "")
	if u.lyricEditing {
		u.nativeLyricTextEditor(g, x, y+94, w, h-94)
		return
	}
	y += 94
	h -= 94
	cells := nativeActionCells(image.Rect(x, y, x+w, y+38), 4, 8)
	if u.lyricLoaded && u.playbackAction(g, "editlyrics", cells[0], icons.EditorModeEdit, "Editar texto", surfaceRaised()) {
		u.lyricEditing = true
		return
	}
	if u.lyricLoaded && u.playbackAction(g, "timinglyrics", cells[1], icons.ActionSchedule, "Sincronizar", coral) {
		u.beginNativeTiming()
		return
	}
	if u.lyricLoaded && u.playbackAction(g, "searchlyrics", cells[2], icons.ActionSearch, "Buscar", surfaceRaised()) {
		u.searchNativeLyrics()
	}
	if u.playbackAction(g, "toollyrics", cells[3], icons.ActionSettings, "Ajustes", surfaceRaised()) {
		u.openNativeLyricSettings()
		return
	}
	if !u.lyricLoaded {
		title := "Cargando letra local"
		if u.lyricTools.searching {
			title = "Buscando en línea"
		}
		u.playbackEmpty(g, x, y+52, w, title, "Espera un momento.", icons.ActionHourglassEmpty)
		return
	}
	if !l.Found {
		message := l.Message
		if message == "" {
			message = "Puedes añadir texto o LRC, o buscar letras en línea."
		}
		u.playbackEmpty(g, x, y+52, w, "Sin letra disponible", message, icons.AVLibraryMusic)
		return
	}
	if l.Instrumental {
		u.playbackEmpty(g, x, y+52, w, "Pista instrumental", "No contiene letra para mostrar.", icons.AVLibraryMusic)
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
	u.caption(g, x, y+47, w, 27, status+" · "+source, muted)
	active := -1
	if l.Synced && p.Path == t.Path {
		active = lyricActiveLine(l.Lines, p.PositionMs)
	}
	if active != u.lyricActive {
		u.lyricActive = active
		if active >= 0 {
			u.lyricList.ScrollTo(max(0, active-1))
		}
	}
	area(g, x, y+77, w, h-77, func(g ctx) {
		material.List(u.th, &u.lyricList).Layout(g, len(l.Lines), func(g ctx, i int) dim {
			rowH := 72
			u.drawNativeLyricRow(g, w, rowH, l.Lines[i], l.Synced, i == active, p.PositionMs)
			return dim{Size: image.Pt(px(g, w-14), px(g, rowH))}
		})
	})
}

func (u *ui) nativeLyricTextEditor(g ctx, x, y, w, h int) {
	u.cardTitle(g, x, y, w-200, 30, "Editar letra")
	cells := nativeActionCells(image.Rect(x+w-226, y, x+w, y+36), 2, 8)
	if u.playbackAction(g, "cancellyrics", cells[0], nil, "Cancelar", surfaceRaised()) {
		u.lyricEditing = false
		u.lyricEditor.SetText(u.lyricData.Text)
		return
	}
	if u.playbackAction(g, "savelyrics", cells[1], icons.ContentSave, "Guardar", coral) {
		u.saveNativeLyrics()
	}
	u.caption(g, x, y+42, w, 28, "Texto normal o LRC · Ejemplo: [00:01.000] Texto de prueba", muted)
	u.inputField(g, x, y+78, w, max(1, h-78), spaceLG, &u.lyricEditor, "Escribe o pega la letra local", typeBody)
}

// The viewer and the floating panel share geometry and active state styling.
// Enhanced LRC still displays its stored words, never fabricates timing marks.
func (u *ui) drawNativeLyricRow(g ctx, w, h int, l LyricLine, synced, selected bool, position int64) {
	q := nativeLyricRowGeometry(w, h, synced)
	color := muted
	if selected {
		box(g, q.Card.Min.X, q.Card.Min.Y, q.Card.Dx(), q.Card.Dy(), radiusLG, blendTheme(panel, coral, 13))
		box(g, 3, 12, 3, h-24, radiusPill, coral)
		color = fg
	}
	if synced {
		c := muted
		if selected {
			c = coral
		}
		u.text(g, q.Time.Min.X, q.Time.Min.Y, q.Time.Dx(), q.Time.Dy(), clock(int(l.TimeMs/1000)), nativeTextStyle{Size: typeCaption, Color: c, Bold: selected})
	}
	copy := q.Copy
	size := typeSubheading
	if selected {
		size = typeSection
	}
	if w < 440 {
		size = typeBody
		if selected {
			size = typeTitle
		}
	}
	if selected && len(l.Words) > 0 {
		u.nativeKaraokeCopy(g, copy, l, position, size)
		return
	}
	u.text(g, copy.Min.X, copy.Min.Y, copy.Dx(), copy.Dy(), l.Text, nativeTextStyle{Size: size, Color: color, Bold: selected, Lines: 2})
}

func (u *ui) nativeKaraokeCopy(g ctx, r image.Rectangle, l LyricLine, position int64, size int) {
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
		u.text(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy()/2, sung.String(), nativeTextStyle{Size: size, Color: coral, Bold: true})
		u.text(g, r.Min.X, r.Min.Y+r.Dy()/2, r.Dx(), r.Dy()/2, pending.String(), nativeTextStyle{Size: size, Color: fg})
		return
	}
	area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ctx) {
		draw := func(s string, c ink) layout.Widget {
			return func(g ctx) dim {
				label := material.Label(u.th, unit.Sp(size), s)
				label.Color = c
				label.MaxLines = 1
				return label.Layout(g)
			}
		}
		layout.W.Layout(g, func(g ctx) dim {
			g.Constraints.Min = image.Point{}
			return layout.Flex{Alignment: layout.Middle}.Layout(g, layout.Rigid(draw(sung.String(), coral)), layout.Flexed(1, draw(pending.String(), fg)))
		})
	})
}
