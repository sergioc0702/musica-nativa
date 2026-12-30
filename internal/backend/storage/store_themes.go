package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"musica-nativa/internal/domain/artwork"
	"musica-nativa/internal/domain/library"
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/catalog"
)

type Theme = themes.Theme

func builtInThemes() []Theme { return catalog.BuiltIn() }

// saveBuiltInTheme writes an included theme, refreshing the colors stored by
// earlier versions of the app.
func (s *Store) saveBuiltInTheme(ctx context.Context, theme Theme) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO themes(id,name,background,accent,surface,text_color,muted,background_image,built_in,design)
		VALUES(?,?,?,?,?,?,?,'',1,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,background=excluded.background,
		accent=excluded.accent,surface=excluded.surface,text_color=excluded.text_color,muted=excluded.muted,design=excluded.design
		WHERE themes.built_in=1`, theme.ID, theme.Name, theme.Background, theme.Accent, theme.Surface, theme.Text, theme.Muted, theme.Design)
	return err
}

// SaveTheme creates or updates a listener theme and returns it as stored. A new
// theme gets its own identifier, so two themes may share a name.
func (s *Store) SaveTheme(ctx context.Context, theme Theme) (Theme, error) {
	theme.Name = strings.TrimSpace(theme.Name)
	if theme.Name == "" {
		return Theme{}, fmt.Errorf("el tema necesita un nombre")
	}
	if theme.ID == "" {
		theme.ID = "tema-" + uuid.NewString()
	}
	var newImage *library.Artwork
	imageID := ""
	switch image := strings.TrimSpace(theme.BackgroundImage); {
	case image == "":
	case strings.HasPrefix(image, "data:"):
		art, err := artwork.FromDataURL(image)
		if err != nil {
			return Theme{}, err
		}
		newImage, imageID = &art, art.ID
	case strings.HasPrefix(image, artwork.PathPrefix):
		imageID = strings.TrimPrefix(image, artwork.PathPrefix)
	default:
		return Theme{}, fmt.Errorf("la imagen de fondo no es válida")
	}

	// One transaction, so the unused-artwork cleanup never sees the picture
	// without the theme that uses it.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Theme{}, err
	}
	defer tx.Rollback()
	var builtIn int
	err = tx.QueryRowContext(ctx, `SELECT built_in FROM themes WHERE id=?`, theme.ID).Scan(&builtIn)
	if err != nil && err != sql.ErrNoRows {
		return Theme{}, err
	}
	if builtIn == 1 {
		return Theme{}, fmt.Errorf("los temas incluidos no se pueden sobrescribir")
	}
	if newImage != nil {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO artwork(id,mime,data) VALUES(?,?,?)`, newImage.ID, newImage.MIME, newImage.Data); err != nil {
			return Theme{}, err
		}
	} else if imageID != "" {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM artwork WHERE id=?`, imageID).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				return Theme{}, fmt.Errorf("la imagen de fondo ya no está disponible; elige otra")
			}
			return Theme{}, err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO themes(id,name,background,accent,surface,text_color,muted,background_image,background_image_id,built_in,design)
		VALUES(?,?,?,?,?,?,?,'',?,0,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,background=excluded.background,
		accent=excluded.accent,surface=excluded.surface,text_color=excluded.text_color,muted=excluded.muted,
		background_image='',background_image_id=excluded.background_image_id,design=excluded.design`, theme.ID, theme.Name, theme.Background,
		theme.Accent, theme.Surface, theme.Text, theme.Muted, imageID, theme.Design)
	if err != nil {
		return Theme{}, err
	}
	if err := tx.Commit(); err != nil {
		return Theme{}, err
	}
	theme.BackgroundImage = artwork.URL(imageID)
	theme.BuiltIn = false
	return theme, nil
}

// DeleteTheme removes a listener theme. Included themes stay, and the active
// theme falls back to Nocturno when the deleted one was in use.
func (s *Store) DeleteTheme(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var builtIn int
	var design string
	err = tx.QueryRowContext(ctx, `SELECT built_in,design FROM themes WHERE id=?`, id).Scan(&builtIn, &design)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("no se encontró el tema")
	}
	if err != nil {
		return err
	}
	if builtIn == 1 {
		return fmt.Errorf("los temas incluidos no se pueden eliminar")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM themes WHERE id=?`, id); err != nil {
		return err
	}
	fallback := "nocturno"
	if design != "" && DefaultPalette(design) != "" {
		fallback = DefaultPalette(design)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE preferences SET value=? WHERE key IN ('activeTheme',?) AND value=?`, fallback, PaletteKey(design), id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM artwork
		WHERE id NOT IN (SELECT cover_id FROM tracks WHERE cover_id<>'')
		AND id NOT IN (SELECT background_image_id FROM themes WHERE background_image_id<>'')`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Themes(ctx context.Context) ([]Theme, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,background,accent,surface,text_color,muted,background_image_id,built_in,design FROM themes ORDER BY built_in DESC,name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Theme
	for rows.Next() {
		var theme Theme
		var imageID string
		var builtIn int
		if err := rows.Scan(&theme.ID, &theme.Name, &theme.Background, &theme.Accent, &theme.Surface, &theme.Text, &theme.Muted, &imageID, &builtIn, &theme.Design); err != nil {
			return nil, err
		}
		theme.BackgroundImage = artwork.URL(imageID)
		theme.BuiltIn = builtIn == 1
		result = append(result, theme)
	}
	return result, rows.Err()
}
