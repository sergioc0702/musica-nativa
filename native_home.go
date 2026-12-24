//go:build gio

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"sort"
	"time"
)

func nativeDailyMix(rows []song, day string) []song {
	type ranked struct {
		track song
		key   [32]byte
	}
	var items []ranked
	seen := map[string]bool{}
	for _, t := range rows {
		if t.Available && !seen[t.ID] && t.ID != "" {
			seen[t.ID] = true
			items = append(items, ranked{t, sha256.Sum256([]byte(day + "\x00" + t.ID))})
		}
	}
	sort.Slice(items, func(i, j int) bool { return bytes.Compare(items[i].key[:], items[j].key[:]) < 0 })
	list := make([]song, 0, min(20, len(items)))
	for _, v := range items[:min(20, len(items))] {
		list = append(list, v.track)
	}
	return list
}
func (u *ui) playNativeMix(tracks []song) {
	ids := make([]string, 0, len(tracks))
	for _, t := range tracks {
		if t.Available {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		u.msg = "No hay canciones disponibles"
		return
	}
	u.send(func(s *LibraryService) error { s.SetQueue(ids, 0); return s.PlayTrack(ids[0]) })
	u.queueDirty = true
}
func (u *ui) homeExtras(g ctx, x, y, w, h int) {
	if h < 48 {
		return
	}
	part := (w - 12) / 3
	if u.button(g, "resume", x, y, part, 40, icons.AVPlayArrow, "Continuar", line) {
		u.send(func(s *LibraryService) error { return s.ResumeListening() })
	}
	if u.button(g, "favmix", x+part+6, y, part, 40, icons.ActionFavorite, "Favoritas", line) {
		var fav []song
		for _, t := range u.library.Tracks {
			if t.Favorite {
				fav = append(fav, t)
			}
		}
		u.playNativeMix(fav)
	}
	if u.button(g, "dailymix", x+2*(part+6), y, part, 40, icons.AVShuffle, "Mezcla del día", line) {
		u.playNativeMix(nativeDailyMix(u.library.Tracks, time.Now().Format("2006-01-02")))
	}
	if h < 120 {
		return
	}
	y += 53
	h -= 53
	half := w/2 - 10
	u.label(g, x, y, half, 30, 18, "Escuchadas recientemente", fg, true)
	u.label(g, x+half+20, y, half, 30, 18, "Más escuchadas", fg, true)
	n := min(3, max(0, (h-30)/40))
	for i := 0; i < n; i++ {
		if i < len(u.history.Recent) {
			if t, ok := u.byID[u.history.Recent[i]]; ok {
				if u.button(g, fmt.Sprint("recent", i), x, y+32+i*40, half, 36, icons.AVPlayArrow, t.Title, line) {
					id := t.ID
					u.send(func(s *LibraryService) error { return s.PlayTrack(id) })
				}
			}
		}
		if i < len(u.history.Top) {
			p := u.history.Top[i]
			if t, ok := u.byID[p.TrackID]; ok {
				if u.button(g, fmt.Sprint("top", i), x+half+20, y+32+i*40, half, 36, icons.AVPlayArrow, t.Title, line) {
					id := t.ID
					u.send(func(s *LibraryService) error { return s.PlayTrack(id) })
				}
			}
		}
	}
}
