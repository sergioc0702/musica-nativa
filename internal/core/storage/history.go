package storage

import (
	"context"
	"time"
)

// TrackPlays is how many times a song was listened to.
type TrackPlays struct {
	TrackID string `json:"trackId"`
	Plays   int    `json:"plays"`
}

// ResumePoint is the song that was playing last and where it was.
type ResumePoint struct {
	TrackID    string `json:"trackId"`
	PositionMs int64  `json:"positionMs"`
}

// ListeningHistory is what the home page builds on.
type ListeningHistory struct {
	// Recent holds track IDs, the most recently listened first.
	Recent []string `json:"recent"`
	// Top holds the most listened songs, most plays first.
	Top []TrackPlays `json:"top"`
	// LastPlayed is when each listened song was last heard (Unix seconds).
	LastPlayed map[string]int64 `json:"lastPlayed"`
	Resume     *ResumePoint     `json:"resume,omitempty"`
}

// AddPlay records that a track was listened to at at.
func (s *Store) AddPlay(ctx context.Context, trackID string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO plays(track_id, played_unix) VALUES(?, ?)`, trackID, at.Unix())
	return err
}

// ListeningHistory returns recent and most listened songs, without the resume point.
func (s *Store) ListeningHistory(ctx context.Context) (ListeningHistory, error) {
	history := ListeningHistory{Recent: []string{}, Top: []TrackPlays{}, LastPlayed: map[string]int64{}}
	rows, err := s.db.QueryContext(ctx, `SELECT track_id, MAX(played_unix) AS last FROM plays GROUP BY track_id ORDER BY last DESC, MAX(rowid) DESC`)
	if err != nil {
		return history, err
	}
	for rows.Next() {
		var id string
		var last int64
		if err := rows.Scan(&id, &last); err != nil {
			rows.Close()
			return history, err
		}
		history.LastPlayed[id] = last
		if len(history.Recent) < 60 {
			history.Recent = append(history.Recent, id)
		}
	}
	if err := rows.Close(); err != nil {
		return history, err
	}
	rows, err = s.db.QueryContext(ctx, `SELECT track_id, COUNT(*) AS plays FROM plays GROUP BY track_id ORDER BY plays DESC, MAX(played_unix) DESC LIMIT 20`)
	if err != nil {
		return history, err
	}
	defer rows.Close()
	for rows.Next() {
		var top TrackPlays
		if err := rows.Scan(&top.TrackID, &top.Plays); err != nil {
			return history, err
		}
		history.Top = append(history.Top, top)
	}
	return history, rows.Err()
}

// TrackIDByPath finds the catalog entry of a file.
func (s *Store) TrackIDByPath(ctx context.Context, path string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM tracks WHERE path=?`, path).Scan(&id)
	return id, err
}
