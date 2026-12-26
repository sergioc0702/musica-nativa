package storage

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"musica-nativa/internal/core/artwork"
	"musica-nativa/internal/library"
	"strings"
	"time"
)

type Playlist struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	TrackCount int    `json:"trackCount"`
	CreatedAt  int64  `json:"createdAt"`
	// Covers are the pictures of its first songs (up to four different ones),
	// for the playlist's mosaic.
	Covers []string `json:"covers"`
}

func (s *Store) CreatePlaylist(ctx context.Context, name string) (Playlist, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Playlist{}, fmt.Errorf("el nombre de la playlist está vacío")
	}
	playlist := Playlist{ID: uuid.NewString(), Name: name, CreatedAt: time.Now().Unix()}
	_, err := s.db.ExecContext(ctx, `INSERT INTO playlists(id,name,created_at) VALUES(?,?,?)`, playlist.ID, playlist.Name, playlist.CreatedAt)
	return playlist, err
}

func (s *Store) Playlists(ctx context.Context) ([]Playlist, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.id,p.name,p.created_at,COUNT(pt.track_id) FROM playlists p LEFT JOIN playlist_tracks pt ON pt.playlist_id=p.id GROUP BY p.id ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Playlist
	for rows.Next() {
		var playlist Playlist
		if err := rows.Scan(&playlist.ID, &playlist.Name, &playlist.CreatedAt, &playlist.TrackCount); err != nil {
			return nil, err
		}
		result = append(result, playlist)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range result {
		covers, err := s.stringColumn(ctx, `SELECT t.cover_id FROM playlist_tracks pt JOIN tracks t ON t.id=pt.track_id
			WHERE pt.playlist_id=? AND t.cover_id<>'' GROUP BY t.cover_id ORDER BY MIN(pt.position) LIMIT 4`, result[i].ID)
		if err != nil {
			return nil, err
		}
		result[i].Covers = make([]string, 0, len(covers))
		for _, cover := range covers {
			result[i].Covers = append(result[i].Covers, artwork.URL(cover))
		}
	}
	return result, nil
}

func (s *Store) AddTrackToPlaylist(ctx context.Context, playlistID, trackID string) error {
	var position int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(position),-1)+1 FROM playlist_tracks WHERE playlist_id=?`, playlistID).Scan(&position); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO playlist_tracks(playlist_id,track_id,position) VALUES(?,?,?)`, playlistID, trackID, position)
	return err
}

func (s *Store) RemoveTrackFromPlaylist(ctx context.Context, playlistID, trackID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM playlist_tracks WHERE playlist_id=? AND track_id=?`, playlistID, trackID)
	return err
}

func (s *Store) PlaylistTracks(ctx context.Context, playlistID string) ([]library.Track, error) {
	return s.queryTracks(ctx, `SELECT `+prefixColumns("t.", trackColumns)+` FROM playlist_tracks pt JOIN tracks t ON t.id=pt.track_id WHERE pt.playlist_id=? ORDER BY pt.position`, playlistID)
}

func prefixColumns(prefix, columns string) string {
	return prefix + strings.ReplaceAll(columns, ",", ","+prefix)
}

func (s *Store) DeletePlaylist(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM playlists WHERE id=?`, id)
	return err
}
