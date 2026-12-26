package core

import (
	"context"
	"musica-nativa/internal/core/storage"
	"musica-nativa/internal/themes"
	"musica-nativa/internal/themes/catalog"
	"musica-nativa/internal/themes/standard"
)

type Store struct{ *storage.Store }

func OpenStore(path string) (*Store, error) {
	s, e := storage.OpenStore(path)
	if e != nil {
		return nil, e
	}
	return &Store{s}, nil
}

type Playlist storage.Playlist
type storedLyrics = storage.StoredLyric

// Theme remains a named core type for the legacy binding contract.
type Theme themes.Theme

const auroraDesktopThemeID = standard.DefaultID

func auroraDesktopTheme() Theme { return Theme(standard.Default()) }
func coreThemes(palettes []themes.Theme) []Theme {
	out := make([]Theme, len(palettes))
	for i, t := range palettes {
		out[i] = Theme(t)
	}
	return out
}
func builtInThemes() []Theme { return coreThemes(catalog.BuiltIn()) }

func (s *Store) CreatePlaylist(ctx context.Context, name string) (Playlist, error) {
	p, e := s.Store.CreatePlaylist(ctx, name)
	return Playlist(p), e
}
func (s *Store) Playlists(ctx context.Context) ([]Playlist, error) {
	p, e := s.Store.Playlists(ctx)
	if p == nil {
		return nil, e
	}
	out := make([]Playlist, len(p))
	for i, v := range p {
		out[i] = Playlist(v)
	}
	return out, e
}
func (s *Store) SaveTheme(ctx context.Context, t Theme) (Theme, error) {
	v, e := s.Store.SaveTheme(ctx, themes.Theme(t))
	return Theme(v), e
}
func (s *Store) Themes(ctx context.Context) ([]Theme, error) {
	v, e := s.Store.Themes(ctx)
	if v == nil {
		return nil, e
	}
	return coreThemes(v), e
}
func (s *Store) ListeningHistory(ctx context.Context) (ListeningHistory, error) {
	v, e := s.Store.ListeningHistory(ctx)
	out := ListeningHistory{Recent: v.Recent, LastPlayed: v.LastPlayed}
	if v.Top != nil {
		out.Top = make([]TrackPlays, len(v.Top))
		for i, p := range v.Top {
			out.Top[i] = TrackPlays(p)
		}
	}
	if v.Resume != nil {
		p := ResumePoint(*v.Resume)
		out.Resume = &p
	}
	return out, e
}
func (s *Store) applyTheme(ctx context.Context, id string) error { return s.Store.ApplyTheme(ctx, id) }
func themePaletteKey(design string) string                       { return storage.PaletteKey(design) }
func themeDefaultPalette(design string) string                   { return storage.DefaultPalette(design) }
func (s *Store) saveBatchLyrics(ctx context.Context, trackID string, before storedLyrics, hadBefore bool, next storedLyrics) (bool, error) {
	return s.Store.SaveBatchLyrics(ctx, trackID, before, hadBefore, next)
}
