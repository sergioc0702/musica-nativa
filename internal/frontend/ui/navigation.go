package ui

import (
	"strings"
	"time"

	"musica-nativa/internal/domain/collection"
)

func (u *State) Navigate(page string) {
	if page == "Escena" && !u.HasScene() {
		page = "Inicio"
	}
	u.Message = ""
	if u.Page != page {
		if u.Page == "Lista" && page != "Lista" {
			u.Playlists.Rows = nil
		}
		u.LibrarySortExplicit = false
		u.Home.List.ScrollTo(0)
		u.Playlists.ConfirmDelete = false
		u.FolderRemove = ""
		u.UpdateConfirmVersion = ""
		if page == "Ajustes" {
			u.SettingsList.ScrollTo(0)
		}
		if page == "Diseños" || page == "Temas" {
			u.ThemeUI.List.ScrollTo(0)
		}
		u.ExtraList.ScrollTo(0)
		u.ThemeUI.DeleteID = ""
		if u.Page == "Editar tema" {
			u.ThemeUI.abandon()
		}
	}
	for i, title := range FloatTitles {
		if page == title {
			u.Shell.Panels[i].Open = false
		}
	}
	u.Page = page
	u.All = u.Library.Tracks
	if !u.LibrarySortExplicit {
		u.Column = 0
		u.Descending = false
	}
	switch page {
	case "Álbumes":
		u.Column = 2
	case "Artistas":
		u.Column = 1
	case "Favoritos":
		u.All = nil
		for _, t := range u.Library.Tracks {
			if t.Favorite {
				u.All = append(u.All, t)
			}
		}
	case "Cola":
		u.All = u.Queue
	case "Ajustes", "Playlists", "Letras", "Carpetas", "Ecualizador", "Atajos", "Diagnóstico", "Temas", "Diseños", "Editar tema", "Actualizaciones", "Escena":
		u.All = nil
	case "Lista":
		u.All = u.Playlists.Rows
	case "Grupo":
		u.GroupCover = Song{}
		u.All = nil
		for _, group := range collection.Groups(u.Library.Tracks, u.GroupAlbum) {
			if group.Key == u.GroupKey {
				u.All = group.Tracks
				u.GroupCover = HomeCover(group)
				u.GroupName = group.Name
				break
			}
		}
	}
	u.Filter()
}

func (u *State) Filter() {
	u.Query = u.Search.Text()
	if u.Page == "Álbumes" || u.Page == "Artistas" {
		groups := collection.Groups(u.Library.Tracks, u.Page == "Álbumes")
		query := strings.ToLower(strings.TrimSpace(u.Query))
		u.Groups = nil
		for _, group := range groups {
			if query == "" || strings.Contains(strings.ToLower(group.Name+" "+group.Artist), query) {
				u.Groups = append(u.Groups, group)
			}
		}
		u.Rows = nil
		u.TrackSummary = collection.Summary{}
		u.GroupList.ScrollTo(0)
		return
	}
	u.Groups = nil // list groups belong only to the album/artist listing
	for id := range u.Buttons {
		if strings.HasPrefix(id, "row") {
			delete(u.Buttons, id)
		}
	}
	u.Rows = LibraryRows(u.All, u.Query, u.Page, u.LibrarySortExplicit, u.Column, u.Descending)
	u.TrackSummary = collection.Summarize(u.Rows)
	u.SelectRow(0)
}

func (u *State) SelectRow(i int) {
	u.Selected = max(0, min(i, len(u.Rows)-1))
	u.List.ScrollTo(u.Selected)
}

func (u *State) HomeModel(now time.Time) *collection.Overview {
	day := now.Format("2006-01-02")
	if u.Home.Dirty || u.Home.Day != day || u.Home.Data == nil {
		m := collection.BuildOverview(u.Library.Tracks, u.Home.History, now, u.Home.Seed)
		u.Home.Data = &m
		u.Home.Dirty = false
		u.Home.Day = day
	}
	return u.Home.Data
}

func HomeCover(a collection.Group) Song {
	for _, t := range a.Tracks {
		if t.CoverID != "" {
			return t
		}
	}
	if len(a.Tracks) > 0 {
		return a.Tracks[0]
	}
	return Song{}
}
