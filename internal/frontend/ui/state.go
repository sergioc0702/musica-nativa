// Package ui shares window state and drawing primitives across desktop views.
package ui

import (
	"time"

	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/platform"
	"musica-nativa/internal/frontend/session"
	visualid "musica-nativa/internal/frontend/themes/identity"
	"musica-nativa/internal/frontend/updates"
)

// State reúne el estado que usa la ventana para dibujar cada cuadro.
type State struct {
	// Ventana, navegación y comunicación
	*session.Bridge
	Shell                       Shell
	RedrawAfterClick            bool // Un clic durante el dibujo requiere otro cuadro.
	WindowChrome                platform.WindowChrome
	WindowActive                bool
	Page, Query, Message        string
	Buttons                     map[string]*widget.Clickable
	UsedButtons                 map[string]struct{}
	Bench                       chan string
	UpdateReady, UpdateReported bool
	UpdateState                 updates.Session
	UpdateConfirmVersion        string

	// Biblioteca, búsqueda y filas visibles
	Library             AppState
	LibraryLoaded       bool
	FolderRemove        string
	ScanProgress        ScanProgress
	All, Rows, Queue    []Song
	ByID                map[string]Song
	List                widget.List
	Search              widget.Editor
	Selected, Column    int
	Descending          bool
	LibrarySortExplicit bool
	TrackSummary        collection.Summary
	ExtraList           widget.List

	// Inicio, historial y agrupaciones
	Home                HomeState
	GroupKey, GroupName string
	GroupAlbum          bool
	Groups              []collection.Group
	GroupList           widget.List
	GroupCover          Song

	// Reproductor, cola y ecualizador
	CurrentTrack        Song
	CurrentPath         string
	LastPath            string
	QueueIDs            []string
	CurrentQueueIndex   int
	QueueDirty          bool
	NowPlayingMenuTrack string
	Related             RelatedCache
	Seek, Volume        widget.Float
	SeekPending         bool
	LastNonzeroVolume   int
	EQSliders           [10]widget.Float

	// Carátulas
	Cache      map[session.CoverKey]paint.ImageOp
	CoverTints map[session.CoverKey]Ink
	Pending    map[session.CoverKey]bool
	fifo       []session.CoverKey

	// Listas de reproducción y ajustes
	Playlists    PlaylistState
	SettingsList widget.List
	Lyrics       LyricsState

	// Tema, tipografía y movimiento
	Material               *material.Theme
	identity               *visualid.Identity
	titleFitCache          [2]nativeTitleFitEntry
	ThemeUI                ThemeEditor
	AnimationSystemReduced bool
	AuroraChrome           bool
	BrutalistaChrome       bool
	BrutalistaMotionKey    string
	BrutalistaMotionStart  time.Time
	TerminalChrome         bool
	TerminalMotion         TerminalMotion
	TerminalConsole        TerminalConsole
	MixtapeChrome          bool
	MixtapeSkin            palette.MixtapeSkin
	MixtapePhase           float64
	VaporwaveChrome        bool
	VaporwaveSkin          palette.VaporwaveSkin
	VaporwavePhase         float64
	VaporwaveBackdrop      VaporwaveBackdrop
}
