package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"musica-nativa/internal/library"
	"os"
)

func (s *LibraryService) SearchTracks(query string) ([]library.Track, error) {
	return s.store.Tracks(context.Background(), query)
}

func (s *LibraryService) GetPlaylistTracks(playlistID string) ([]library.Track, error) {
	return s.store.PlaylistTracks(context.Background(), playlistID)
}

func (s *LibraryService) CreatePlaylist(name string) (Playlist, error) {
	return s.store.CreatePlaylist(context.Background(), name)
}

func (s *LibraryService) DeletePlaylist(id string) error {
	return s.store.DeletePlaylist(context.Background(), id)
}

func (s *LibraryService) AddTrackToPlaylist(playlistID, trackID string) error {
	return s.store.AddTrackToPlaylist(context.Background(), playlistID, trackID)
}

func (s *LibraryService) RemoveTrackFromPlaylist(playlistID, trackID string) error {
	return s.store.RemoveTrackFromPlaylist(context.Background(), playlistID, trackID)
}

func (s *LibraryService) ToggleFavorite(trackID string) error {
	if err := s.store.ToggleFavorite(context.Background(), trackID); err != nil {
		return err
	}
	s.emitPlayback()
	return nil
}

func (s *LibraryService) trackByID(trackID string) (library.Track, error) {
	track, err := s.store.Track(context.Background(), trackID)
	if errors.Is(err, sql.ErrNoRows) {
		return library.Track{}, fmt.Errorf("canción no encontrada")
	}
	if err != nil {
		return library.Track{}, err
	}
	if _, err := os.Stat(track.Path); err != nil {
		track.Available = false
	}
	return track, nil
}
