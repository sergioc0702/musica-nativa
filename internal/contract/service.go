// Package contract is the in-process boundary between the native UI and the
// backend. It owns the application protocol, never a database, player or window.
package contract

import (
	"context"
	"image"

	"musica-nativa/internal/domain/library"
	"musica-nativa/internal/domain/lyrics"
	"musica-nativa/internal/domain/playback"
	"musica-nativa/internal/domain/themes"
)

// OpenSession runs off the UI thread. Its caller owns the returned session.
type OpenSession func() (Session, error)

type Session interface {
	Service
	Start(context.Context, Events) error
	Close() error
}

// Events can be called by background workers. Receivers must not block on a frame.
type Events interface {
	ScanChanged(ScanProgress)
	HistoryChanged(library.ListeningHistory)
	PlaybackChanged()
	DevicesChanged()
}

// Service is the set of operations available to the UI after startup.
type Service interface {
	Catalog
	Player
	Queue
	LyricEditor
	Appearance
}

type Catalog interface {
	AppState() (AppState, error)
	ListeningHistory() (library.ListeningHistory, error)
	Artwork(ctx context.Context, id string) (library.Artwork, error)
	RefreshLibrary() bool
	AddFolders(paths []string) ([]string, error)
	RemoveMusicFolder(path string) error
	ToggleFavorite(id string) error
	GetPlaylistTracks(id string) ([]library.Track, error)
	CreatePlaylist(name string) (library.Playlist, error)
	DeletePlaylist(id string) error
	AddTrackToPlaylist(playlistID, trackID string) error
	RemoveTrackFromPlaylist(playlistID, trackID string) error
}

type Player interface {
	Playback() playback.State
	PlayTrack(id string) error
	TogglePlayback() playback.State
	NextTrack() error
	PreviousTrack() error
	ResumeListening() error
	SeekTo(positionMs int64) playback.State
	SetVolume(value int) playback.State
	SetAudioOptions(mode, deviceID string) playback.State
	SetEqualizer(enabled bool, bands []float64) playback.State
	SetEqualizerBand(index int, gain float64) error
	ToggleEqualizer()
	ResetEqualizer()
}

type Queue interface {
	PlaySelection(rows []library.Track, selected int) error
	PlayMix(rows []library.Track, shuffle bool) error
	AddToQueue(id string) error
	PlayMode() playback.Mode
	ToggleShuffle()
	CycleRepeat() error
	EditQueue(expected []string, row int, action string) error
	PlayQueueSnapshot(expected []string, index int, id string) error
	QueueViewState() (shuffle bool, at, total int)
	QueueSnapshotChanged(known []string, force bool) ([]string, bool)
}

type LyricEditor interface {
	LocalLyrics(id string) (lyrics.Document, error)
	SaveLyrics(id, text string) (lyrics.Document, error)
	SearchLyricsAgain(id string) (lyrics.Document, error)
	ExportLyrics(path, text string) error
	LyricsOnline() bool
	SetLyricsOnline(enabled bool)
	StartLyricsBatch() (LyricsBatchProgress, error)
	LyricsBatchStatus() LyricsBatchProgress
	CancelLyricsBatch() LyricsBatchProgress
}

type Appearance interface {
	ApplyTheme(id string) error
	ApplyDesign(design string) error
	DeleteTheme(id string) (ThemeDeleteResult, error)
	SetAnimationsDisabled(disabled bool) error
	PreviewBackground(path string) (image.Image, error)
	SaveThemeDraft(theme themes.Theme, path string) (themes.Theme, error)
}
