//go:build !wails

package core

import (
	"context"
	"fmt"
	"musica-nativa/internal/core/audio"
	"musica-nativa/internal/themes/standard"
)

// Gio's service boundary. UI code never touches service locks, queue internals,
// the audio device or the network client directly.
func (s *LibraryService) NativeStart(ctx context.Context, emit func(string, any)) error {
	s.emit = emit
	return s.startup(ctx)
}
func (s *LibraryService) NativePlayback() PlaybackState          { return s.player.State() }
func (s *LibraryService) NativeLyrics(id string) (Lyrics, error) { return s.lyricsForTrack(id, false) }
func (s *LibraryService) NativeAddFolders(paths []string) ([]string, error) {
	return s.addFolders(paths)
}

type desktopHost struct{ emit func(string, any) }

// Shared media invariants used by the Gio presentation.
const NativeMaxArtworkPixels = maxArtworkThumbnailPixels
const NativeArtworkPrefix = artworkPathPrefix
const NativeMaxExportedLyricsBytes = maxExportedLyricsBytes
const NativeAuroraThemeID = auroraDesktopThemeID
const NativeUpdateRepository = updateRepository

func NativeVersion() string                             { return appVersion }
func NativeBuiltInThemes() []Theme                      { return builtInThemes() }
func NativeAuroraTheme() Theme                          { return auroraDesktopTheme() }
func NativeArtworkURL(id string) string                 { return artworkURL(id) }
func NativeParseLyrics(text string) ([]LyricLine, bool) { return parseLyrics(text) }
func NativeLyricsFrom(source, text string, instrumental bool) Lyrics {
	return lyricsFrom(source, text, instrumental)
}
func NativeValidateLyricsExport(text string) error    { return validateSyncedLyricsExport(text) }
func NativeWriteLyricsExport(path, text string) error { return writeSyncedLyricsFile(path, text) }
func NativeHasTimestamp(text string) bool             { return anyTimestamp.MatchString(text) }
func NativeLineTimestamp(text string) bool            { return lrcTimeTag.MatchString(text) }
func NativeWordTimestamp(text string) bool            { return lrcWordTag.MatchString(text) }
func NativeInfoLine(text string) bool                 { return lrcInfoTag.MatchString(text) }

// OutputOpener permits a different audio backend without initializing WASAPI.
type AudioOutput = audio.OutputDevice

func NewAudioPlayerWithOutput(open func(mode, deviceID string) (AudioOutput, error)) *AudioPlayer {
	return &AudioPlayer{audio.NewWithOutput(open)}
}

// NewLibraryServiceWithLyricsEndpoint enables deterministic offline integration
// tests and alternate authorized LRCLIB-compatible servers. Normal startup
// always uses NewLibraryService and the production endpoint.
func NewLibraryServiceWithLyricsEndpoint(store *Store, player *AudioPlayer, endpoint string) *LibraryService {
	s := NewLibraryService(store, player)
	s.lrclib = newLRCLIBClient(endpoint)
	return s
}
func (s *LibraryService) NativeSetAnimationsDisabled(disabled bool) error {
	value := "false"
	if disabled {
		value = "true"
	}
	return s.store.SetPreference(context.Background(), "animationsDisabled", value)
}

// Select a design without exposing other designs' palettes. If the user has
// selected a palette before, restore it; a deleted palette falls back safely.
func (s *LibraryService) NativeApplyDesign(design string) error {
	ctx := context.Background()
	themes, err := s.store.Themes(ctx)
	if err != nil {
		return err
	}
	fallback := themeDefaultPalette(design)
	if fallback == "" {
		return fmt.Errorf("diseño no disponible")
	}
	active, _ := s.store.Preference(ctx, "activeTheme", "")
	preferred, _ := s.store.Preference(ctx, themePaletteKey(design), "")
	for _, id := range []string{active, preferred, fallback} {
		for _, t := range themes {
			if id == t.ID && t.Design == design {
				return s.store.applyTheme(ctx, id)
			}
		}
	}
	return fmt.Errorf("el diseño no tiene una paleta disponible")
}

func NativeFallbackTheme() Theme { return Theme(standard.Nocturno()) }
