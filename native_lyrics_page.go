//go:build gio

package main

import (
	"fmt"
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
	u.sectionTitle(g, x, y, w, 38, t.Title)
	if !u.lyricEditing {
		q := w / 4
		if u.lyricLoaded && u.button(g, "editlyrics", x, y+43, q-5, 37, nil, "Editar texto", line) {
			u.lyricEditing = true
		}
		if u.lyricLoaded && u.button(g, "timinglyrics", x+q, y+43, q-5, 37, nil, "Sincronizar", coral) {
			u.beginNativeTiming()
			return
		}
		if u.lyricLoaded && u.button(g, "searchlyrics", x+q*2, y+43, q-5, 37, nil, "Buscar en línea", line) {
			u.searchNativeLyrics()
		}
		if u.button(g, "toollyrics", x+q*3, y+43, w-q*3, 37, nil, "Ajustes letras", line) {
			u.openNativeLyricSettings()
			return
		}
	}
	if u.lyricEditing {
		if u.button(g, "savelyrics", x, y+43, 140, 37, icons.ContentSave, "Guardar", coral) {
			u.saveNativeLyrics()
		}
		if u.button(g, "cancellyrics", x+146, y+43, 120, 37, nil, "Cancelar", line) {
			u.lyricEditing = false
			u.lyricEditor.SetText(u.lyricData.Text)
		}
		u.text(g, x, y+86, w, 30, "Pega texto o LRC (por ejemplo [00:01.000] …)", nativeTextStyle{Size: typeCaption, Color: muted})
		u.inputField(g, x, y+121, w, h-121, 12, &u.lyricEditor, "Letra local", typeBody)
		return
	}
	if !u.lyricLoaded {
		u.text(g, x, y+92, w, 32, "Cargando letra local…", nativeTextStyle{Size: typeBody, Color: muted})
		return
	}
	l := u.lyricData
	if !l.Found {
		message := l.Message
		if message == "" {
			message = "Sin letra local. Puedes añadir texto o LRC."
		}
		u.text(g, x, y+92, w, 42, message, nativeTextStyle{Size: typeBody, Color: muted})
		return
	}
	if l.Instrumental {
		u.text(g, x, y+92, w, 42, "Pista instrumental", nativeTextStyle{Size: typeBody, Color: muted})
		return
	}
	mode := "Texto"
	if l.Synced {
		mode = "LRC sincronizado"
	}
	u.text(g, x, y+86, w, 30, mode+" · "+l.Source, nativeTextStyle{Size: typeUI, Color: muted})
	active := -1
	if l.Synced && p.Path == t.Path {
		active = lyricActiveLine(l.Lines, p.PositionMs)
	}
	if active != u.lyricActive {
		u.lyricActive = active
		if active >= 0 {
			u.lyricList.ScrollTo(active)
		}
	}
	area(g, x, y+120, w, h-120, func(g ctx) {
		material.List(u.th, &u.lyricList).Layout(g, len(l.Lines), func(g ctx, i int) dim {
			line := l.Lines[i]
			if i == active && len(line.Words) > 0 {
				u.nativeKaraokeLine(g, w, line, p.PositionMs)
				return dim{Size: image.Pt(px(g, w-14), px(g, 48))}
			}
			c := muted
			if i == active {
				c = onAccent(coral)
				box(g, 0, 2, w-14, 64, radiusMD, coral)
			}
			text := line.Text
			if l.Synced {
				text = fmt.Sprintf("%s    %s", clock(int(line.TimeMs/1000)), text)
			}
			u.text(g, 16, 0, w-46, 64, text, nativeTextStyle{Size: typeSubheading, Color: c, Bold: i == active, Lines: 2})
			return dim{Size: image.Pt(px(g, w-14), px(g, 72))}
		})
	})
}

// The enhanced LRC viewer colors completed words separately from pending
// words without changing the stored text or adding timing data.
func (u *ui) nativeKaraokeLine(g ctx, w int, l LyricLine, position int64) {
	box(g, 0, 2, w-14, 42, radiusMD, active)
	var sung, pending strings.Builder
	for _, word := range l.Words {
		if word.TimeMs <= position {
			sung.WriteString(word.Text)
		} else {
			pending.WriteString(word.Text)
		}
	}
	prefix := clock(int(l.TimeMs/1000)) + "    "
	area(g, 10, 0, w-34, 44, func(g ctx) {
		g.Constraints.Min = image.Point{}
		render := func(text string, c ink) layout.Widget {
			return func(g ctx) dim {
				label := material.Label(u.th, unit.Sp(typeTitle), text)
				label.Color = c
				label.MaxLines = 1
				return label.Layout(g)
			}
		}
		layout.W.Layout(g, func(g ctx) dim {
			return layout.Flex{Alignment: layout.Middle}.Layout(g,
				layout.Rigid(render(prefix, muted)),
				layout.Rigid(render(sung.String(), coral)),
				layout.Flexed(1, render(pending.String(), fg)),
			)
		})
	})
}
