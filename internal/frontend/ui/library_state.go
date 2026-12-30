package ui

import (
	"gioui.org/widget"

	"musica-nativa/internal/domain/collection"
)

type HomeState struct {
	History ListeningHistory
	Data    *collection.Overview
	Dirty   bool
	Day     string
	Seed    int
	List    widget.List
}

type PlaylistState struct {
	ID, PendingTrack string
	Rows             []Song
	Generation       uint64
	Name             widget.Editor
	List             widget.List
	Results          chan PlaylistViewResult
	ConfirmDelete    bool
}

type PlaylistViewResult struct {
	ID         string
	Generation uint64
	Rows       []Song
	Err        error
}

type RelatedCache struct {
	ID        string
	Selection collection.Selection
}
