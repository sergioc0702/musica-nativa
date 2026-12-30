// Package lyrics coordinates lyric lookup, editing, export and batch jobs.
package lyrics

import (
	"context"
	"sync"

	"musica-nativa/internal/backend/storage"
)

// Editor owns lyric lookup and the lifecycle of the current batch.
type Editor struct {
	store             *storage.Store
	lrclib            *lrclibClient
	lyricsBatchMu     sync.Mutex
	lyricsBatch       LyricsBatchProgress
	lyricsBatchCancel context.CancelFunc
	lyricsBatchDone   chan struct{}
	lyricsBatchClosed bool
}

func New(store *storage.Store) *Editor { return NewWithEndpoint(store, lrclibURL) }
func NewWithEndpoint(store *storage.Store, endpoint string) *Editor {
	return &Editor{store: store, lrclib: newLRCLIBClient(endpoint)}
}
