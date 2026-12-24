//go:build gio

package main

import (
	"fmt"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

func (u *ui) draw(g ctx) PlaybackState {
	w, h := g.Metric.PxToDp(g.Constraints.Max.X), g.Metric.PxToDp(g.Constraints.Max.Y)
	W, H := int(w), int(h)
	left, right := min(230, W/6), min(365, W/4)
	bottom := H - 86
	if W < 1130 {
		left = 62
	}
	x := left + 22
	cw := W - right - x - 22
	rx := W - right + 18
	rw := right - 36
	paint.Fill(g.Ops, bg)
	u.drawNativeThemeBackground(g, left, 0, W-left-right, H)
	box(g, 0, 0, left, H, 0, panel)
	box(g, W-right, 0, right, H, 0, panel)
	if !u.libraryLoaded {
		u.label(g, x, 40, cw, 50, 22, "Abriendo biblioteca…", fg, true)
		return PlaybackState{}
	}
	p := u.service.player.State()
	if u.queueDirty || u.lastPath != p.Path || u.changed.Swap(false) {
		ids, _ := u.service.queueSnapshot()
		old := u.queue
		u.queue = nil
		for _, id := range ids {
			if t, ok := u.byID[id]; ok {
				u.queue = append(u.queue, t)
			}
		}
		u.lastPath = p.Path
		u.queueDirty = false
		if u.page == "Cola" && !sameOrder(old, u.queue) {
			selected := u.selected
			u.all = u.queue
			u.filter()
			u.selectRow(selected)
		}
	}
	var cur song
	at := -1
	for i, t := range u.queue {
		if t.Path == p.Path {
			cur = t
			at = i
			break
		}
	}
	if cur.ID == "" && p.Path != "" {
		for _, t := range u.library.Tracks {
			if t.Path == p.Path {
				cur = t
				break
			}
		}
	}
	if cur.ID == "" && u.page == "Letras" {
		cur = u.byID[u.lyricTrackID]
	}
	if cur.ID == "" && len(u.rows) > 0 {
		cur = u.rows[min(u.selected, len(u.rows)-1)]
	}
	box(g, 13, 23, 36, 36, 10, coral)
	icon(g, 18, 28, 26, icons.AVEqualizer, bg)
	u.label(g, 56, 18, left-63, 46, 19, "música", fg, true)
	u.label(g, 119, 18, left-119, 46, 19, "nativa", coral, true)
	for i, name := range []string{"Inicio", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Ajustes"} {
		ic := [][]byte{icons.ActionHome, icons.AVMusicVideo, icons.AVAlbum, icons.AVMic, icons.ActionFavoriteBorder, icons.AVQueueMusic, icons.ActionSettings}[i]
		title := name
		if left < 100 {
			title = ""
		}
		y := 87 + 46*i
		if i == 6 {
			y = bottom - 56
		}
		fill := ink{}
		if name == u.page {
			fill = active
		}
		if u.button(g, name, 9, y, left-18, 40, ic, title, fill) {
			u.navigate(name)
		}
	}
	box(g, x, 15, cw-166, 40, 9, line)
	icon(g, x+10, 25, 20, icons.ActionSearch, muted)
	if g.Focused(&u.search) {
		box(g, x+8, 53, cw-182, 2, 0, coral)
	}
	area(g, x+38, 15, cw-215, 40, func(g ctx) {
		ed := material.Editor(u.th, &u.search, "Busca canciones, artistas, álbumes…")
		ed.Color = fg
		ed.HintColor = muted
		layout.W.Layout(g, func(g ctx) dim { g.Constraints.Min.Y = 0; return ed.Layout(g) })
	})
	if u.search.Text() != u.query {
		if u.page == "Inicio" {
			u.page = "Canciones"
		}
		u.filter()
	}
	if u.button(g, "add", x+cw-154, 15, 154, 40, icons.ContentAdd, "Añadir música", coral) {
		u.chooseFolder()
	}
	heading := u.page
	if u.page == "Grupo" {
		heading = u.groupName
	}
	if u.page == "Lista" {
		for _, pl := range u.library.Playlists {
			if pl.ID == u.playlistID {
				heading = pl.Name
				break
			}
		}
	}
	u.label(g, x, 67, cw, 43, 31, heading, fg, true)
	info := fmt.Sprintf("%d canciones", len(u.rows))
	if u.page == "Álbumes" || u.page == "Artistas" {
		info = fmt.Sprintf("%d %s", len(u.groups), u.page)
	}
	if u.page == "Ajustes" {
		info = "Biblioteca, audio y apariencia"
	}
	if u.scanProgress.Phase != "" && u.scanProgress.Phase != "done" && u.msg == "" {
		info = fmt.Sprintf("Escaneando: %d pistas", u.scanProgress.Discovered)
	}
	if u.msg != "" {
		info = u.msg
	}
	u.label(g, x, 108, cw, 24, 14, info, muted, false)
	if len(u.rows) > 0 && u.page != "Cola" {
		if u.button(g, "playall", x, 143, 180, 38, icons.AVPlayArrow, "Reproducir todo", coral) {
			u.play(0)
		}
		mix := line
		if u.service.PlayMode().Shuffle {
			mix = active
		}
		if u.button(g, "mix", x+190, 143, 131, 38, icons.AVShuffle, "Aleatorio", mix) {
			u.control("shuffle", 0)
		}
		if u.button(g, "order", x+cw-141, 143, 141, 38, icons.ContentSort, []string{"Título", "Artista", "Álbum", "Duración"}[u.col], line) {
			u.col = (u.col + 1) % 4
			u.filter()
		}
	}
	if u.page == "Álbumes" || u.page == "Artistas" {
		u.groupPanel(g, x, 143, cw, bottom-143)
	} else if u.page == "Grupo" {
		if u.button(g, "backgroup", x, 190, 155, 32, icons.NavigationArrowBack, "Volver", line) {
			if u.groupAlbum {
				u.navigate("Álbumes")
			} else {
				u.navigate("Artistas")
			}
		}
		if len(u.rows) > 0 {
			u.table(g, x, 228, cw, bottom-228, p)
		}
	} else if u.page == "Playlists" {
		u.playlistsPanel(g, x, 143, cw, bottom-143)
	} else if u.page == "Letras" {
		u.lyricsPanel(g, x, 143, cw, bottom-143, p)
	} else if u.page == "Carpetas" {
		u.folderPanel(g, x, 143, cw, bottom-143)
	} else if u.page == "Ecualizador" {
		u.equalizerPanel(g, x, 143, cw, bottom-143, p)
	} else if u.page == "Diagnóstico" {
		u.diagnosticPanel(g, x, 143, cw, bottom-143, p)
	} else if u.page == "Atajos" {
		u.shortcutsPanel(g, x, 143, cw, bottom-143)
	} else if u.page == "Cola" {
		u.queuePanel(g, x, 143, cw, bottom-143, p)
	} else if u.page == "Temas" {
		u.themeListPanel(g, x, 143, cw, bottom-143)
	} else if u.page == "Editar tema" {
		u.themeEditorPanel(g, x, 143, cw, bottom-143)
	} else if u.page == "Ajustes" {
		u.settingsPanel(g, x, 143, cw, bottom-143, p)
	} else if u.page == "Lista" {
		if u.button(g, "backlists", x, 190, 155, 32, icons.NavigationArrowBack, "Listas", line) {
			u.navigate("Playlists")
		}
		if len(u.rows) > 0 && u.button(g, "removefromlist", x+160, 190, 178, 32, icons.ContentRemove, "Quitar selección", line) {
			u.removeSelectedFromPlaylist()
		}
		if len(u.rows) > 0 {
			u.table(g, x, 228, cw, bottom-228, p)
		}
	} else if u.page == "Inicio" && len(u.rows) > 0 {
		u.label(g, x, 200, cw, 35, 20, "En tu biblioteca", fg, true)
		n := min(16, max(3, cw/155))
		size := min((cw-14*(n-1))/n, bottom-297)
		seen := map[string]bool{}
		i := 0
		for j, t := range u.rows {
			if seen[t.Album] {
				continue
			}
			seen[t.Album] = true
			xx := x + i*(size+14)
			u.artSize(g, xx, 248, size, t, 256)
			u.label(g, xx, 250+size, size, 29, 14, t.Album, fg, true)
			if u.button(g, fmt.Sprint("album", i), xx, 248, size, size, nil, "", ink{}, t.Album) {
				u.play(j)
			}
			i++
			if i == n {
				break
			}
		}
		u.homeExtras(g, x, 250+size+38, cw, bottom-(250+size+38))
	} else if len(u.rows) > 0 {
		u.table(g, x, 195, cw, bottom-195, p)
	} else if (u.page == "Inicio" || u.page == "Canciones") && len(u.library.Tracks) == 0 {
		u.label(g, x, 195, cw, 42, 22, "Tu biblioteca está vacía", fg, true)
		u.label(g, x, 242, cw, 32, 15, "Añade una carpeta local para comenzar.", muted, false)
		if u.button(g, "empty-add", x, 286, min(cw, 210), 40, icons.ContentAdd, "Añadir música", coral) {
			u.chooseFolder()
		}
	}
	u.label(g, rx, 13, rw, 40, 21, "Reproduciendo", fg, true)
	size := min(rw-20, max(105, bottom-340))
	u.artSize(g, rx+(rw-size)/2, 61, size, cur, 640)
	yy := size + 72
	u.label(g, rx, yy, rw, 30, 18, cur.Title, fg, true)
	u.label(g, rx, yy+30, rw, 23, 14, cur.Artist, muted, false)
	if cur.ID != "" {
		u.trackActions(g, rx, yy+57, rw, cur)
	}
	box(g, rx, yy+101, rw, 1, 0, line)
	u.label(g, rx, yy+105, rw, 30, 16, "A continuación", fg, true)
	for i := 0; i < 3 && at+1+i < len(u.queue); i++ {
		t := u.queue[at+1+i]
		y := yy + 141 + i*50
		if y+43 > bottom-52 {
			break
		}
		u.art(g, rx, y, 39, t)
		u.label(g, rx+48, y, rw-49, 21, 14, t.Title, fg, true)
		u.label(g, rx+48, y+21, rw-49, 18, 12, t.Artist, muted, false)
	}
	if cur.ID != "" && u.button(g, "lyrics", rx, bottom-48, rw/2-4, 36, icons.AVSubtitles, "Letras", line) {
		u.openLyrics(cur.ID)
	}
	if u.button(g, "queue", rx+rw/2+4, bottom-48, rw/2-4, 36, icons.AVQueueMusic, "Cola", line) {
		u.navigate("Cola")
	}
	box(g, 0, bottom, W, 86, 0, panel)
	box(g, 0, bottom, W, 1, 0, line)
	u.art(g, 16, bottom+12, 62, cur)
	u.label(g, 92, bottom+16, W/4-92, 29, 15, cur.Title, fg, true)
	u.label(g, 92, bottom+45, W/4-92, 22, 13, cur.Artist, muted, false)
	play := icons.AVPlayArrow
	if p.IsPlaying {
		play = icons.AVPause
	}
	for i, id := range []string{"prev", "toggle", "next"} {
		fill := ink{}
		if i == 1 {
			fill = coral
		}
		if u.button(g, id, W/4+48*i, bottom+22, 42, 42, [][]byte{icons.AVSkipPrevious, play, icons.AVSkipNext}[i], "", fill) {
			u.control(id, 0)
		}
	}
	a := W/4 + 158
	u.label(g, a, bottom+24, 50, 36, 13, clock(int(p.PositionMs/1000)), muted, false)
	u.slider(g, a+44, bottom+24, W-a-280, &u.seek, "seek", int(p.PositionMs), int(p.DurationMs))
	u.label(g, W-225, bottom+24, 50, 36, 13, clock(int(p.DurationMs/1000)), muted, false)
	icon(g, W-164, bottom+32, 22, icons.AVVolumeUp, fg)
	u.slider(g, W-135, bottom+24, 117, &u.volume, "volume", p.Volume, 100)
	return p
}
func (u *ui) table(g ctx, x, y, w, h int, p PlaybackState) {
	offsets := []int{79, w * 39 / 100, w * 62 / 100, w - 114, w - 14}
	if w < 620 {
		offsets[1] = w * 47 / 100
		offsets[2] = offsets[3]
	}
	u.label(g, x+8, y, 28, 33, 13, "#", muted, false)
	for i, s := range []string{"Título", "Artista", "Álbum", "Tiempo"} {
		if offsets[i+1] <= offsets[i] {
			continue
		}
		if u.col == i {
			if u.desc {
				s += " ↓"
			} else {
				s += " ↑"
			}
		}
		if u.button(g, s, x+offsets[i]-12, y, offsets[i+1]-offsets[i], 33, nil, s, ink{}) {
			u.desc = u.col == i && !u.desc
			u.col = i
			u.filter()
		}
	}
	area(g, x, y+36, w, h-36, func(g ctx) {
		material.List(u.th, &u.list).Layout(g, len(u.rows), func(g ctx, i int) dim {
			t := u.rows[i]
			fill := ink{}
			if t.Path == p.Path {
				fill = active
			} else if i == u.selected {
				fill = line
			}
			if u.button(g, fmt.Sprintf("row:%d:%s", i, t.ID), 0, 1, w-14, 47, nil, "", fill, t.Title+" — "+t.Artist) {
				if u.page == "Cola" {
					u.selectRow(i)
				} else {
					u.play(i)
				}
			}
			box(g, 0, 49, w-14, 1, 0, line)
			if t.Path == p.Path {
				icon(g, 6, 15, 20, icons.AVEqualizer, coral)
			} else {
				u.label(g, 5, 0, 32, 49, 12, fmt.Sprint(i+1), muted, false)
			}
			u.art(g, 36, 7, 35, t)
			for j, v := range []string{t.Title, t.Artist, t.Album, clock(t.DurationSeconds)} {
				c := muted
				if j == 0 {
					c = fg
				}
				u.label(g, offsets[j], 0, offsets[j+1]-offsets[j]-8, 49, 14, v, c, j == 0)
			}
			g.Constraints.Max.Y = px(g, 50)
			return dim{Size: g.Constraints.Max}
		})
	})
}

func sameOrder(a, b []song) bool {
	if len(a) != len(b) {
		return false
	}
	for i, t := range a {
		if t.ID != b[i].ID {
			return false
		}
	}
	return true
}
