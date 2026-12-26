//go:build gio

package gioapp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	visualid "musica-nativa/internal/themes/identity"
	"musica-nativa/internal/updater"
	"os"
	"time"
)

type ui struct {
	// Click handlers run during layout; request one follow-up frame after a hit.
	redrawAfterClick                        bool
	shell                                   nativeShell
	nowPlayingMenuTrack                     string
	related                                 nativeRelatedCache
	floatLyricsResults                      chan floatLyricsResult
	nativeUpdateReady, nativeUpdateReported bool
	updateConfirmVersion                    string
	*bridge
	th                               *material.Theme
	identity                         *visualid.Identity
	titleFitCache                    [2]nativeTitleFitEntry
	library                          AppState
	libraryLoaded                    bool
	folderRemove                     string
	extraList                        widget.List
	history                          ListeningHistory
	homeData                         *nativeHomeOverview
	homeDirty                        bool
	homeDay                          string
	homeSeed                         int
	homeList                         widget.List
	scanProgress                     ScanProgress
	all, rows, queue                 []song
	queueIDs                         []string
	currentTrack                     song
	currentPath                      string
	trackSummary                     nativeTrackSummary
	groupCover                       song
	librarySortExplicit              bool
	byID                             map[string]song
	list                             widget.List
	search                           widget.Editor
	seek, volume                     widget.Float
	buttons                          map[string]*widget.Clickable
	usedButtons                      map[string]struct{}
	cache                            map[coverKey]paint.ImageOp
	coverTints                       map[coverKey]ink
	lastNonzeroVolume                int
	seekPending                      bool
	pending                          map[coverKey]bool
	fifo                             []coverKey
	page, query, msg                 string
	selected, col                    int
	desc                             bool
	bench                            chan string
	lastPath                         string
	queueDirty                       bool
	playlistID, playlistPendingTrack string
	playlistRows                     []song
	playlistGeneration               uint64
	playlistName                     widget.Editor
	playlistList, settingsList       widget.List
	playlistResults                  chan playlistViewResult
	confirmPlaylistDelete            bool
	eqSliders                        [10]widget.Float
	lyricTrackID                     string
	lyricGeneration                  uint64
	lyricData                        Lyrics
	lyricEditor                      widget.Editor
	lyricList                        widget.List
	lyricResults                     chan nativeLyricResult
	lyricEditing                     bool
	lyricLoaded                      bool
	lyricActive                      int
	timing                           nativeTimingState
	lyricTools                       nativeLyricTools
	groupKey, groupName              string
	groupAlbum                       bool
	groups                           []nativeGroup
	groupList                        widget.List
	themeUI                          nativeThemeUI
	auroraChrome                     bool
	brutalistaChrome                 bool
	terminalChrome                   bool
	mixtapeChrome                    bool
	mixtapeSkin                      nativeMixtapeSkin
	mixtapePhase                     float64
	vaporwaveChrome                  bool
	vaporwaveSkin                    nativeVaporwaveSkin
	vaporwavePhase                   float64
	vaporwaveBackdrop                nativeVaporwaveBackdrop
	terminalMotion                   nativeTerminalMotion
	terminalConsole                  nativeTerminalConsole
	windowActive                     bool
	animationSystemReduced           bool
	currentQueueIndex                int
	brutalistaMotionKey              string
	brutalistaMotionStart            time.Time
	windowChrome                     nativeWindowChrome
}

func Run() {
	if len(os.Args) == 2 && os.Args[1] == "--icon-license" {
		fmt.Print(nativeIconLicense())
		return
	}
	if updater.RunHelper(os.Args[1:]) {
		return
	}
	lock, err := updater.LockProfile()
	if err != nil {
		updater.ProfileLockedMessage(err)
		return
	}
	defer updater.UnlockProfile(lock)
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Música Nativa · Gio"), app.Size(1280, 760), app.MinSize(900, 560), app.Maximized.Option())
		b := &bridge{Window: w, jobs: make(chan command, 64), images: make(chan coverKey, 32), results: make(chan cover, 32), refresh: make(chan bool, 1), states: make(chan AppState, 2), historyUpdates: make(chan ListeningHistory, 1), scanUpdates: make(chan ScanProgress, 1), errors: make(chan error, 4), stop: make(chan struct{}), done: make(chan struct{})}
		u := &ui{bridge: b, th: material.NewTheme(), page: "Inicio", buttons: map[string]*widget.Clickable{}, cache: map[coverKey]paint.ImageOp{}, pending: map[coverKey]bool{}, bench: make(chan string, 4), animationSystemReduced: nativeSystemReducedMotion(), currentQueueIndex: -1}
		u.applyNativeIdentity("")
		u.list.Axis = layout.Vertical
		u.playlistList.Axis = layout.Vertical
		u.settingsList.Axis = layout.Vertical
		u.playlistName.SingleLine = true
		u.playlistResults = make(chan playlistViewResult, 8)
		u.lyricResults = make(chan nativeLyricResult, 4)
		u.floatLyricsResults = make(chan floatLyricsResult, 4)
		u.lyricTools.results = make(chan nativeLyricToolResult, 4)
		u.lyricList.Axis = layout.Vertical
		u.groupList.Axis = layout.Vertical
		u.extraList.Axis = layout.Vertical
		u.lyricActive = -1
		u.search.SingleLine = true
		u.themeUI.init()
		probeEnabled := os.Getenv("MN_GIO_PROBE") == "1"
		benchmarkIsolate := probeEnabled && os.Getenv("MN_GIO_BENCH_ISOLATE_INPUT") == "1"
		if probeEnabled {
			go func() {
				s := bufio.NewScanner(os.Stdin)
				for s.Scan() {
					u.bench <- s.Text()
					w.Invalidate()
				}
			}()
		}
		go b.run()
		var ops op.Ops
		frames := 0
		for {
			switch e := w.Event().(type) {
			case app.ViewEvent:
				u.windowChrome.view(e, u.activeNativeTheme())
			case app.ConfigEvent:
				active := e.Config.Focused && e.Config.Mode != app.Minimized
				if active != u.windowActive {
					u.windowActive = active
					if active {
						w.Invalidate()
					}
				}
			case app.DestroyEvent:
				close(b.stop)
				<-b.done
				os.Exit(0)
			case app.FrameEvent:
				g := app.NewContext(&ops, e)
				u.drain()
				cmd := ""
				select {
				case cmd = <-u.bench:
					u.probe(cmd)
				default:
				}
				if benchmarkIsolate {
					g = g.Disabled() // do not let desktop mouse/keyboard change benchmark scenario
				} else {
					u.keys(g)
				}
				if u.usedButtons == nil {
					u.usedButtons = make(map[string]struct{})
				}
				clear(u.usedButtons)
				u.redrawAfterClick = false
				p := u.draw(g)
				for id := range u.buttons {
					if _, ok := u.usedButtons[id]; !ok {
						delete(u.buttons, id)
					}
				}
				e.Frame(g.Ops)
				if u.redrawAfterClick {
					w.Invalidate()
				}
				if u.nativeUpdateReady && !u.nativeUpdateReported {
					u.nativeUpdateReported = true
					updater.ReportHealth(os.Args[1:])
					if !probeEnabled {
						u.checkNativeUpdatesAtStartup()
					}
				}
				frames++
				if cmd != "" {
					uv := nativeUpdateUI.snapshot()
					mem := u.nativeMemoryProbe(cmd, frames)
					json.NewEncoder(os.Stdout).Encode([]any{cmd, len(u.rows), u.list.Position.First, u.list.Position.Count, u.selected, p.Path, p.IsPlaying, p.PositionMs, p.Volume, u.msg, len(u.queue), e.Size, frames, u.page, u.query, len(u.library.Tracks), p.EqualizerOn, p.Equalizer, nativeTrackIDs(u.queue), u.scanProgress.Phase, u.shell.order(), u.shell.collapsed, u.shell.rightMode, u.shell.panels[floatLyrics].lyricLoaded, uv.Phase, uv.Version, uv.Status, uv.Busy, u.library.ActiveTheme, u.auroraChrome, mem})
				}
			}
		}
	}()
	app.Main()
}

func (u *ui) drain() {
	for {
		select {
		case scan := <-u.scanUpdates:
			u.scanProgress = scan
		case h := <-u.historyUpdates:
			u.history = h
			u.homeDirty = true
			u.homeData = nil
		case a := <-u.states:
			u.library = a
			u.related = nativeRelatedCache{}
			u.homeDirty = true
			u.homeData = nil
			u.currentTrack = song{}
			u.currentPath = ""
			u.libraryLoaded = true
			u.refreshNativeThemePalette()
			u.nativeUpdateReady = true
			u.byID = make(map[string]song, len(a.Tracks))
			for _, t := range a.Tracks {
				u.byID[t.ID] = t
			}
			u.queueDirty = true
			oldPage, oldMsg := u.page, u.msg
			u.navigate(oldPage)
			u.msg = oldMsg
			if oldPage == "Lista" && u.playlistID != "" {
				u.loadPlaylist(u.playlistID)
			}
		case r := <-u.playlistResults:
			if u.page == "Lista" && u.playlistID == r.id && u.playlistGeneration == r.generation {
				if r.err != nil {
					u.msg = r.err.Error()
				} else {
					u.playlistRows = r.rows
					u.all = r.rows
					u.filter()
				}
			}
		case r := <-u.lyricTools.results:
			u.nativeLyricToolResult(r)
		case r := <-u.floatLyricsResults:
			f := &u.shell.panels[floatLyrics]
			if r.id == f.lyricID {
				f.lyrics = r.lyrics
				if r.err != nil {
					f.lyrics.Message = r.err.Error()
				}
				f.lyricLoaded = true
			}
		case r := <-u.lyricResults:
			if r.id == u.lyricTrackID && r.generation == u.lyricGeneration && u.page == "Letras" {
				wasSearch := u.lyricTools.searching
				u.lyricTools.searching = false
				u.timing.saving = false
				if r.err != nil {
					u.msg = r.err.Error()
					u.lyricLoaded = true
				} else {
					u.lyricData = r.lyrics
					if wasSearch {
						if r.lyrics.Found {
							u.msg = "Letra encontrada o conservada"
						} else {
							u.msg = r.lyrics.Message
						}
					}
					u.lyricLoaded = true
					u.lyricEditor.SetText(r.lyrics.Text)
					u.lyricActive = -1
					if r.saved {
						u.lyricEditing = false
						u.timing.open = false
						u.timing.draft = nil
						u.timing.id = ""
						u.msg = "Letra guardada"
					}
				}
			}
		case r := <-u.themeUI.results:
			u.acceptNativeThemeResult(r)
		case e := <-u.errors:
			u.msg = e.Error()
		case c := <-u.results:
			delete(u.pending, c.key)
			u.remember(c)
		default:
			return
		}
	}
}
