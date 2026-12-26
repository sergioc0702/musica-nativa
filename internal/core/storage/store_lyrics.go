package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// StoredLyric is a row of the lyrics table.
type StoredLyric struct {
	Source       string
	Text         string
	Instrumental bool
	Checked      time.Time
}

// StoredLyrics returns the lyrics kept for a track, if any.
func (s *Store) StoredLyrics(ctx context.Context, trackID string) (StoredLyric, bool, error) {
	var stored StoredLyric
	var instrumental int
	var checked int64
	err := s.db.QueryRowContext(ctx, `SELECT source,text,instrumental,checked_unix FROM lyrics WHERE track_id=?`, trackID).
		Scan(&stored.Source, &stored.Text, &instrumental, &checked)
	if errors.Is(err, sql.ErrNoRows) {
		return StoredLyric{}, false, nil
	}
	if err != nil {
		return StoredLyric{}, false, err
	}
	stored.Instrumental, stored.Checked = instrumental == 1, time.Unix(checked, 0)
	return stored, true, nil
}

// SaveStoredLyrics keeps lyrics for a track, replacing what was kept before.
func (s *Store) SaveStoredLyrics(ctx context.Context, trackID string, stored StoredLyric) error {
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

// SaveBatchLyrics is a compare-and-swap with the value read before the network
// request. It never replaces manual text or results changed during the request.
func (s *Store) SaveBatchLyrics(ctx context.Context, trackID string, before StoredLyric, hadBefore bool, next StoredLyric) (bool, error) {
	if hadBefore {
		res, err := s.db.ExecContext(ctx, `UPDATE lyrics SET source=?,text=?,instrumental=?,checked_unix=? WHERE track_id=? AND source!='manual' AND source=? AND text=? AND instrumental=? AND checked_unix=?`, next.Source, next.Text, next.Instrumental, next.Checked.Unix(), trackID, before.Source, before.Text, before.Instrumental, before.Checked.Unix())
		if err != nil {
			return false, err
		}
		rows, err := res.RowsAffected()
		return rows > 0, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO lyrics(track_id,source,text,instrumental,checked_unix) VALUES(?,?,?,?,?) ON CONFLICT(track_id) DO NOTHING`, trackID, next.Source, next.Text, next.Instrumental, next.Checked.Unix())
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}
