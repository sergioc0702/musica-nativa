//go:build !wails

package gioapp

import "musica-nativa/internal/core"

// Domain DTOs remain defined by the shared core. Aliases keep view signatures
// readable without creating duplicate models or translating each frame.
type (
	LibraryService      = core.LibraryService
	PlaybackState       = core.PlaybackState
	AudioDevice         = core.AudioDevice
	AppState            = core.AppState
	ScanProgress        = core.ScanProgress
	ListeningHistory    = core.ListeningHistory
	TrackPlays          = core.TrackPlays
	Theme               = core.Theme
	Playlist            = core.Playlist
	Lyrics              = core.Lyrics
	LyricLine           = core.LyricLine
	LyricWord           = core.LyricWord
	LyricsBatchProgress = core.LyricsBatchProgress
	PlayMode            = core.PlayMode
	Store               = core.Store
)

const (
	RepeatOff                 = core.RepeatOff
	RepeatAll                 = core.RepeatAll
	RepeatOne                 = core.RepeatOne
	maxArtworkThumbnailPixels = core.NativeMaxArtworkPixels
	artworkPathPrefix         = core.NativeArtworkPrefix
	maxExportedLyricsBytes    = core.NativeMaxExportedLyricsBytes
	auroraDesktopThemeID      = core.NativeAuroraThemeID
	updateRepository          = core.NativeUpdateRepository
)

var appVersion = core.NativeVersion()
