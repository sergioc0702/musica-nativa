//go:build !wails

package gioapp

import (
	"image"
	"strings"
)

type playlistViewResult struct {
	id         string
	generation uint64
	rows       []song
	err        error
}

func (u *ui) changeLibrary(action command) {
	u.send(func(s *LibraryService) error {
		if err := action(s); err != nil {
			return err
		}
		u.reload()
		return nil
	})
}
func (u *ui) loadPlaylist(id string) {
	u.playlistGeneration++
	generation := u.playlistGeneration
	u.send(func(s *LibraryService) error {
		tracks, err := s.GetPlaylistTracks(id)
		select {
		case u.playlistResults <- playlistViewResult{id, generation, tracks, err}:
		case <-u.stop:
		}
		return nil
	})
}
func (u *ui) openPlaylist(id string) {
	u.librarySortExplicit = false
	u.playlistID = id
	u.playlistRows = nil
	u.confirmPlaylistDelete = false
	u.navigate("Lista")
	u.loadPlaylist(id)
}
func (u *ui) removeSelectedFromPlaylist() {
	if u.selected < 0 || u.selected >= len(u.rows) || u.playlistID == "" {
		return
	}
	id, track := u.playlistID, u.rows[u.selected].ID
	u.changeLibrary(func(s *LibraryService) error { return s.RemoveTrackFromPlaylist(id, track) })
}
func imagePoint(x, y int) (p image.Point) { p.X = x; p.Y = y; return }

func (u *ui) toggleNativeFavorite(id string) {
	if id != "" {
		u.changeLibrary(func(s *LibraryService) error { return s.ToggleFavorite(id) })
	}
}
func (u *ui) createNativePlaylist(name string) {
	name = strings.TrimSpace(name)
	if name != "" {
		u.changeLibrary(func(s *LibraryService) error { _, e := s.CreatePlaylist(name); return e })
	}
}
func (u *ui) addNativePlaylistTrack(id, track string) {
	if id != "" && track != "" {
		u.changeLibrary(func(s *LibraryService) error { return s.AddTrackToPlaylist(id, track) })
	}
}
func (u *ui) findNativePlaylist(name string) string {
	for _, p := range u.library.Playlists {
		if p.Name == name {
			return p.ID
		}
	}
	return ""
}
