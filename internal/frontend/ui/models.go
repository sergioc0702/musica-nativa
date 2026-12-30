package ui

import (
	"musica-nativa/internal/contract"
	"musica-nativa/internal/domain/artwork"
	"musica-nativa/internal/domain/library"
	"musica-nativa/internal/domain/lyrics"
	"musica-nativa/internal/domain/playback"
	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/standard"
)

// Use the original immutable snapshot types, without copying a catalog per frame.
type (
	Service             = contract.Service
	AppState            = contract.AppState
	ScanProgress        = contract.ScanProgress
	LyricsBatchProgress = contract.LyricsBatchProgress
	PlaybackState       = playback.State
	AudioDevice         = playback.Device
	PlayMode            = playback.Mode
	ListeningHistory    = library.ListeningHistory
	TrackPlays          = library.TrackPlays
	Playlist            = library.Playlist
	Song                = library.Track
	Theme               = themes.Theme
	Lyrics              = lyrics.Document
	LyricLine           = lyrics.Line
	LyricWord           = lyrics.Word
)

const (
	RepeatOff                 = playback.RepeatOff
	RepeatAll                 = playback.RepeatAll
	RepeatOne                 = playback.RepeatOne
	MaxArtworkThumbnailPixels = artwork.MaxThumbnailPixels
	artworkPathPrefix         = artwork.PathPrefix
	AuroraDesktopThemeID      = standard.DefaultID
)

var AppVersion = contract.Version()
