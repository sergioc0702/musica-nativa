package commands

import (
	"strings"

	"musica-nativa/internal/frontend/ui"
)

func LoadPlaylist(u *ui.State, id string) bool {
	generation := u.Playlists.Generation + 1
	results, stop := u.Playlists.Results, u.Stop
	if !u.Send(func(s ui.Service) error {
		tracks, err := s.GetPlaylistTracks(id)
		select {
		case results <- ui.PlaylistViewResult{ID: id, Generation: generation, Rows: tracks, Err: err}:
		case <-stop:
		}
		return nil
	}) {
		return false
	}
	u.Playlists.Generation = generation
	return true
}

func OpenPlaylist(u *ui.State, id string) {
	if !LoadPlaylist(u, id) {
		return
	}
	u.LibrarySortExplicit = false
	u.Playlists.ID = id
	u.Playlists.Rows = nil
	u.Playlists.ConfirmDelete = false
	u.Navigate("Lista")
}

func RemoveSelectedFromPlaylist(u *ui.State) {
	if u.Selected < 0 || u.Selected >= len(u.Rows) || u.Playlists.ID == "" {
		return
	}
	id, track := u.Playlists.ID, u.Rows[u.Selected].ID
	ChangeLibrary(u, func(s ui.Service) error { return s.RemoveTrackFromPlaylist(id, track) })
}

func CreatePlaylist(u *ui.State, name string) {
	name = strings.TrimSpace(name)
	if name != "" {
		ChangeLibrary(u, func(s ui.Service) error { _, e := s.CreatePlaylist(name); return e })
	}
}

func AddPlaylistTrack(u *ui.State, id, track string) {
	if id != "" && track != "" {
		ChangeLibrary(u, func(s ui.Service) error { return s.AddTrackToPlaylist(id, track) })
	}
}

func FindPlaylist(u *ui.State, name string) string {
	for _, p := range u.Library.Playlists {
		if p.Name == name {
			return p.ID
		}
	}
	return ""
}
