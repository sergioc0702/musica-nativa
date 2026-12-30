// Package themeimage validates and decodes local backgrounds selected by the user.
package themeimage

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"

	"musica-nativa/internal/domain/artwork"
)

const maxBytes = 8 * 1024 * 1024

// Only decode user-selected local files; the same byte and pixel bounds apply
// regardless of their extension. The background worker stores the original
// validated data using the existing deduplicating artwork table.
func Read(path string) ([]byte, string, image.Image, error) {
	path = strings.Trim(strings.TrimSpace(path), `"`)
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) {
		return nil, "", nil, fmt.Errorf("pega una ruta absoluta a una imagen local")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", nil, err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		return nil, "", nil, err
	}
	if !stat.Mode().IsRegular() || stat.Size() > maxBytes {
		return nil, "", nil, fmt.Errorf("la imagen debe ser un archivo de hasta 8 MB")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, "", nil, err
	}
	if len(data) > maxBytes {
		return nil, "", nil, fmt.Errorf("la imagen supera 8 MB")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") {
		return nil, "", nil, fmt.Errorf("elige una imagen JPG, PNG o WebP válida")
	}
	if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width) > artwork.MaxThumbnailPixels/int64(cfg.Height) {
		return nil, "", nil, fmt.Errorf("la imagen supera 16 millones de píxeles")
	}
	// Fully decode before persistence, rejecting broken/truncated images.
	im, format2, err := image.Decode(bytes.NewReader(data))
	if err != nil || format2 != format {
		return nil, "", nil, fmt.Errorf("la imagen no se pudo decodificar")
	}
	return data, format, im, nil
}
