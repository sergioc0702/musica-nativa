package catalog

import (
	"context"

	"musica-nativa/internal/domain/library"
)

// Artwork serves the asynchronous cover worker without exposing the database.
func (s *Catalog) Artwork(ctx context.Context, id string) (library.Artwork, error) {
	return s.store.Artwork(ctx, id)
}
