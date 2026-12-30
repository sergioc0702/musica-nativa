package appearance

import (
	"context"
	"encoding/base64"
	"image"
	"strings"

	"musica-nativa/internal/backend/themeimage"
	"musica-nativa/internal/domain/themes"
)

func (s *Appearance) PreviewBackground(path string) (image.Image, error) {
	_, _, img, err := themeimage.Read(path)
	return img, err
}

func (s *Appearance) SaveThemeDraft(t themes.Theme, path string) (themes.Theme, error) {
	t, err := themes.ValidateDraft(t)
	if err != nil {
		return themes.Theme{}, err
	}
	if strings.TrimSpace(path) != "" {
		data, format, _, err := themeimage.Read(path)
		if err != nil {
			return themes.Theme{}, err
		}
		t.BackgroundImage = "data:image/" + format + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	return s.store.SaveTheme(context.Background(), t)
}
