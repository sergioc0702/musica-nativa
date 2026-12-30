// Package artwork validates image data and defines the shared artwork URL format.
package artwork

import (
	"encoding/base64"
	"fmt"
	"strings"

	"musica-nativa/internal/domain/library"
)

const PathPrefix = "/artwork/"

func URL(id string) string {
	if id == "" {
		return ""
	}
	return PathPrefix + id
}

// FromDataURL decodes a picture chosen in the interface.
func FromDataURL(value string) (library.Artwork, error) {
	header, payload, ok := strings.Cut(strings.TrimPrefix(value, "data:"), ",")
	if !ok || !strings.HasSuffix(header, ";base64") {
		return library.Artwork{}, fmt.Errorf("la imagen de fondo no es válida")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return library.Artwork{}, fmt.Errorf("la imagen de fondo no es válida")
	}
	art, ok := library.NewArtwork(data)
	if !ok {
		return library.Artwork{}, fmt.Errorf("la imagen de fondo debe ser JPG, PNG o WebP de hasta 10 MB")
	}
	return art, nil
}

// MaxThumbnailPixels bounds decoded background and cover memory.
const MaxThumbnailPixels = 16_000_000
