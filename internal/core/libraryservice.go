package core

import (
	"context"
	"fmt"
	"musica-nativa/internal/library"
	"sync"
	"time"
)

type AppState struct {
	Version            string          `json:"version"`
	Tracks             []library.Track `json:"tracks"`
	Folders            []string        `json:"folders"`
	Playlists          []Playlist      `json:"playlists"`
	Themes             []Theme         `json:"themes"`
	OutputDevices      []AudioDevice   `json:"outputDevices"`
	ActiveTheme        string          `json:"activeTheme"`
	AnimationsDisabled bool            `json:"animationsDisabled"`
	Playback           PlaybackState   `json:"playback"`
	Scanning           bool            `json:"scanning"`
}

type LibraryService struct {
	desktopHost
	store  *Store
	player *AudioPlayer
	// scanLibrary walks the music folders; it is library.ScanRoots.
	scanLibrary func(context.Context, []string, library.ScanOptions) ([]library.Track, []error)

	mu        sync.Mutex
	scanBusy  bool
	scanAgain bool
	scanStop  context.CancelFunc
	closing   bool
	scans     sync.WaitGroup
	queue     *playQueue
	updateMu  sync.Mutex
	// lrclib finds lyrics on lrclib.net when the song brings none.
	lrclib *lrclibClient
	// plays counts listened songs; resumeSaved is when the resume point was last saved.
	plays       playCounter
	resumeSaved time.Time

	mediaCancel       context.CancelFunc
	mediaDone         chan struct{}
	lyricsBatchMu     sync.Mutex
	lyricsBatch       LyricsBatchProgress
	lyricsBatchCancel context.CancelFunc
	lyricsBatchDone   chan struct{}
	lyricsBatchClosed bool
}

func NewLibraryService(store *Store, player *AudioPlayer) *LibraryService {
	return &LibraryService{store: store, player: player, scanLibrary: library.ScanRoots, queue: newPlayQueue(), lrclib: newLRCLIBClient(lrclibURL)}
}

func (s *LibraryService) ServiceName() string { return "LibraryService" }

func (s *LibraryService) startup(ctx context.Context) error {
	if volume, err := s.store.Preference(ctx, "volume", "72"); err == nil {
		var value int
		if _, scanErr := fmt.Sscanf(volume, "%d", &value); scanErr == nil {
			s.player.SetVolume(value)
		}
	}
	s.loadEqualizer(ctx)
	mode, _ := s.store.Preference(ctx, "outputMode", "shared")
	deviceID, _ := s.store.Preference(ctx, "outputDevice", "")
	if mode != "shared" || deviceID != "" {
		actualMode, actualDevice, _ := s.player.SetOutput(mode, deviceID)
		if actualMode != mode {
			_ = s.store.SetPreference(ctx, "outputMode", actualMode)
		}
		if actualDevice != deviceID {
			_ = s.store.SetPreference(ctx, "outputDevice", actualDevice)
		}
	}
	s.loadPlayMode(ctx)
	folders, err := s.store.Folders(ctx)
	if err != nil {
		return err
	}
	if len(folders) > 0 {
		s.startScan()
	}
	go s.playbackEvents(ctx)
	if s.emit != nil {
		mediaCtx, cancel := context.WithCancel(ctx)
		s.mediaCancel = cancel
		s.mediaDone = make(chan struct{})
		go s.runMediaSession(mediaCtx)
	}
	return nil
}

func (s *LibraryService) ServiceShutdown() error {
	s.stopLyricsBatch()
	if s.mediaCancel != nil {
		s.mediaCancel()
		<-s.mediaDone
	}
	s.stopScanning()
	s.player.Close()
	return s.store.Close()
}

func (s *LibraryService) AppState() (AppState, error) {
	ctx := context.Background()
	tracks, err := s.store.Tracks(ctx, "")
	if err != nil {
		return AppState{}, err
	}
	folders, err := s.store.Folders(ctx)
	if err != nil {
		return AppState{}, err
	}
	playlists, err := s.store.Playlists(ctx)
	if err != nil {
		return AppState{}, err
	}
	themes, err := s.store.Themes(ctx)
	if err != nil {
		return AppState{}, err
	}
	activeTheme, _ := s.store.Preference(ctx, "activeTheme", "nocturno")
	animationsDisabled, _ := s.store.Preference(ctx, "animationsDisabled", "false")
	s.mu.Lock()
	scanning := s.scanBusy
	s.mu.Unlock()
	return AppState{Version: appVersion, Tracks: tracks, Folders: folders, Playlists: playlists, Themes: themes,
		OutputDevices: s.player.Devices(), ActiveTheme: activeTheme, AnimationsDisabled: animationsDisabled == "true", Playback: s.player.State(), Scanning: scanning}, nil
}
