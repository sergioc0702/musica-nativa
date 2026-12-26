package storage

import (
	"context"
	"database/sql"
	"musica-nativa/internal/core/artwork"
	"musica-nativa/internal/library"
	"path/filepath"
	"strings"
)

func (s *Store) ReplaceFolders(ctx context.Context, folders []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM folders`); err != nil {
		tx.Rollback()
		return err
	}
	for _, folder := range folders {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO folders(path) VALUES(?)`, folder); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Folders(ctx context.Context) ([]string, error) {
	return s.stringColumn(ctx, `SELECT path FROM folders ORDER BY path COLLATE NOCASE`)
}

func (s *Store) stringColumn(ctx context.Context, query string, args ...any) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func (s *Store) UpsertTracks(ctx context.Context, tracks []library.Track) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	statement := `INSERT INTO tracks(id,path,title,artist,album,album_artist,genre,year,track_number,disc_number,duration_seconds,format,size_bytes,modified_unix,cover_id,available)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,1) ON CONFLICT(id) DO UPDATE SET path=excluded.path,title=excluded.title,
		artist=excluded.artist,album=excluded.album,album_artist=excluded.album_artist,genre=excluded.genre,year=excluded.year,
		track_number=excluded.track_number,disc_number=excluded.disc_number,duration_seconds=excluded.duration_seconds,format=excluded.format,size_bytes=excluded.size_bytes,
		modified_unix=excluded.modified_unix,cover_id=excluded.cover_id,available=1`
	for _, track := range tracks {
		_, err := tx.ExecContext(ctx, statement, track.ID, track.Path, track.Title, track.Artist, track.Album, track.AlbumArtist,
			track.Genre, track.Year, track.TrackNumber, track.DiscNumber, track.DurationSeconds, track.Format, track.SizeBytes, track.ModifiedUnix,
			track.CoverID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

const trackColumns = `id,path,title,artist,album,album_artist,genre,year,track_number,disc_number,duration_seconds,format,size_bytes,modified_unix,cover_id,available,favorite`

type rowScanner interface{ Scan(dest ...any) error }

func scanTrack(row rowScanner) (library.Track, error) {
	var track library.Track
	var available, favorite int
	err := row.Scan(&track.ID, &track.Path, &track.Title, &track.Artist, &track.Album, &track.AlbumArtist, &track.Genre,
		&track.Year, &track.TrackNumber, &track.DiscNumber, &track.DurationSeconds, &track.Format, &track.SizeBytes, &track.ModifiedUnix,
		&track.CoverID, &available, &favorite)
	track.Available = available == 1
	track.Favorite = favorite == 1
	track.CoverURL = artwork.URL(track.CoverID)
	return track, err
}

func (s *Store) queryTracks(ctx context.Context, query string, args ...any) ([]library.Track, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []library.Track
	for rows.Next() {
		track, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, track)
	}
	return result, rows.Err()
}

// Tracks lists the library: the tracks inside the music folders, optionally
// filtered by a search over title, artist and album.
func (s *Store) Tracks(ctx context.Context, query string) ([]library.Track, error) {
	folders, err := s.Folders(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.queryTracks(ctx, `SELECT `+trackColumns+` FROM tracks ORDER BY title COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	roots := folderKeys(folders)
	needle := strings.ToLower(strings.TrimSpace(query))
	result := make([]library.Track, 0, len(all))
	for _, track := range all {
		if !insideAnyFolder(track.Path, roots) {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(track.Title+" "+track.Artist+" "+track.Album), needle) {
			continue
		}
		result = append(result, track)
	}
	return result, nil
}

// Track returns one catalog entry, inside the library or not, or sql.ErrNoRows.
func (s *Store) Track(ctx context.Context, id string) (library.Track, error) {
	return scanTrack(s.db.QueryRowContext(ctx, `SELECT `+trackColumns+` FROM tracks WHERE id=?`, id))
}

// TracksByIDs returns the catalog entries for ids, in the same order, skipping
// unknown ids.
func (s *Store) TracksByIDs(ctx context.Context, ids []string) ([]library.Track, error) {
	all, err := s.queryTracks(ctx, `SELECT `+trackColumns+` FROM tracks`)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]library.Track, len(all))
	for _, track := range all {
		byID[track.ID] = track
	}
	result := make([]library.Track, 0, len(ids))
	for _, id := range ids {
		if track, ok := byID[id]; ok {
			result = append(result, track)
		}
	}
	return result, nil
}

// KnownTracks returns every catalog entry keyed by library.PathKey, so a scan
// can skip files that have not changed.
func (s *Store) KnownTracks(ctx context.Context) (map[string]library.Track, error) {
	all, err := s.queryTracks(ctx, `SELECT `+trackColumns+` FROM tracks`)
	if err != nil {
		return nil, err
	}
	known := make(map[string]library.Track, len(all))
	for _, track := range all {
		known[library.PathKey(track.Path)] = track
	}
	return known, nil
}

// RemoveTracksOutsideFolders deletes catalog entries that no music folder
// covers any more. Favorites and playlist entries are kept out of sight, so they
// come back if their folder is added again.
func (s *Store) RemoveTracksOutsideFolders(ctx context.Context) error {
	folders, err := s.Folders(ctx)
	if err != nil {
		return err
	}
	candidates, err := s.queryTracks(ctx, `SELECT `+trackColumns+` FROM tracks
		WHERE favorite=0 AND id NOT IN (SELECT track_id FROM playlist_tracks)`)
	if err != nil {
		return err
	}
	roots := folderKeys(folders)
	var outside []string
	for _, track := range candidates {
		if !insideAnyFolder(track.Path, roots) {
			outside = append(outside, track.ID)
		}
	}
	return s.updateTracks(ctx, `DELETE FROM tracks WHERE id=?`, outside)
}

func (s *Store) updateTracks(ctx context.Context, statement string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, statement, id); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// folderKeys turns music folders into comparable path prefixes.
func folderKeys(folders []string) []string {
	keys := make([]string, 0, len(folders))
	for _, folder := range folders {
		key := library.PathKey(folder)
		if !strings.HasSuffix(key, string(filepath.Separator)) {
			key += string(filepath.Separator)
		}
		keys = append(keys, key)
	}
	return keys
}

func insideAnyFolder(path string, roots []string) bool {
	key := library.PathKey(path)
	for _, root := range roots {
		if strings.HasPrefix(key, root) {
			return true
		}
	}
	return false
}

func (s *Store) ToggleFavorite(ctx context.Context, trackID string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE tracks SET favorite=CASE favorite WHEN 1 THEN 0 ELSE 1 END WHERE id=?`, trackID)
	if err != nil {
		return err
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// MarkMissingUnderRoots flags tracks inside roots that a complete scan did not
// find. Tracks under unreachable folders are left alone.
func (s *Store) MarkMissingUnderRoots(ctx context.Context, roots []string, present map[string]struct{}) error {
	if len(roots) == 0 {
		return nil
	}
	candidates, err := s.queryTracks(ctx, `SELECT `+trackColumns+` FROM tracks WHERE available=1`)
	if err != nil {
		return err
	}
	keys := folderKeys(roots)
	var missing []string
	for _, track := range candidates {
		if _, ok := present[track.ID]; ok {
			continue
		}
		if insideAnyFolder(track.Path, keys) {
			missing = append(missing, track.ID)
		}
	}
	return s.updateTracks(ctx, `UPDATE tracks SET available=0 WHERE id=?`, missing)
}
