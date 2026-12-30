package storage

import (
	"context"

	"musica-nativa/internal/domain/library"
)

const removeUnusedArtworkSQL = `DELETE FROM artwork
		WHERE id NOT IN (SELECT cover_id FROM tracks WHERE cover_id<>'')
		AND id NOT IN (SELECT background_image_id FROM themes WHERE background_image_id<>'')`

const insertArtworkSQL = `INSERT OR IGNORE INTO artwork(id,mime,data) VALUES(?,?,?)`

// SaveArtwork guarda una imagen una sola vez; repetir el mismo ID no la reemplaza.
func (s *Store) SaveArtwork(ctx context.Context, art library.Artwork) error {
	_, err := s.db.ExecContext(ctx, insertArtworkSQL, art.ID, art.MIME, art.Data)
	return err
}

// Artwork devuelve una imagen guardada o sql.ErrNoRows si no existe.
func (s *Store) Artwork(ctx context.Context, id string) (library.Artwork, error) {
	art := library.Artwork{ID: id}
	err := s.db.QueryRowContext(ctx, `SELECT mime,data FROM artwork WHERE id=?`, id).Scan(&art.MIME, &art.Data)
	return art, err
}

// RemoveUnusedArtwork elimina imágenes que no estén referenciadas por canciones ni temas.
func (s *Store) RemoveUnusedArtwork(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, removeUnusedArtworkSQL)
	return err
}
