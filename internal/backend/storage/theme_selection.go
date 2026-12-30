package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"musica-nativa/internal/domain/themes/family"
	"musica-nativa/internal/domain/themes/standard"
)

// Each design remembers its own palette. The active palette remains the single
// source of truth for the existing app and older profile readers.
func PaletteKey(design string) string {
	if design == designfamily.Standard {
		design = "standard"
	}
	return "themePalette:" + design
}

func DefaultPalette(design string) string {
	if design == designfamily.Standard {
		return standard.DefaultID
	}
	for _, t := range builtInThemes() {
		if t.Design == design {
			return t.ID
		}
	}
	return ""
}

func setThemePreference(ctx context.Context, tx *sql.Tx, key, value string) error {
	_, err := tx.ExecContext(ctx, setPreferenceSQL, key, value)
	return err
}

func (s *Store) ApplyTheme(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var design string
	if err = tx.QueryRowContext(ctx, `SELECT design FROM themes WHERE id=?`, id).Scan(&design); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("no se encontró la paleta")
		}
		return err
	}
	// Remember even a palette selected before family-aware preferences existed.
	var oldID, oldDesign string
	err = tx.QueryRowContext(ctx, `SELECT t.id,t.design FROM themes t JOIN preferences p ON p.key='activeTheme' AND p.value=t.id`).Scan(&oldID, &oldDesign)
	if err == nil {
		if err = setThemePreference(ctx, tx, PaletteKey(oldDesign), oldID); err != nil {
			return err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err = setThemePreference(ctx, tx, "activeTheme", id); err != nil {
		return err
	}
	if err = setThemePreference(ctx, tx, PaletteKey(design), id); err != nil {
		return err
	}
	return tx.Commit()
}
