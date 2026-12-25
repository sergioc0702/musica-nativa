//go:build gio

package main

import (
	"fmt"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"time"
)

func (u *ui) draw(g ctx) PlaybackState {
	w, h := g.Metric.PxToDp(g.Constraints.Max.X), g.Metric.PxToDp(g.Constraints.Max.Y)
	W, H := int(w), int(h)
	left, right := nativeShellGeometry(W, u.shell.collapsed, u.shell.rightMode)
	bottom := H - 94

	x := left + 22
	cw := W - right - x - 22
	rx := W - right + 18
	rw := right - 36
	paint.Fill(g.Ops, bg)
	u.drawNativeThemeBackground(g, left, 0, W-left-right, H)
	box(g, 0, 0, left, H, 0, panel)
	if right > 0 {
		box(g, W-right, 0, right, H, 0, panel)
	}
	if !u.libraryLoaded {
		u.sectionTitle(g, x, 40, cw, 50, "Abriendo biblioteca…")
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
	box(g, 13, 23, 36, 36, radiusLG, coral)
	icon(g, 18, 28, iconLG+2, icons.AVEqualizer, accentOn())
	u.text(g, 56, 18, left-63, 46, "música", nativeTextStyle{Size: typeSubheading, Color: fg, Bold: true})
	u.text(g, 119, 18, left-119, 46, "nativa", nativeTextStyle{Size: typeSubheading, Color: coral, Bold: true})
	if left > 100 {
		if u.button(g, "collapse-side", left-32, 58, 25, 24, icons.NavigationChevronLeft, "", ink{}, "Contraer menú") {
			u.shell.collapsed = true
		}
	} else if W >= 1130 {
		if u.button(g, "expand-side", 18, 57, 25, 24, icons.NavigationChevronRight, "", ink{}, "Expandir menú") {
			u.shell.collapsed = false
		}
	}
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
		clicked := false
		if left < 100 {
			clicked = u.button(g, name, 9, y, left-18, 40, ic, title, fill, name)
		} else {
			clicked = u.buttonLeading(g, name, 9, y, left-18, 40, ic, title, fill, name)
		}
		if clicked {
			u.navigate(name)
		}
	}
	searchIcon := muted
	if g.Focused(&u.search) {
		searchIcon = coral
	}
	u.inputField(g, x, 15, cw-208, 40, 38, &u.search, "Busca canciones, artistas, álbumes…", typeBody)
	icon(g, x+12, 25, iconMD, icons.ActionSearch, searchIcon)
	if u.search.Text() != u.query {
		if u.page == "Inicio" {
			u.page = "Canciones"
		}
		u.filter()
	}
	if u.button(g, "add", x+cw-196, 15, 154, 40, icons.ContentAdd, "Añadir música", coral) {
		u.chooseFolder()
	}
	rightToggle := ink{}
	if right > 0 {
		rightToggle = active
	}
	if u.button(g, "now-playing-toggle", x+cw-36, 15, 36, 40, icons.AVAlbum, "", rightToggle, "Mostrar u ocultar reproducción") {
		if right > 0 {
			u.shell.rightMode = -1
		} else {
			u.shell.rightMode = 1
		}
	}
	heading := u.page
	if u.page == "Inicio" {
		heading = nativeGreeting(time.Now())
	}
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
	u.pageTitle(g, x, 67, cw, 43, heading)
	info := fmt.Sprintf("%d canciones", len(u.rows))
	if u.page == "Inicio" {
		m := u.nativeHomeModel(time.Now())
		info = fmt.Sprintf("%d canciones · %d álbumes · %d artistas · %d h %d min", m.songCount, m.albumCount, m.artistCount, m.seconds/3600, (m.seconds%3600)/60)
	}
	if u.page == "Álbumes" || u.page == "Artistas" {
		info = fmt.Sprintf("%d %s", len(u.groups), u.page)
	}
	switch u.page {
	case "Ajustes":
		info = "Biblioteca, audio y apariencia"
	case "Playlists":
		info = fmt.Sprintf("%d listas de reproducción", len(u.library.Playlists))
	case "Ecualizador":
		info = "Ajusta tu sonido · 10 bandas"
	case "Letras":
		info = "Letras locales y sincronización"
	case "Temas":
		info = fmt.Sprintf("%d temas disponibles", len(u.library.Themes))
	case "Editar tema":
		info = "Personaliza la apariencia"
	case "Carpetas":
		info = fmt.Sprintf("%d carpetas de música", len(u.library.Folders))
	case "Diagnóstico":
		info = "Estado de la biblioteca y del audio"
	case "Atajos":
		info = "Controla Música Nativa desde el teclado"
	}
	if u.scanProgress.Phase != "" && u.scanProgress.Phase != "done" && u.msg == "" {
		info = fmt.Sprintf("Escaneando: %d pistas", u.scanProgress.Discovered)
	}
	if u.msg != "" {
		info = u.msg
	}
	u.text(g, x, 108, cw, 24, info, nativeTextStyle{Size: typeUI, Color: muted})
	if len(u.rows) > 0 && u.page != "Cola" && u.page != "Inicio" {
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
	} else if u.page == "Inicio" {
		u.homeOverview(g, x, 143, cw, bottom-143, p, cur)
	} else if len(u.rows) > 0 {
		u.table(g, x, 195, cw, bottom-195, p)
	} else if (u.page == "Inicio" || u.page == "Canciones") && len(u.library.Tracks) == 0 {
		u.emptyState(g, x, 195, cw, "Tu biblioteca está vacía", "Añade una carpeta local para comenzar.")
		if u.button(g, "empty-add", x, 286, min(cw, 210), 40, icons.ContentAdd, "Añadir música", coral) {
			u.chooseFolder()
		}
	}
	if right > 0 {
		sideTitle := "Reproduciendo"
		if p.Path == "" {
			sideTitle = "En espera"
		}
		u.sectionTitle(g, rx, 11, rw, 40, sideTitle)
		size := min(rw-20, max(105, bottom-340))
		u.artSize(g, rx+(rw-size)/2, 61, size, cur, nativeNowPlayingBucket(px(g, size)))
		yy := size + 72
		u.text(g, rx, yy, rw, 30, cur.Title, nativeTextStyle{Size: typeSubheading, Color: fg, Bold: true})
		u.text(g, rx, yy+30, rw, 23, cur.Artist, nativeTextStyle{Size: typeUI, Color: muted})
		if cur.ID != "" {
			u.trackActions(g, rx, yy+57, rw, cur)
		}
		divider(g, rx, yy+101, rw)
		u.cardTitle(g, rx, yy+105, rw, 30, "A continuación")
		for i := 0; i < 3 && at+1+i < len(u.queue); i++ {
			t := u.queue[at+1+i]
			y := yy + 141 + i*50
			if y+43 > bottom-52 {
				break
			}
			u.art(g, rx, y, 39, t)
			u.text(g, rx+48, y, rw-49, 21, t.Title, nativeTextStyle{Size: typeUI, Color: fg, Bold: true})
			u.text(g, rx+48, y+21, rw-49, 18, t.Artist, nativeTextStyle{Size: typeMicro, Color: muted})
		}
		if cur.ID != "" && u.button(g, "lyrics", rx, bottom-48, rw/2-4, 36, icons.AVSubtitles, "Letras", line) {
			u.openLyrics(cur.ID)
		}
		if u.button(g, "queue", rx+rw/2+4, bottom-48, rw/2-4, 36, icons.AVQueueMusic, "Cola", line) {
			u.navigate("Cola")
		}
	}
	u.drawFloating(g, W, bottom, p, cur)
	u.drawPlayerBar(g, W, bottom, p, cur)
	return p
}
func (u *ui) table(g ctx, x, y, w, h int, p PlaybackState) {
	offsets := []int{79, w * 39 / 100, w * 62 / 100, w - 114, w - 14}
	if w < 620 {
		offsets[1] = w * 47 / 100
		offsets[2] = offsets[3]
	}
	box(g, x, y, w-14, 33, radiusMD, surfaceRaised())
	u.caption(g, x+8, y, 28, 33, "#", muted)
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
		if u.buttonLeading(g, s, x+offsets[i]-12, y, offsets[i+1]-offsets[i], 33, nil, s, ink{}) {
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
			// Whitespace separates rows without extra paint operations.
			if t.Path == p.Path {
				icon(g, 6, 15, iconMD, icons.AVEqualizer, coral)
			} else {
				u.text(g, 5, 0, 32, 49, fmt.Sprint(i+1), nativeTextStyle{Size: typeMicro, Color: muted, Align: text.Middle})
			}
			u.art(g, 36, 7, 35, t)
			for j, v := range []string{t.Title, t.Artist, t.Album, clock(t.DurationSeconds)} {
				c := muted
				if j == 0 {
					c = fg
				}
				if offsets[j+1] > offsets[j]+8 {
					u.text(g, offsets[j], 0, offsets[j+1]-offsets[j]-8, 49, v, nativeTextStyle{Size: typeUI, Color: c, Bold: j == 0})
				}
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
