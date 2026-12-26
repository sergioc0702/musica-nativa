package storage

import (
	"context"
	"musica-nativa/internal/library"
)

// SaveArtwork stores a picture once; saving the same picture again does nothing.
func (s *Store) SaveArtwork(ctx context.Context, art library.Artwork) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO artwork(id,mime,data) VALUES(?,?,?)`, art.ID, art.MIME, art.Data)
	return err
}

// Artwork returns a stored picture, or sql.ErrNoRows.
func (s *Store) Artwork(ctx context.Context, id string) (library.Artwork, error) {
	art := library.Artwork{ID: id}
	err := s.db.QueryRowContext(ctx, `SELECT mime,data FROM artwork WHERE id=?`, id).Scan(&art.MIME, &art.Data)
	return art, err
}

// RemoveUnusedArtwork deletes pictures that no track or theme references.
func (s *Store) RemoveUnusedArtwork(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM artwork
		WHERE id NOT IN (SELECT cover_id FROM tracks WHERE cover_id<>'')
		AND id NOT IN (SELECT background_image_id FROM themes WHERE background_image_id<>'')`)
	return err
}
