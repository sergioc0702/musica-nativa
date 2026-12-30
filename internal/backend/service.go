// Package backend composes services and owns the lifetime of a profile.
package backend

import (
	"context"

	"musica-nativa/internal/backend/appearance"
	"musica-nativa/internal/backend/audio"
	"musica-nativa/internal/backend/catalog"
	"musica-nativa/internal/backend/lyrics"
	"musica-nativa/internal/backend/playback"
	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/contract"
)

// LibraryService composes the features used by a single open profile.
type LibraryService struct {
	*catalog.Catalog
	*playback.Player
	*lyrics.Editor
	*appearance.Appearance
	store  *storage.Store
	device *audio.AudioPlayer
}

func NewLibraryService(store *storage.Store, device *audio.AudioPlayer) *LibraryService {
	player := playback.New(store, device)
	return &LibraryService{
		Catalog:    catalog.New(store, player.Retain),
		Player:     player,
		Editor:     lyrics.New(store),
		Appearance: appearance.New(store),
		store:      store,
		device:     device,
	}
}

func (s *LibraryService) Start(ctx context.Context, events contract.Events) error {
	if err := s.Catalog.Start(ctx, events); err != nil {
		return err
	}
	s.Player.Start(ctx, events)
	return nil
}

func (s *LibraryService) Close() error {
	s.Editor.Stop()
	s.Player.Stop()
	s.Catalog.Stop()
	s.device.Close()
	return s.store.Close()
}

func (s *LibraryService) AppState() (contract.AppState, error) {
	ctx := context.Background()
	tracks, err := s.store.Tracks(ctx, "")
	if err != nil {
		return contract.AppState{}, err
	}
	folders, err := s.store.Folders(ctx)
	if err != nil {
		return contract.AppState{}, err
	}
	playlists, err := s.store.Playlists(ctx)
	if err != nil {
		return contract.AppState{}, err
	}
	themes, err := s.store.Themes(ctx)
	if err != nil {
		return contract.AppState{}, err
	}
	activeTheme, _ := s.store.Preference(ctx, "activeTheme", "nocturno")
	animationsDisabled, _ := s.store.Preference(ctx, "animationsDisabled", "false")
	return contract.AppState{
		Version:            contract.Version(),
		Tracks:             tracks,
		Folders:            folders,
		Playlists:          playlists,
		Themes:             themes,
		OutputDevices:      s.device.Devices(),
		ActiveTheme:        activeTheme,
		AnimationsDisabled: animationsDisabled == "true",
		Playback:           s.device.State(),
		Scanning:           s.Catalog.Scanning(),
	}, nil
}
