package core

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// storedLyrics is a row of the lyrics table.
type storedLyrics struct {
	Source       string
	Text         string
	Instrumental bool
	Checked      time.Time
}

// StoredLyrics returns the lyrics kept for a track, if any.
func (s *Store) StoredLyrics(ctx context.Context, trackID string) (storedLyrics, bool, error) {
	var stored storedLyrics
	var instrumental int
	var checked int64
	err := s.db.QueryRowContext(ctx, `SELECT source,text,instrumental,checked_unix FROM lyrics WHERE track_id=?`, trackID).
		Scan(&stored.Source, &stored.Text, &instrumental, &checked)
	if errors.Is(err, sql.ErrNoRows) {
		return storedLyrics{}, false, nil
	}
	if err != nil {
		return storedLyrics{}, false, err
	}
	stored.Instrumental, stored.Checked = instrumental == 1, time.Unix(checked, 0)
	return stored, true, nil
}

// SaveStoredLyrics keeps lyrics for a track, replacing what was kept before.
func (s *Store) SaveStoredLyrics(ctx context.Context, trackID string, stored storedLyrics) error {
	instrumental := 0
	if stored.Instrumental {
		instrumental = 1
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO lyrics(track_id,source,text,instrumental,checked_unix) VALUES(?,?,?,?,?)
		ON CONFLICT(track_id) DO UPDATE SET source=excluded.source,text=excluded.text,
		instrumental=excluded.instrumental,checked_unix=excluded.checked_unix`,
		trackID, stored.Source, stored.Text, instrumental, stored.Checked.Unix())
	return err
}

// DeleteStoredLyrics forgets the lyrics kept for a track from source.
func (s *Store) DeleteStoredLyrics(ctx context.Context, trackID string, sources ...string) error {
	for _, source := range sources {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM lyrics WHERE track_id=? AND source=?`, trackID, source); err != nil {
			return err
		}
	}
	return nil
}
