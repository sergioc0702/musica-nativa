package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"musica-nativa/internal/library"
	"strings"
)

type Theme struct {
	Design     string `json:"design,omitempty"`
	ID         string `json:"id"`
	Name       string `json:"name"`
	Background string `json:"background"`
	Accent     string `json:"accent"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Muted      string `json:"muted"`
	// BackgroundImage is an /artwork/ URL when read. When saving it may also be
	// a data: URL with a new picture, or empty to remove the picture.
	BackgroundImage string `json:"backgroundImage,omitempty"`
	BuiltIn         bool   `json:"builtIn"`
}

const auroraDesktopThemeID = "aurora-desktop"

func auroraDesktopTheme() Theme {
	return Theme{ID: auroraDesktopThemeID, Name: "Aurora escritorio", Background: "#151728", Surface: "#29233c", Text: "#f6efff", Muted: "#d0cde8", Accent: "#f4bfea", BuiltIn: true}
}

func builtInThemes() []Theme {
	return append([]Theme{
		{ID: "nocturno", Name: "Nocturno", Background: "#121214", Accent: "#ff7a59", Surface: "#1d1d21", Text: "#f4f4f6", Muted: "#a1a1aa", BuiltIn: true},
		{ID: "aurora", Name: "Aurora verde", Background: "#111413", Accent: "#7fd1a0", Surface: "#1b201d", Text: "#eef3ef", Muted: "#9aa79f", BuiltIn: true},
		{ID: "cobalto", Name: "Cobalto", Background: "#101218", Accent: "#7aa2ff", Surface: "#1a1d25", Text: "#f0f2f7", Muted: "#9aa1b2", BuiltIn: true},
		auroraDesktopTheme(),
	}, nativeDesignThemes()...)
}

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
		art, err := artworkFromDataURL(image)
		if err != nil {
			return Theme{}, err
		}
		newImage, imageID = &art, art.ID
	case strings.HasPrefix(image, artworkPathPrefix):
		imageID = strings.TrimPrefix(image, artworkPathPrefix)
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
	theme.BackgroundImage = artworkURL(imageID)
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
	if design != "" && themeDefaultPalette(design) != "" {
		fallback = themeDefaultPalette(design)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE preferences SET value=? WHERE key IN ('activeTheme',?) AND value=?`, fallback, themePaletteKey(design), id); err != nil {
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
		theme.BackgroundImage = artworkURL(imageID)
		theme.BuiltIn = builtIn == 1
		result = append(result, theme)
	}
	return result, rows.Err()
}
