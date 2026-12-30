package ui

import (
	"gioui.org/widget"

	"musica-nativa/internal/domain/lyrics"
)

type LyricsState struct {
	TrackID         string
	Generation      uint64
	Data            Lyrics
	Editor          widget.Editor
	List            widget.List
	Results         chan LyricResult
	FloatResults    chan FloatLyricsResult
	Editing, Loaded bool
	Active          int
	Timing          TimingState
	Tools           LyricTools
}

type FloatLyricsResult struct {
	ID     string
	Lyrics Lyrics
	Err    error
}

type TimingState struct {
	ID                                       string
	Draft                                    lyrics.Draft
	Open, Word, ShowText, ExportOpen, Saving bool
	Row, WordIndex                           int
	Base, MarkInput, OffsetInput, ExportPath widget.Editor
	List                                     widget.List
}

type LyricResult struct {
	ID         string
	Generation uint64
	Lyrics     Lyrics
	Err        error
	Saved      bool
}

type LyricTools struct {
	Settings, Loaded, Online, Busy, Searching bool
	Back                                      string
	Results                                   chan LyricToolResult
}

type LyricToolResult struct {
	Preferences bool
	Online      bool
	Message     string
	Err         error
}

func (u *State) ApplyLyricToolResult(r LyricToolResult) {
	if r.Preferences {
		u.Lyrics.Tools.Loaded = true
		u.Lyrics.Tools.Online = r.Online
		u.Lyrics.Tools.Busy = false
	}
	if r.Err != nil {
		u.Message = r.Err.Error()
	} else if r.Message != "" {
		u.Message = r.Message
	}
}
