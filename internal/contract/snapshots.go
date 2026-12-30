package contract

import (
	"musica-nativa/internal/domain/library"
	"musica-nativa/internal/domain/playback"
	"musica-nativa/internal/domain/themes"
)

type AppState struct {
	Version            string             `json:"version"`
	Tracks             []library.Track    `json:"tracks"`
	Folders            []string           `json:"folders"`
	Playlists          []library.Playlist `json:"playlists"`
	Themes             []themes.Theme     `json:"themes"`
	OutputDevices      []playback.Device  `json:"outputDevices"`
	ActiveTheme        string             `json:"activeTheme"`
	AnimationsDisabled bool               `json:"animationsDisabled"`
	Playback           playback.State     `json:"playback"`
	Scanning           bool               `json:"scanning"`
}

type ScanProgress struct {
	Phase      string   `json:"phase"`
	Discovered int      `json:"discovered"`
	Total      int      `json:"total"`
	Message    string   `json:"message"`
	Issues     []string `json:"issues,omitempty"`
}

type LyricsBatchProgress struct {
	Phase     string `json:"phase"`
	Total     int    `json:"total"`
	Processed int    `json:"processed"`
	Synced    int    `json:"synced"`
	Kept      int    `json:"kept"`
	Pending   int    `json:"pending"`
	Errors    int    `json:"errors"`
	Message   string `json:"message,omitempty"`
}

// ThemeSaveResult is the theme as saved and the updated list of themes.
type ThemeSaveResult struct {
	Theme  themes.Theme   `json:"theme"`
	Themes []themes.Theme `json:"themes"`
}

// ThemeDeleteResult is the list of themes left and the theme now active.
type ThemeDeleteResult struct {
	Themes      []themes.Theme `json:"themes"`
	ActiveTheme string         `json:"activeTheme"`
}
