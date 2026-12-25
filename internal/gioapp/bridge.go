//go:build gio

package gioapp

import (
	"bytes"
	"context"
	"fmt"
	"gioui.org/app"
	"gioui.org/op/paint"
	"github.com/nfnt/resize"
	"image"
	"musica-nativa/internal/core"
	"musica-nativa/internal/library"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

type song = library.Track

func filterSongs(src []song, q string, col int, desc bool) []song {
	q = strings.ToLower(strings.TrimSpace(q))
	out := make([]song, 0, len(src))
	for _, t := range src {
		if q == "" || strings.Contains(strings.ToLower(t.Title+" "+t.Artist+" "+t.Album), q) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if desc {
			i, j = j, i
		}
		a, b := out[i], out[j]
		switch col {
		case 1:
			return a.Artist < b.Artist
		case 2:
			return a.Album < b.Album
		case 3:
			return a.DurationSeconds < b.DurationSeconds
		}
		return a.Title < b.Title
	})
	return out
}

type coverKey struct {
	id   string
	size int
}
type cover struct {
	key  coverKey
	img  paint.ImageOp
	tint ink
}
type command func(*LibraryService) error
type bridge struct {
	*app.Window
	changed        atomic.Bool
	jobs           chan command
	images         chan coverKey
	results        chan cover
	refresh        chan bool
	states         chan AppState
	historyUpdates chan ListeningHistory
	scanUpdates    chan ScanProgress
	errors         chan error
	stop           chan struct{}
	done           chan struct{}
	service        *LibraryService
	playbackSource func() PlaybackState
	batchSource    func() LyricsBatchProgress
}

func (b *bridge) reload() {
	select {
	case b.refresh <- true:
	default:
	}
}
func (b *bridge) run() {
	defer close(b.done)
	dir, err := os.UserConfigDir()
	if err != nil {
		b.reportStartupError(err)
		return
	}
	profile := filepath.Join(dir, "MusicaNativaGio", "library.db")
	if slices.Contains(os.Args[1:], "--import-stable") {
		if e := copyNativeProfile(filepath.Join(dir, "MusicaNativa", "library.db"), profile); e != nil {
			// The import is explicit, and may never overwrite an existing profile.
			select {
			case b.errors <- e:
			default:
			}
			b.Invalidate()
			return
		}
	}
	db, err := core.OpenStore(profile)
	if err != nil {
		b.reportStartupError(err)
		return
	}
	s := core.NewLibraryService(db, core.NewAudioPlayer())
	b.service = s
	ctx, cancel := context.WithCancel(context.Background())
	emit := func(name string, v any) {
		if p, ok := v.(ScanProgress); ok {
			select {
			case b.scanUpdates <- p:
			default:
				select {
				case <-b.scanUpdates:
				default:
				}
				select {
				case b.scanUpdates <- p:
				default:
				}
			}
			if p.Phase == "done" {
				b.reload()
			}
			b.Invalidate()
		}
		if h, ok := v.(ListeningHistory); ok {
			b.publishHistory(h)
		}
		if name == "audio:devices" {
			b.reload()
		}
		if name == "player:state" {
			b.Invalidate()
		}
	}
	if err = s.NativeStart(ctx, emit); err != nil {
		cancel()
		_ = s.ServiceShutdown()
		b.reportStartupError(err)
		return
	}
	if h, e := s.ListeningHistory(); e == nil {
		b.publishHistory(h)
	}
	var wg sync.WaitGroup
	// At most two decoders, keeping image loading off the UI thread.
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-b.stop:
					return
				case k := <-b.images:
					var img paint.ImageOp
					var tint ink
					if a, e := db.Artwork(ctx, k.id); e == nil {
						if cfg, _, e := image.DecodeConfig(bytes.NewReader(a.Data)); e == nil && cfg.Height > 0 && cfg.Width <= maxArtworkThumbnailPixels/cfg.Height {
							if im, _, e := image.Decode(bytes.NewReader(a.Data)); e == nil {
								if max(cfg.Width, cfg.Height) > k.size {
									im = resize.Thumbnail(uint(k.size), uint(k.size), im, resize.Bilinear)
								}
								if k.size == 96 {
									tint = nativeCoverTint(im)
								}
								img = paint.NewImageOp(im)
							}
						}
					}
					select {
					case b.results <- cover{key: k, img: img, tint: tint}:
						b.Invalidate()
					case <-b.stop:
						return
					}
				}
			}
		}()
	}
	b.reload()
	for {
		select {
		case <-b.stop:
			cancel()
			wg.Wait()
			s.ServiceShutdown()
			return
		case <-b.refresh:
			var a AppState
			a, err = s.AppState()
			if err == nil {
				select {
				case b.states <- a:
				case <-b.stop:
					cancel()
					wg.Wait()
					s.ServiceShutdown()
					return
				}
			}
		case job := <-b.jobs:
			err = job(s)
			b.changed.Store(true)
		}
		if err != nil {
			select {
			case b.errors <- err:
			default:
			}
			err = nil
		}
		b.Invalidate()
	}
}
func (b *bridge) send(c command) {
	select {
	case b.jobs <- c:
	default:
		select {
		case b.errors <- fmt.Errorf("Espera un momento"):
		default:
		}
	}
}

func (b *bridge) publishHistory(h ListeningHistory) {
	select {
	case b.historyUpdates <- h:
	default:
		select {
		case <-b.historyUpdates:
		default:
		}
		select {
		case b.historyUpdates <- h:
		default:
		}
	}
	b.Invalidate()
}

func (b *bridge) reportStartupError(err error) {
	select {
	case b.errors <- fmt.Errorf("No se pudo abrir Música Nativa: %w", err):
	default:
	}
	b.Invalidate()
}

func (b *bridge) playbackState() PlaybackState {
	if b.playbackSource != nil {
		return b.playbackSource()
	}
	return b.service.NativePlayback()
}
func (b *bridge) lyricsBatchStatus() LyricsBatchProgress {
	if b.batchSource != nil {
		return b.batchSource()
	}
	return b.service.LyricsBatchStatus()
}
