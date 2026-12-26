package core

import (
	"context"
)

// ThemeSaveResult is the theme as saved and the updated list of themes.
type ThemeSaveResult struct {
	Theme  Theme   `json:"theme"`
	Themes []Theme `json:"themes"`
}

// ThemeDeleteResult is the list of themes left and the theme now active.
type ThemeDeleteResult struct {
	Themes      []Theme `json:"themes"`
	ActiveTheme string  `json:"activeTheme"`
}

func (s *LibraryService) SaveTheme(theme Theme) (ThemeSaveResult, error) {
	saved, err := s.store.SaveTheme(context.Background(), theme)
	if err != nil {
		return ThemeSaveResult{}, err
	}
	themes, err := s.store.Themes(context.Background())
	if err != nil {
		return ThemeSaveResult{}, err
	}
	return ThemeSaveResult{Theme: saved, Themes: themes}, nil
}

func (s *LibraryService) DeleteTheme(themeID string) (ThemeDeleteResult, error) {
	ctx := context.Background()
	if err := s.store.DeleteTheme(ctx, themeID); err != nil {
		return ThemeDeleteResult{}, err
	}
	themes, err := s.store.Themes(ctx)
	if err != nil {
		return ThemeDeleteResult{}, err
	}
	activeTheme, err := s.store.Preference(ctx, "activeTheme", "nocturno")
	if err != nil {
		return ThemeDeleteResult{}, err
	}
	return ThemeDeleteResult{Themes: themes, ActiveTheme: activeTheme}, nil
}

func (s *LibraryService) ApplyTheme(themeID string) error {
	return s.store.applyTheme(context.Background(), themeID)
}
