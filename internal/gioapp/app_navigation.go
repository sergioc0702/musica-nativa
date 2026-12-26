//go:build !wails

package gioapp

import (
	"strings"
)

func (u *ui) navigate(page string) {
	if page == "Escena" && !u.hasNativeScene() {
		page = "Inicio"
	}
	u.msg = ""
	if u.page != page {
		if u.page == "Lista" && page != "Lista" {
			u.playlistRows = nil
		}
		u.librarySortExplicit = false
		u.homeList.ScrollTo(0)
		u.confirmPlaylistDelete = false
		u.folderRemove = ""
		u.updateConfirmVersion = ""
		if page == "Ajustes" {
			u.settingsList.ScrollTo(0)
		}
		if page == "Diseños" || page == "Temas" {
			u.themeUI.list.ScrollTo(0)
		}
		u.extraList.ScrollTo(0)
		u.themeUI.deleteID = ""
		if u.page == "Editar tema" {
			u.themeUI.abandon()
		}
	}
	for i, title := range nativeFloatTitles {
		if page == title {
			u.shell.panels[i].open = false
		}
	}
	u.page = page
	u.all = u.library.Tracks
	if !u.librarySortExplicit {
		u.col = 0
		u.desc = false
	}
	switch page {
	case "Álbumes":
		u.col = 2
	case "Artistas":
		u.col = 1
	case "Favoritos":
		u.all = nil
		for _, t := range u.library.Tracks {
			if t.Favorite {
				u.all = append(u.all, t)
			}
		}
	case "Cola":
		u.all = u.queue
	case "Ajustes", "Playlists", "Letras", "Carpetas", "Ecualizador", "Atajos", "Diagnóstico", "Temas", "Diseños", "Editar tema", "Actualizaciones", "Escena":
		u.all = nil
	case "Lista":
		u.all = u.playlistRows
	case "Grupo":
		u.groupCover = song{}
		u.all = nil
		for _, group := range nativeGroups(u.library.Tracks, u.groupAlbum) {
			if group.key == u.groupKey {
				u.all = group.tracks
				u.groupCover = nativeHomeCover(group)
				u.groupName = group.name
				break
			}
		}
	}
	u.filter()
}

func (u *ui) filter() {
	u.query = u.search.Text()
	if u.page == "Álbumes" || u.page == "Artistas" {
		groups := nativeGroups(u.library.Tracks, u.page == "Álbumes")
		query := strings.ToLower(strings.TrimSpace(u.query))
		u.groups = nil
		for _, group := range groups {
			if query == "" || strings.Contains(strings.ToLower(group.name+" "+group.artist), query) {
				u.groups = append(u.groups, group)
			}
		}
		u.rows = nil
		u.trackSummary = nativeTrackSummary{}
		u.groupList.ScrollTo(0)
		return
	}
	u.groups = nil // list groups belong only to the album/artist listing
	for id := range u.buttons {
		if strings.HasPrefix(id, "row") {
			delete(u.buttons, id)
		}
	}
	u.rows = nativeLibraryRows(u.all, u.query, u.page, u.librarySortExplicit, u.col, u.desc)
	u.trackSummary = nativeLibraryTrackSummary(u.rows)
	u.selectRow(0)
}

func (u *ui) selectRow(i int) {
	u.selected = max(0, min(i, len(u.rows)-1))
	u.list.ScrollTo(u.selected)
}
