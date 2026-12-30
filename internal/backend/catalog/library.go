package catalog

import (
	"context"
	"path/filepath"
	"strings"

	"musica-nativa/internal/domain/library"
)

func (s *Catalog) SearchTracks(query string) ([]library.Track, error) {
	return s.store.Tracks(context.Background(), query)
}

func (s *Catalog) GetPlaylistTracks(playlistID string) ([]library.Track, error) {
	return s.store.PlaylistTracks(context.Background(), playlistID)
}

func (s *Catalog) CreatePlaylist(name string) (library.Playlist, error) {
	return s.store.CreatePlaylist(context.Background(), name)
}

func (s *Catalog) DeletePlaylist(id string) error {
	return s.store.DeletePlaylist(context.Background(), id)
}

func (s *Catalog) AddTrackToPlaylist(playlistID, trackID string) error {
	return s.store.AddTrackToPlaylist(context.Background(), playlistID, trackID)
}

func (s *Catalog) RemoveTrackFromPlaylist(playlistID, trackID string) error {
	return s.store.RemoveTrackFromPlaylist(context.Background(), playlistID, trackID)
}

func (s *Catalog) ToggleFavorite(trackID string) error {
	if err := s.store.ToggleFavorite(context.Background(), trackID); err != nil {
		return err
	}
	s.emitPlayback()
	return nil
}

// AddFolders adds music folders and makes sure they get scanned, even when a
// scan is already running.
func (s *Catalog) AddFolders(selected []string) ([]string, error) {
	folders, err := s.store.Folders(context.Background())
	if err != nil {
		return nil, err
	}
	merged := normalizeFolders(append(folders, selected...))
	if err := s.store.ReplaceFolders(context.Background(), merged); err != nil {
		return nil, err
	}
	s.scanFoldersAgain(true)
	return merged, nil
}

// RemoveMusicFolder takes a folder and the tracks only it covered out of the
// library. Tracks still inside another music folder stay.
func (s *Catalog) RemoveMusicFolder(path string) error {
	ctx := context.Background()
	folders, err := s.store.Folders(ctx)
	if err != nil {
		return err
	}
	clean := filepath.Clean(path)
	filtered := make([]string, 0, len(folders))
	for _, folder := range folders {
		if !strings.EqualFold(filepath.Clean(folder), clean) {
			filtered = append(filtered, folder)
		}
	}
	if err := s.store.ReplaceFolders(ctx, filtered); err != nil {
		return err
	}
	ids, err := s.store.PruneCatalog(ctx)
	if err != nil {
		return err
	}
	if s.retain != nil {
		s.retain(ids)
	}
	// A scan that started with the old list must not finish with it.
	s.scanFoldersAgain(false)
	return nil
}

func normalizeFolders(folders []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(folders))
	for _, folder := range folders {
		folder = filepath.Clean(strings.TrimSpace(folder))
		if folder == "" || folder == "." {
			continue
		}
		key := strings.ToLower(folder)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, folder)
	}
	return result
}
