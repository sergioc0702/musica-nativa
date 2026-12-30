// Package session delivers commands and events between the window and the application service.
package session

import (
	"context"
	"sync"
	"sync/atomic"

	"gioui.org/app"

	"musica-nativa/internal/contract"
	"musica-nativa/internal/domain/library"
	"musica-nativa/internal/domain/playback"
)

type Command func(contract.Service) error

type Bridge struct {
	*app.Window
	Changed        atomic.Bool
	Jobs           chan Command
	Images         chan CoverKey
	Results        chan Cover
	Refresh        chan bool
	States         chan contract.AppState
	HistoryUpdates chan library.ListeningHistory
	ScanUpdates    chan contract.ScanProgress
	Errors         chan error
	Stop           chan struct{}
	Done           chan struct{}
	Service        contract.Service
	Updates        contract.Updates
}

func (b *Bridge) Reload() {
	select {
	case b.Refresh <- true:
	default:
	}
}

// Run owns the lifetime of the service. Stop the worker before closing
// the database it uses to fetch images, including on early returns.
func (b *Bridge) Run(open contract.OpenSession) {
	defer close(b.Done)
	session, err := open()
	if err != nil {
		b.report(err)
		return
	}
	b.Service = session
	ctx, cancel := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	defer func() {
		cancel()
		workers.Wait()
		_ = session.Close()
	}()
	if err := session.Start(ctx, b); err != nil {
		b.report(err)
		return
	}
	if history, err := b.Service.ListeningHistory(); err == nil {
		b.HistoryChanged(history)
	}
	workers.Go(func() { b.loadCovers(ctx, session.Artwork) })
	b.Reload()
	b.serve()
}

// Only the command worker executes jobs and full catalog reads.
func (b *Bridge) serve() {
	for {
		select {
		case <-b.Stop:
			return
		case <-b.Refresh:
			state, err := b.Service.AppState()
			if err != nil {
				b.report(err)
				continue
			}
			select {
			case b.States <- state:
			case <-b.Stop:
				return
			}
		case job := <-b.Jobs:
			err := job(b.Service)
			b.Changed.Store(true)
			if err != nil {
				b.report(err)
				continue
			}
		}
		b.Invalidate()
	}
}

// TrySend never blocks a frame. A rejected command cannot produce a result.
func (b *Bridge) TrySend(c Command) bool {
	select {
	case b.Jobs <- c:
		return true
	default:
		return false
	}
}

func (b *Bridge) report(err error) {
	select {
	case b.Errors <- err:
	default:
	}
	b.Invalidate()
}

var _ contract.Events = (*Bridge)(nil)

func (b *Bridge) ScanChanged(progress contract.ScanProgress) {
	publishLatest(b.ScanUpdates, progress)
	if progress.Phase == "done" {
		b.Reload()
	}
	b.Invalidate()
}

func (b *Bridge) HistoryChanged(history library.ListeningHistory) {
	publishLatest(b.HistoryUpdates, history)
	b.Invalidate()
}

func (b *Bridge) DevicesChanged() { b.Reload() }

func (b *Bridge) PlaybackChanged() { b.Invalidate() }

// Progress and history channels hold a single snapshot. A slow frame
// should neither block the service nor make the UI replay stale snapshots.
func publishLatest[T any](ch chan T, value T) {
	select {
	case ch <- value:
		return
	default:
	}
	select {
	case <-ch:
	default:
	}
	select {
	case ch <- value:
	default:
	}
}

func (b *Bridge) PlaybackState() playback.State {
	return b.Service.Playback()
}

func (b *Bridge) LyricsBatchStatus() contract.LyricsBatchProgress {
	return b.Service.LyricsBatchStatus()
}
