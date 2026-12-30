// Package appearance stores themes and validates background images.
package appearance

import (
	"context"
	"fmt"

	"musica-nativa/internal/backend/storage"
)

// Appearance manages persistent themes and per-design preferences.
type Appearance struct{ store *storage.Store }

func New(store *storage.Store) *Appearance { return &Appearance{store: store} }

func (s *Appearance) DeleteTheme(themeID string) error {
	return s.store.DeleteTheme(context.Background(), themeID)
}

func (s *Appearance) ApplyTheme(themeID string) error {
	return s.store.ApplyTheme(context.Background(), themeID)
}

func (s *Appearance) SetAnimationsDisabled(disabled bool) error {
	value := "false"
	if disabled {
		value = "true"
	}
	return s.store.SetPreference(context.Background(), "animationsDisabled", value)
}

// Select a design without exposing other designs' palettes. If the user has
// selected a palette before, restore it; a deleted palette falls back safely.
func (s *Appearance) ApplyDesign(design string) error {
	ctx := context.Background()
	themes, err := s.store.Themes(ctx)
	if err != nil {
		return err
	}
	fallback := storage.DefaultPalette(design)
	if fallback == "" {
		return fmt.Errorf("diseño no disponible")
	}
	active, _ := s.store.Preference(ctx, "activeTheme", "")
	preferred, _ := s.store.Preference(ctx, storage.PaletteKey(design), "")
	for _, id := range []string{active, preferred, fallback} {
		for _, t := range themes {
			if id == t.ID && t.Design == design {
				return s.store.ApplyTheme(ctx, id)
			}
		}
	}
	return fmt.Errorf("el diseño no tiene una paleta disponible")
}
