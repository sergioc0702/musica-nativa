package storage

import (
	"context"
	"fmt"

	"musica-nativa/internal/domain/artwork"
)

func (s *Store) migrate(ctx context.Context) error {
	statements := []string{
		`PRAGMA foreign_keys = ON`,
		`CREATE TABLE IF NOT EXISTS tracks (
			id TEXT PRIMARY KEY, path TEXT NOT NULL UNIQUE, title TEXT NOT NULL,
			artist TEXT NOT NULL, album TEXT NOT NULL, album_artist TEXT NOT NULL,
			genre TEXT NOT NULL DEFAULT '', year INTEGER NOT NULL DEFAULT 0,
			track_number INTEGER NOT NULL DEFAULT 0, disc_number INTEGER NOT NULL DEFAULT 0,
			duration_seconds INTEGER NOT NULL DEFAULT 0,
			format TEXT NOT NULL, size_bytes INTEGER NOT NULL DEFAULT 0, modified_unix INTEGER NOT NULL DEFAULT 0,
			cover_data_url TEXT NOT NULL DEFAULT '', available INTEGER NOT NULL DEFAULT 1,
			favorite INTEGER NOT NULL DEFAULT 0, cover_id TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS tracks_title_idx ON tracks(title COLLATE NOCASE)`,
		`CREATE INDEX IF NOT EXISTS tracks_artist_idx ON tracks(artist COLLATE NOCASE)`,
		`CREATE TABLE IF NOT EXISTS artwork (id TEXT PRIMARY KEY, mime TEXT NOT NULL, data BLOB NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS folders (path TEXT PRIMARY KEY)`,
		`CREATE TABLE IF NOT EXISTS playlists (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS playlist_tracks (
			playlist_id TEXT NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
			track_id TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
			position INTEGER NOT NULL,
			PRIMARY KEY (playlist_id, track_id)
		)`,
		`CREATE TABLE IF NOT EXISTS themes (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, background TEXT NOT NULL, accent TEXT NOT NULL,
			surface TEXT NOT NULL, text_color TEXT NOT NULL, muted TEXT NOT NULL,
			background_image TEXT NOT NULL DEFAULT '', built_in INTEGER NOT NULL DEFAULT 0,
			background_image_id TEXT NOT NULL DEFAULT '', design TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS preferences (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
		// One row per listen, for the home page's history.
		`CREATE TABLE IF NOT EXISTS plays (track_id TEXT NOT NULL, played_unix INTEGER NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS plays_track_idx ON plays(track_id, played_unix)`,
		// Lyrics added in the app ("manual") and what LRCLIB answered: its
		// lyrics ("lrclib") or that it had none ("none"), so it is not asked again.
		`CREATE TABLE IF NOT EXISTS lyrics (
			track_id TEXT PRIMARY KEY, source TEXT NOT NULL, text TEXT NOT NULL DEFAULT '',
			instrumental INTEGER NOT NULL DEFAULT 0, checked_unix INTEGER NOT NULL DEFAULT 0
		)`,
		`INSERT OR IGNORE INTO preferences(key, value) VALUES ('activeTheme', 'aurora-desktop')`,
		`INSERT OR IGNORE INTO preferences(key, value) VALUES ('volume', '72')`,
		`INSERT OR IGNORE INTO preferences(key, value) VALUES ('outputMode', 'shared')`,
		`INSERT OR IGNORE INTO preferences(key, value) VALUES ('equalizerEnabled', 'false')`,
		`INSERT OR IGNORE INTO preferences(key, value) VALUES ('equalizerBands', '[0,0,0,0,0,0,0,0,0,0]')`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("database migration: %w", err)
		}
	}
	// Databases created by version 1.0.0 lack the picture references.
	if _, err := s.ensureColumn(ctx, "tracks", "cover_id", `TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	if _, err := s.ensureColumn(ctx, "themes", "background_image_id", `TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	// Existing profiles do not specify a design family: leave them standard.
	if _, err := s.ensureColumn(ctx, "themes", "design", `TEXT NOT NULL DEFAULT ''`); err != nil {
		return err
	}
	// Versions before 1.0.3 did not keep disc numbers. Forgetting the
	// modification times makes the next scan read every file's tags again.
	addedDiscs, err := s.ensureColumn(ctx, "tracks", "disc_number", `INTEGER NOT NULL DEFAULT 0`)
	if err != nil {
		return err
	}
	if addedDiscs {
		if _, err := s.db.ExecContext(ctx, `UPDATE tracks SET modified_unix=0`); err != nil {
			return fmt.Errorf("database migration: %w", err)
		}
	}
	for _, theme := range builtInThemes() {
		if err := s.saveBuiltInTheme(ctx, theme); err != nil {
			return err
		}
	}
	return s.moveInlineImages(ctx)
}

// ensureColumn adds column to table when it is missing and says whether it did.
func (s *Store) ensureColumn(ctx context.Context, table, column, definition string) (bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return false, err
	}
	found := false
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return false, err
		}
		found = found || name == column
	}
	if err := rows.Close(); err != nil {
		return false, err
	}
	if found {
		return false, nil
	}
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE `+table+` ADD COLUMN `+column+` `+definition); err != nil {
		return false, fmt.Errorf("database migration: %w", err)
	}
	return true, nil
}

// moveInlineImages takes the pictures that version 1.0.0 stored as data URLs
// inside track and theme rows out of those rows.
func (s *Store) moveInlineImages(ctx context.Context) error {
	// Track covers come from the music files: forgetting the modification time
	// makes the next scan read those files again and store their covers.
	result, err := s.db.ExecContext(ctx, `UPDATE tracks SET cover_data_url='', modified_unix=0 WHERE cover_data_url<>''`)
	if err != nil {
		return fmt.Errorf("database migration: %w", err)
	}
	moved, _ := result.RowsAffected()

	// Theme backgrounds were chosen by the listener and only exist here.
	themeIDs, err := s.stringColumn(ctx, `SELECT id FROM themes WHERE background_image<>''`)
	if err != nil {
		return err
	}
	for _, id := range themeIDs {
		var dataURL string
		if err := s.db.QueryRowContext(ctx, `SELECT background_image FROM themes WHERE id=?`, id).Scan(&dataURL); err != nil {
			return err
		}
		imageID := ""
		if art, err := artwork.FromDataURL(dataURL); err == nil {
			if err := s.SaveArtwork(ctx, art); err != nil {
				return err
			}
			imageID = art.ID
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE themes SET background_image='', background_image_id=? WHERE id=?`, imageID, id); err != nil {
			return err
		}
		moved++
	}
	if moved > 0 {
		// Give back the disk space the inline pictures used.
		if _, err := s.db.ExecContext(ctx, `VACUUM`); err != nil {
			return fmt.Errorf("database migration: %w", err)
		}
	}
	return nil
}
