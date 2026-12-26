//go:build !wails

package gioapp

import (
	"time"

	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	visualid "musica-nativa/internal/themes/identity"
)

// ui reúne el estado que usa la ventana para dibujar cada cuadro.
type ui struct {
	// Ventana, navegación y comunicación
	*bridge
	shell                                   nativeShell
	redrawAfterClick                        bool // Un clic durante el dibujo requiere otro cuadro.
	windowChrome                            nativeWindowChrome
	windowActive                            bool
	page, query, msg                        string
	buttons                                 map[string]*widget.Clickable
	usedButtons                             map[string]struct{}
	bench                                   chan string
	nativeUpdateReady, nativeUpdateReported bool
	updateConfirmVersion                    string

	// Biblioteca, búsqueda y filas visibles
	library             AppState
	libraryLoaded       bool
	folderRemove        string
	scanProgress        ScanProgress
	all, rows, queue    []song
	byID                map[string]song
	list                widget.List
	search              widget.Editor
	selected, col       int
	desc                bool
	librarySortExplicit bool
	trackSummary        nativeTrackSummary
	extraList           widget.List

	// Inicio, historial y agrupaciones
	history             ListeningHistory
	homeData            *nativeHomeOverview
	homeDirty           bool
	homeDay             string
	homeSeed            int
	homeList            widget.List
	groupKey, groupName string
	groupAlbum          bool
	groups              []nativeGroup
	groupList           widget.List
	groupCover          song

	// Reproductor, cola y ecualizador
	currentTrack        song
	currentPath         string
	lastPath            string
	queueIDs            []string
	currentQueueIndex   int
	queueDirty          bool
	nowPlayingMenuTrack string
	related             nativeRelatedCache
	seek, volume        widget.Float
	seekPending         bool
	lastNonzeroVolume   int
	eqSliders           [10]widget.Float

	// Carátulas
	cache      map[coverKey]paint.ImageOp
	coverTints map[coverKey]ink
	pending    map[coverKey]bool
	fifo       []coverKey

	// Listas de reproducción y ajustes
	playlistID, playlistPendingTrack string
	playlistRows                     []song
	playlistGeneration               uint64
	playlistName                     widget.Editor
	playlistList, settingsList       widget.List
	playlistResults                  chan playlistViewResult
	confirmPlaylistDelete            bool

	// Letras y sincronización
	lyricTrackID       string
	lyricGeneration    uint64
	lyricData          Lyrics
	lyricEditor        widget.Editor
	lyricList          widget.List
	lyricResults       chan nativeLyricResult
	floatLyricsResults chan floatLyricsResult
	lyricEditing       bool
	lyricLoaded        bool
	lyricActive        int
	timing             nativeTimingState
	lyricTools         nativeLyricTools

	// Tema, tipografía y movimiento
	th                     *material.Theme
	identity               *visualid.Identity
	titleFitCache          [2]nativeTitleFitEntry
	themeUI                nativeThemeUI
	animationSystemReduced bool
	auroraChrome           bool
	brutalistaChrome       bool
	brutalistaMotionKey    string
	brutalistaMotionStart  time.Time
	terminalChrome         bool
	terminalMotion         nativeTerminalMotion
	terminalConsole        nativeTerminalConsole
	mixtapeChrome          bool
	mixtapeSkin            nativeMixtapeSkin
	mixtapePhase           float64
	vaporwaveChrome        bool
	vaporwaveSkin          nativeVaporwaveSkin
	vaporwavePhase         float64
	vaporwaveBackdrop      nativeVaporwaveBackdrop
}
