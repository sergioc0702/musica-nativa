//go:build gio

package gioapp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"gioui.org/app"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"os"
	"strconv"
	"strings"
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
	identity                         *nativeIdentity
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
	if nativeRunHelper(os.Args[1:]) {
		return
	}
	lock, err := nativeLockProfile()
	if err != nil {
		nativeProfileLockedMessage(err)
		return
	}
	defer nativeUnlockProfile(lock)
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
					nativeReportHealth(os.Args[1:])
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
func (u *ui) navigate(page string) {
	if page == "Escena" && !u.hasNativeScene() {
		page = "Inicio"
	}
	u.msg = ""
	if u.page != page {
		if u.page == "Lista" && page != "Lista" {
			u.playlistRows = nil
		}
		u.librarySortExplicit = false
		u.homeList.ScrollTo(0)
		u.confirmPlaylistDelete = false
		u.folderRemove = ""
		u.updateConfirmVersion = ""
		if page == "Ajustes" {
			u.settingsList.ScrollTo(0)
		}
		if page == "Diseños" || page == "Temas" {
			u.themeUI.list.ScrollTo(0)
		}
		u.extraList.ScrollTo(0)
		u.themeUI.deleteID = ""
		if u.page == "Editar tema" {
			u.themeUI.abandon()
		}
	}
	for i, title := range nativeFloatTitles {
		if page == title {
			u.shell.panels[i].open = false
		}
	}
	u.page = page
	u.all = u.library.Tracks
	if !u.librarySortExplicit {
		u.col = 0
		u.desc = false
	}
	switch page {
	case "Álbumes":
		u.col = 2
	case "Artistas":
		u.col = 1
	case "Favoritos":
		u.all = nil
		for _, t := range u.library.Tracks {
			if t.Favorite {
				u.all = append(u.all, t)
			}
		}
	case "Cola":
		u.all = u.queue
	case "Ajustes", "Playlists", "Letras", "Carpetas", "Ecualizador", "Atajos", "Diagnóstico", "Temas", "Diseños", "Editar tema", "Actualizaciones", "Escena":
		u.all = nil
	case "Lista":
		u.all = u.playlistRows
	case "Grupo":
		u.groupCover = song{}
		u.all = nil
		for _, group := range nativeGroups(u.library.Tracks, u.groupAlbum) {
			if group.key == u.groupKey {
				u.all = group.tracks
				u.groupCover = nativeHomeCover(group)
				u.groupName = group.name
				break
			}
		}
	}
	u.filter()
}
func (u *ui) filter() {
	u.query = u.search.Text()
	if u.page == "Álbumes" || u.page == "Artistas" {
		groups := nativeGroups(u.library.Tracks, u.page == "Álbumes")
		query := strings.ToLower(strings.TrimSpace(u.query))
		u.groups = nil
		for _, group := range groups {
			if query == "" || strings.Contains(strings.ToLower(group.name+" "+group.artist), query) {
				u.groups = append(u.groups, group)
			}
		}
		u.rows = nil
		u.trackSummary = nativeTrackSummary{}
		u.groupList.ScrollTo(0)
		return
	}
	u.groups = nil // list groups belong only to the album/artist listing
	for id := range u.buttons {
		if strings.HasPrefix(id, "row") {
			delete(u.buttons, id)
		}
	}
	u.rows = nativeLibraryRows(u.all, u.query, u.page, u.librarySortExplicit, u.col, u.desc)
	u.trackSummary = nativeLibraryTrackSummary(u.rows)
	u.selectRow(0)
}
func (u *ui) selectRow(i int) {
	u.selected = max(0, min(i, len(u.rows)-1))
	u.list.ScrollTo(u.selected)
}
func (u *ui) play(i int) {
	if i < 0 || i >= len(u.rows) {
		return
	}
	u.selected = i
	if u.page == "Cola" {
		u.playNativeQueueAt(i)
		return
	}
	rows := u.rows
	u.send(func(s *LibraryService) error {
		ids := make([]string, 0, len(rows))
		at := 0
		for j, t := range rows {
			if j == i {
				at = len(ids)
			}
			if t.Available {
				ids = append(ids, t.ID)
			}
		}
		if rows[i].Available {
			s.SetQueue(ids, at)
		}
		return s.PlayTrack(rows[i].ID)
	})
	u.lastPath = ""
	u.queueDirty = true
}
func (u *ui) control(a string, n int) {
	if !u.libraryLoaded {
		return
	}
	if a == "toggle" && u.library.Tracks != nil && u.playbackState().Path == "" {
		if u.page == "Escena" {
			u.nativeHomeHeroAction(PlaybackState{}, u.nativeHomeModel(time.Now()))
			return
		}
		u.play(u.selected)
		return
	}
	u.send(func(s *LibraryService) error {
		switch a {
		case "next":
			return s.NextTrack()
		case "prev":
			return s.PreviousTrack()
		case "toggle":
			s.TogglePlayback()
		case "volume":
			s.SetVolume(n)
		case "seek":
			s.SeekTo(int64(n))
		case "shuffle":
			s.SetShuffle(!s.PlayMode().Shuffle)
		case "repeat":
			m := s.PlayMode()
			_, err := s.SetRepeat(map[string]string{RepeatOff: RepeatAll, RepeatAll: RepeatOne, RepeatOne: RepeatOff}[m.Repeat])
			return err
		}
		return nil
	})
}
func (u *ui) keys(g layout.Context) {
	if i := u.shell.top(); i >= 0 {
		if e, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
			if ev, yes := e.(key.Event); yes && ev.State == key.Press {
				u.shell.panels[i].open = false
				g.Execute(key.FocusCmd{})
				return
			}
		}
	}
	if u.nativeLyricsKeyboard(g) {
		return
	}
	if _, ok := g.Event(key.Filter{Name: "K", Required: key.ModCtrl}); ok {
		g.Execute(key.FocusCmd{Tag: &u.search})
	}
	for {
		if (u.terminalChrome && u.page == "Escena" && g.Focused(&u.terminalConsole.input)) || g.Focused(&u.playlistName) || g.Focused(&u.lyricEditor) || (u.page == "Editar tema" && u.themeUI.focused(g)) {
			return
		}
		if g.Focused(&u.search) {
			if _, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
				g.Execute(key.FocusCmd{})
				u.search.SetText("")
				u.filter()
			}
			return
		}
		if u.handleNativeExtraKeys(g) {
			continue
		}
		for _, b := range u.buttons {
			if g.Focused(b) {
				if _, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
					g.Execute(key.FocusCmd{})
				}
				return
			}
		}
		ev, ok := g.Event(key.Filter{Name: key.NameEnd}, key.Filter{Name: key.NameHome}, key.Filter{Name: key.NameUpArrow}, key.Filter{Name: key.NameDownArrow}, key.Filter{Name: key.NameReturn}, key.Filter{Name: key.NameSpace}, key.Filter{Name: key.NameEscape}, key.Filter{Name: "K", Required: key.ModCtrl})
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		if e.Name == "K" {
			g.Execute(key.FocusCmd{Tag: &u.search})
			continue
		}
		if e.Name == key.NameEscape {
			g.Execute(key.FocusCmd{})
			u.search.SetText("")
			switch u.page {
			case "Atajos", "Carpetas", "Ecualizador", "Actualizaciones":
				u.navigate("Ajustes")
			case "Cola":
				u.navigate("Canciones")
			default:
				u.filter()
			}
			u.msg = ""
			continue
		}
		switch e.Name {
		case key.NameEnd:
			u.selectRow(len(u.rows) - 1)
		case key.NameHome:
			u.selectRow(0)
		case key.NameUpArrow:
			u.selectRow(u.selected - 1)
		case key.NameDownArrow:
			u.selectRow(u.selected + 1)
		case key.NameReturn:
			u.play(u.selected)
		case key.NameSpace:
			u.control("toggle", 0)
		}
	}
}

// The opt-in probe drives the same handlers and reports after Frame returns.
func (u *ui) probe(line string) {
	a, v, _ := strings.Cut(line, " ")
	n, _ := strconv.Atoi(v)
	switch a {
	case "status", "memory", "heap":
	case "update-check":
		if u.page == "Actualizaciones" {
			u.checkNativeUpdates()
		}
	case "panel":
		if n >= 0 && n < 3 {
			u.shell.toggle(n)
		}
	case "sidebar":
		u.shell.collapsed = !u.shell.collapsed
	case "right-panel":
		u.shell.rightMode = n
	case "nav":
		u.navigate(v)
	case "scroll":
		u.selectRow(n)
	case "play":
		u.play(n)
	case "find":
		u.search.SetText(v)
		u.filter()
	case "group":
		if n >= 0 && n < len(u.groups) && (u.page == "Álbumes" || u.page == "Artistas") {
			u.openNativeGroup(u.groups[n], u.page == "Álbumes")
		}
	case "eq-preset":
		u.setNativePreset(v)
	case "queue-edit":
		u.queueEdit(v)
	case "folder-remove":
		for _, path := range u.library.Folders {
			if path == v {
				u.removeNativeFolder(path)
				break
			}
		}
	case "favorite":
		if n >= 0 && n < len(u.rows) {
			u.toggleNativeFavorite(u.rows[n].ID)
		}
	case "create-list":
		u.createNativePlaylist(v)
	case "add-list":
		if u.selected >= 0 && u.selected < len(u.rows) {
			u.addNativePlaylistTrack(u.findNativePlaylist(v), u.rows[u.selected].ID)
		}
	case "open-list":
		if id := u.findNativePlaylist(v); id != "" {
			u.openPlaylist(id)
		}
	case "remove-list-track":
		u.removeSelectedFromPlaylist()
	case "lyrics":
		if n >= 0 && n < len(u.rows) {
			u.openLyrics(u.rows[n].ID)
		}
	case "timing":
		if u.page == "Letras" && u.lyricLoaded {
			u.beginNativeTiming()
		}
	case "timing-word":
		if u.timing.open {
			u.timing.word = true
			u.refreshNativeMarkInput()
		}
	case "timing-line":
		if u.timing.open {
			u.timing.word = false
			u.refreshNativeMarkInput()
		}
	case "timing-text":
		if u.timing.open {
			u.timing.base.SetText(strings.ReplaceAll(v, "\\n", "\n"))
			u.prepareNativeTiming()
		}
	case "timing-export":
		if u.timing.open && u.service != nil {
			u.timing.exportPath.SetText(v)
			u.nativeTimingExport(u.playbackState())
		}
	case "timing-mark":
		if u.timing.open && u.service != nil {
			u.applyNativeMark(int64(n), u.playbackState(), false)
		}
	case "timing-next":
		if u.timing.open {
			u.moveNativeTimingSelection(1)
		}
	case "timing-save":
		if u.timing.open && u.service != nil {
			u.nativeTimingSave(u.playbackState())
		}
	case "lyrics-settings":
		u.openNativeLyricSettings()
	case "save-lyrics":
		if u.page == "Letras" {
			u.lyricEditor.SetText(v)
			u.saveNativeLyrics()
		}
	case "theme-new":
		u.openNativeTheme(u.newNativePaletteDraft())
	case "theme-edit":
		if t, ok := u.nativeThemeByID(v); ok {
			u.openNativeTheme(t)
		}
	case "theme-dup":
		if t, ok := u.nativeThemeByID(v); ok {
			u.openNativeTheme(duplicateNativeTheme(t))
		}
	case "theme-field":
		index, text, ok := strings.Cut(v, " ")
		if i, err := strconv.Atoi(index); ok && err == nil && i >= 0 && i < len(u.themeUI.fields) && u.page == "Editar tema" {
			u.themeUI.fields[i].SetText(text)
		}
	case "theme-save":
		if u.page == "Editar tema" {
			u.saveNativeTheme()
		}
	case "theme-preview":
		if u.page == "Editar tema" {
			u.previewNativeThemeImage()
		}
	case "theme-clear":
		if u.page == "Editar tema" {
			u.clearNativeThemeBackground()
		}
	case "theme-apply":
		u.applyNativeTheme(v)
	case "theme-design":
		if v == "standard" {
			v = ""
		}
		u.applyNativeDesign(v)
	case "theme-motion":
		u.setNativeAnimationsDisabled(v == "off")
	case "theme-delete":
		u.deleteNativeTheme(v)
	case "sort":
		u.chooseNativeTrackSort(u.col)
	case "close":
		u.Perform(system.ActionClose)
	default:
		u.control(a, n)
	}
}
func clock(s int) string { return fmt.Sprintf("%d:%02d", s/60, s%60) }

// Keep album tiles separate from the single now-playing image. Otherwise
// each tile evicts the next one, invalidating the window indefinitely.
func (u *ui) remember(c cover) {
	if c.key.size == nativeThemeBackgroundSize && c.key.id != nativeThemeImageID(u.activeNativeTheme().BackgroundImage) {
		return
	}
	limit := map[int]int{64: nativeTerminalPixelCacheLimit, 96: 64, 256: 32, 320: 1, 640: 1, nativeThemeBackgroundSize: 1, nativeThemePreviewSize: 2}[c.key.size]
	if limit == 0 {
		return
	}
	// A repeated completion must not add a duplicate FIFO slot.
	if _, exists := u.cache[c.key]; exists {
		u.cache[c.key] = c.img
		if c.tint.A != 0 {
			if u.coverTints == nil {
				u.coverTints = make(map[coverKey]ink)
			}
			u.coverTints[c.key] = c.tint
		}
		return
	}
	first, count := -1, 0
	for i, k := range u.fifo {
		if k.size == c.key.size || ((k.size == 320 || k.size == 640) && (c.key.size == 320 || c.key.size == 640)) {
			if first < 0 {
				first = i
			}
			count++
		}
	}
	if count >= limit && first >= 0 {
		delete(u.cache, u.fifo[first])
		delete(u.coverTints, u.fifo[first])
		u.fifo = append(u.fifo[:first], u.fifo[first+1:]...)
	}
	u.fifo = append(u.fifo, c.key)
	u.cache[c.key] = c.img
	if c.tint.A != 0 {
		if u.coverTints == nil {
			u.coverTints = make(map[coverKey]ink)
		}
		u.coverTints[c.key] = c.tint
	}
}
