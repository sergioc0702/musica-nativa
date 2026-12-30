package catalog

import (
	"context"
	"fmt"
	"os"
	"time"

	"musica-nativa/internal/backend/scanner"
	"musica-nativa/internal/contract"
	"musica-nativa/internal/domain/library"
)

type ScanProgress = contract.ScanProgress

const (
	// scanBatchSize tracks are saved together while a scan runs, so stopping
	// a scan keeps what it already found.
	scanBatchSize = 200
	// scanProgressInterval limits progress events sent to the interface.
	scanProgressInterval = 150 * time.Millisecond
)

func (s *Catalog) RefreshLibrary() bool {
	folders, err := s.store.Folders(context.Background())
	if err != nil || len(folders) == 0 {
		s.emitScan(ScanProgress{Phase: "done", Message: "Añade una carpeta para empezar."})
		return false
	}
	return s.startScan()
}

// startScan scans the music folders in the background unless a scan is
// already running.
func (s *Catalog) startScan() bool {
	return s.scanner.start(s.scanOnce, s.scanStopped)
}

// scanFoldersAgain makes the current folder list get scanned: a running scan
// stops and starts over with the new list. With startIfIdle false, nothing
// happens while no scan is running.
func (s *Catalog) scanFoldersAgain(startIfIdle bool) {
	s.scanner.requestAgain(startIfIdle, s.scanOnce, s.scanStopped)
}

// Stop stops a running scan, waits until it has saved what it found
// and refuses new scans. It runs when the app closes.
func (s *Catalog) Stop() {
	s.scanner.stop()
}

// scanOnce scans the music folders, saving tracks as it finds them, and reports
// whether it ran to the end. Unchanged files keep their catalog entry.
func (s *Catalog) scanOnce(ctx context.Context) bool {
	// Saving uses its own context: a stopped scan still keeps what it found.
	save := context.Background()
	folders, err := s.store.Folders(save)
	if err == nil {
		var known map[string]library.Track
		if known, err = s.store.KnownTracks(save); err == nil {
			return s.scanFolders(ctx, folders, known)
		}
	}
	s.emitScan(ScanProgress{Phase: "done", Message: "No se pudo leer el catálogo.", Issues: []string{err.Error()}})
	return true
}

func (s *Catalog) scanFolders(ctx context.Context, folders []string, known map[string]library.Track) bool {
	save := context.Background()
	s.emitScan(ScanProgress{Phase: "scanning", Message: "Buscando música en tus carpetas…"})
	var issues []error
	batch := make([]library.Track, 0, scanBatchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := s.store.UpsertTracks(save, batch); err != nil {
			issues = append(issues, err)
		}
		batch = batch[:0]
	}
	present := make(map[string]struct{})
	var lastProgress time.Time
	scanIssues := s.scanLibrary(ctx, folders, scanner.ScanOptions{
		Known: known,
		OnTrack: func(track library.Track, changed bool) {
			present[track.ID] = struct{}{}
			if changed {
				batch = append(batch, track)
				if len(batch) >= scanBatchSize {
					flush()
				}
			}
			if time.Since(lastProgress) >= scanProgressInterval {
				lastProgress = time.Now()
				s.emitScan(ScanProgress{Phase: "scanning", Discovered: len(present), Message: fmt.Sprintf("%d canciones encontradas", len(present))})
			}
		},
		OnArtwork: func(art library.Artwork) error { return s.store.SaveArtwork(save, art) },
	})
	flush()
	issues = append(issues, scanIssues...)
	if ctx.Err() != nil {
		return false
	}

	validRoots := make([]string, 0, len(folders))
	for _, folder := range folders {
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			validRoots = append(validRoots, folder)
		}
	}
	if err := s.store.MarkMissingUnderRoots(save, validRoots, present); err != nil {
		issues = append(issues, err)
	}
	if _, err := s.store.PruneCatalog(save); err != nil {
		issues = append(issues, err)
	}
	if err := s.store.RemoveUnusedArtwork(save); err != nil {
		issues = append(issues, err)
	}
	messages := make([]string, 0, len(issues))
	for _, issue := range issues {
		messages = append(messages, issue.Error())
	}
	message := fmt.Sprintf("Catálogo actualizado: %d canciones.", len(present))
	if len(issues) > 0 {
		message = fmt.Sprintf("Escaneo terminado con %d aviso(s).", len(issues))
	}
	s.emitScan(ScanProgress{Phase: "done", Discovered: len(present), Total: len(present), Message: message, Issues: messages})
	s.emitPlayback()
	return true
}

func (s *Catalog) emitScan(progress ScanProgress) {
	if s.events != nil {
		s.events.ScanChanged(progress)
	}
}

func (s *Catalog) scanStopped() {
	s.emitScan(ScanProgress{Phase: "cancelled", Message: "Escaneo detenido."})
}
