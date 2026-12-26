package core

import "musica-nativa/internal/core/artwork"

// Artwork references are persisted as compact IDs/paths; keep them stable
// for existing libraries and theme backgrounds.
const artworkPathPrefix = artwork.PathPrefix
const maxArtworkThumbnailPixels = 16_000_000

func artworkURL(id string) string { return artwork.URL(id) }
