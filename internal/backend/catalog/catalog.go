// Package catalog manages library scans, folders, playlists and artwork.
package catalog

import (
	"context"

	"musica-nativa/internal/backend/scanner"
	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/contract"
)

// Catalog coordinates folder changes, scans and playlist edits. The session
// supplies a callback to reconcile the queue after removing a folder.
type Catalog struct {
	store       *storage.Store
	events      contract.Events
	scanner     scanController
	scanLibrary func(context.Context, []string, scanner.ScanOptions) []error
	retain      func(map[string]bool)
}

func New(store *storage.Store, retain func(map[string]bool)) *Catalog {
	return &Catalog{store: store, scanLibrary: scanner.WalkRoots, retain: retain}
}

func (s *Catalog) Start(ctx context.Context, events contract.Events) error {
	s.events = events
	folders, err := s.store.Folders(ctx)
	if err != nil {
		return err
	}
	if len(folders) > 0 {
		s.startScan()
	}
	return nil
}

func (s *Catalog) Scanning() bool { return s.scanner.isBusy() }
func (s *Catalog) emitPlayback() {
	if s.events != nil {
		s.events.PlaybackChanged()
	}
}
