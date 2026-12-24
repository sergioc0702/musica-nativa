package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/nfnt/resize"
	"github.com/wailsapp/wails/v3/pkg/application"
	_ "golang.org/x/image/webp"
	"musica-nativa/internal/library"
)

// artworkPathPrefix is the WebView route for stored pictures: covers and theme
// backgrounds travel as short URLs instead of inline data.
const artworkPathPrefix = "/artwork/"
const artworkThumbnailPathPrefix = artworkPathPrefix + "thumb/"
const artworkThumbnailSize = 512
const maxArtworkThumbnailPixels = 16_000_000

// Serializing full decodes bounds temporary memory when many covers load together.
var artworkThumbnailMu sync.Mutex

func artworkURL(id string) string {
	if id == "" {
		return ""
	}
	return artworkPathPrefix + id
}

func artworkThumbnailURL(id string) string {
	if id == "" {
		return ""
	}
	return artworkThumbnailPathPrefix + id
}

func artworkThumbnail(art library.Artwork) ([]byte, string, error) {
	if art.MIME != "image/jpeg" && art.MIME != "image/png" && art.MIME != "image/webp" {
		return art.Data, art.MIME, nil
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(art.Data))
	if err != nil {
		// Keep the original route's pass-through behavior for unsupported image data.
		return art.Data, art.MIME, nil
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil, "", fmt.Errorf("la carátula tiene dimensiones no válidas")
	}
	if config.Width <= artworkThumbnailSize && config.Height <= artworkThumbnailSize {
		return art.Data, art.MIME, nil
	}
	if int64(config.Width)*int64(config.Height) > maxArtworkThumbnailPixels {
		return art.Data, art.MIME, nil
	}

	artworkThumbnailMu.Lock()
	defer artworkThumbnailMu.Unlock()

	source, decodedFormat, err := image.Decode(bytes.NewReader(art.Data))
	if err != nil {
		return art.Data, art.MIME, nil
	}
	if decodedFormat != format {
		return nil, "", fmt.Errorf("el formato de la carátula cambió al decodificarla")
	}
	thumbnail := resize.Thumbnail(artworkThumbnailSize, artworkThumbnailSize, source, resize.Lanczos3)
	var encoded bytes.Buffer
	switch format {
	case "jpeg":
		if err := jpeg.Encode(&encoded, thumbnail, &jpeg.Options{Quality: 86}); err != nil {
			return nil, "", fmt.Errorf("no se pudo codificar la miniatura JPEG: %w", err)
		}
		return encoded.Bytes(), "image/jpeg", nil
	case "png", "webp":
		if err := png.Encode(&encoded, thumbnail); err != nil {
			return nil, "", fmt.Errorf("no se pudo codificar la miniatura PNG: %w", err)
		}
		return encoded.Bytes(), "image/png", nil
	default:
		return art.Data, art.MIME, nil
	}
}

// artworkFromDataURL decodes a picture chosen in the interface.
func artworkFromDataURL(value string) (library.Artwork, error) {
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

// artworkMiddleware serves GET /artwork/{id} from the store and passes every
// other request to the app's assets.
func artworkMiddleware(store *Store) application.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, thumbnail := strings.CutPrefix(r.URL.Path, artworkThumbnailPathPrefix)
			if !thumbnail {
				var ok bool
				id, ok = strings.CutPrefix(r.URL.Path, artworkPathPrefix)
				if !ok {
					next.ServeHTTP(w, r)
					return
				}
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				w.Header().Set("Allow", "GET, HEAD")
				http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
				return
			}
			art, err := store.Artwork(r.Context(), id)
			if errors.Is(err, sql.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				http.Error(w, "no se pudo leer la imagen", http.StatusInternalServerError)
				return
			}
			data := art.Data
			mime := art.MIME
			if thumbnail {
				data, mime, err = artworkThumbnail(art)
				if err != nil {
					http.Error(w, "no se pudo crear la miniatura", http.StatusInternalServerError)
					return
				}
			}
			header := w.Header()
			header.Set("Content-Type", mime)
			// The id is derived from the bytes, so a URL never changes content.
			header.Set("Cache-Control", "public, max-age=31536000, immutable")
			header.Set("X-Content-Type-Options", "nosniff")
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
		})
	}
}
