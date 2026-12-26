package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Each design remembers its own palette. The active palette remains the single
// source of truth for the existing app and older profile readers.
func themePaletteKey(design string) string {
	if design == "" {
		design = "standard"
	}
	return "themePalette:" + design
}
func themeDefaultPalette(design string) string {
	if design == "" {
		return auroraDesktopThemeID
	}
	for _, t := range builtInThemes() {
		if t.Design == design {
			return t.ID
		}
	}
	return ""
}
func setThemePreference(ctx context.Context, tx *sql.Tx, key, value string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO preferences(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}
func (s *Store) applyTheme(ctx context.Context, id string) error {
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
		if err = setThemePreference(ctx, tx, themePaletteKey(oldDesign), oldID); err != nil {
			return err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err = setThemePreference(ctx, tx, "activeTheme", id); err != nil {
		return err
	}
	if err = setThemePreference(ctx, tx, themePaletteKey(design), id); err != nil {
		return err
	}
	return tx.Commit()
}
