package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"musica-nativa/internal/domain/library"
)

// LookupTrack also verifies that the original file still exists on disk.
func (s *Store) LookupTrack(trackID string) (library.Track, error) {
	track, err := s.Track(context.Background(), trackID)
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
