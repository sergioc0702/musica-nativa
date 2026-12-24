//go:build gio

package main

import (
	"fmt"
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
	u.send(func(s *LibraryService) error {
		l, err := s.SaveLyrics(id, text)
		select {
		case u.lyricResults <- nativeLyricResult{id, generation, l, err, true}:
		case <-u.stop:
		}
		return nil
	})
}
func lyricActiveLine(lines []LyricLine, ms int64) int {
	return sort.Search(len(lines), func(i int) bool { return lines[i].TimeMs > ms }) - 1
}
func (u *ui) lyricsPanel(g ctx, x, y, w, h int, p PlaybackState) {
	t := u.byID[u.lyricTrackID]
	if !u.lyricEditing && p.Path != "" && p.Path != t.Path {
		for _, track := range u.library.Tracks {
			if track.Path == p.Path {
				u.openLyrics(track.ID)
				return
			}
		}
	}
	u.label(g, x, y, w, 38, 20, t.Title, fg, true)
	if u.lyricLoaded && u.button(g, "editlyrics", x, y+43, 164, 37, icons.ContentCreate, "Editar texto", line) {
		u.lyricEditing = true
	}
	if u.lyricEditing {
		if u.button(g, "savelyrics", x+172, y+43, 116, 37, icons.ContentSave, "Guardar", coral) {
			u.saveNativeLyrics()
		}
		if u.button(g, "cancellyrics", x+296, y+43, 106, 37, nil, "Cancelar", line) {
			u.lyricEditing = false
			u.lyricEditor.SetText(u.lyricData.Text)
		}
		u.label(g, x, y+86, w, 30, 13, "Pega texto o LRC (por ejemplo [00:01.000] …)", muted, false)
		box(g, x, y+121, w, h-121, 9, panel)
		area(g, x+12, y+131, w-24, h-141, func(g ctx) {
			e := material.Editor(u.th, &u.lyricEditor, "Letra local")
			e.Color = fg
			e.HintColor = muted
			e.Layout(g)
		})
		return
	}
	if !u.lyricLoaded {
		u.label(g, x, y+92, w, 32, 15, "Cargando letra local…", muted, false)
		return
	}
	l := u.lyricData
	if !l.Found {
		message := l.Message
		if message == "" {
			message = "Sin letra local. Puedes añadir texto o LRC."
		}
		u.label(g, x, y+92, w, 42, 15, message, muted, false)
		return
	}
	if l.Instrumental {
		u.label(g, x, y+92, w, 42, 15, "Pista instrumental", muted, false)
		return
	}
	mode := "Texto"
	if l.Synced {
		mode = "LRC sincronizado"
	}
	u.label(g, x, y+86, w, 30, 14, mode+" · "+l.Source, muted, false)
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
			c := muted
			if i == active {
				c = fg
				box(g, 0, 2, w-14, 42, 7, coral)
			}
			text := line.Text
			if l.Synced {
				text = fmt.Sprintf("%s    %s", clock(int(line.TimeMs/1000)), text)
			}
			if i == active {
				c = bg
			}
			u.label(g, 10, 0, w-34, 44, 17, text, c, i == active)
			return dim{Size: image.Pt(px(g, w-14), px(g, 48))}
		})
	})
}
