package core

import (
	"context"
	"fmt"
	"musica-nativa/internal/library"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ScanProgress struct {
	Phase      string   `json:"phase"`
	Discovered int      `json:"discovered"`
	Total      int      `json:"total"`
	Message    string   `json:"message"`
	Issues     []string `json:"issues,omitempty"`
}

const (
	// scanBatchSize tracks are saved together while a scan runs, so stopping
	// a scan keeps what it already found.
	scanBatchSize = 200
	// scanProgressInterval limits progress events sent to the interface.
	scanProgressInterval = 150 * time.Millisecond
)

// addFolders adds music folders and makes sure they get scanned, even when a
// scan is already running.
func (s *LibraryService) addFolders(selected []string) ([]string, error) {
	folders, err := s.store.Folders(context.Background())
	if err != nil {
		return nil, err
	}
	merged := normalizeFolders(append(folders, selected...))
	if err := s.store.ReplaceFolders(context.Background(), merged); err != nil {
		return nil, err
	}
	s.scanFoldersAgain(true)
	return merged, nil
}

// RemoveMusicFolder takes a folder and the tracks only it covered out of the
// library. Tracks still inside another music folder stay.
func (s *LibraryService) RemoveMusicFolder(path string) error {
	ctx := context.Background()
	folders, err := s.store.Folders(ctx)
	if err != nil {
		return err
	}
	clean := filepath.Clean(path)
	filtered := make([]string, 0, len(folders))
	for _, folder := range folders {
		if !strings.EqualFold(filepath.Clean(folder), clean) {
			filtered = append(filtered, folder)
		}
	}
	if err := s.store.ReplaceFolders(ctx, filtered); err != nil {
		return err
	}
	if err := s.store.RemoveTracksOutsideFolders(ctx); err != nil {
		return err
	}
	// A scan that started with the old list must not finish with it.
	s.scanFoldersAgain(false)
	return nil
}

func normalizeFolders(folders []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(folders))
	for _, folder := range folders {
		folder = filepath.Clean(strings.TrimSpace(folder))
		if folder == "" || folder == "." {
			continue
		}
		key := strings.ToLower(folder)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, folder)
	}
	return result
}

func (s *LibraryService) RefreshLibrary() bool {
	folders, err := s.store.Folders(context.Background())
	if err != nil || len(folders) == 0 {
		s.emitScan(ScanProgress{Phase: "done", Message: "Añade una carpeta para empezar."})
		return false
	}
	return s.startScan()
}

// startScan scans the music folders in the background unless a scan is
// already running.
func (s *LibraryService) startScan() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scanBusy || s.closing {
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.scanBusy, s.scanStop, s.scanAgain = true, cancel, false
	s.scans.Add(1)
	go s.scanLoop(ctx)
	return true
}

// scanFoldersAgain makes the current folder list get scanned: a running scan
// stops and starts over with the new list. With startIfIdle false, nothing
// happens while no scan is running.
func (s *LibraryService) scanFoldersAgain(startIfIdle bool) {
	s.mu.Lock()
	if s.scanBusy {
		s.scanAgain = true
		s.scanStop()
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	if startIfIdle {
		s.startScan()
	}
}

// stopScanning stops a running scan, waits until it has saved what it found
// and refuses new scans. It runs when the app closes.
func (s *LibraryService) stopScanning() {
	s.mu.Lock()
	s.closing = true
	if s.scanStop != nil {
		s.scanStop()
	}
	s.mu.Unlock()
	s.scans.Wait()
}

func (s *LibraryService) scanLoop(ctx context.Context) {
	defer s.scans.Done()
	for {
		completed := s.scanOnce(ctx)
		s.mu.Lock()
		s.scanStop()
		if !s.scanAgain || s.closing {
			s.scanBusy, s.scanStop, s.scanAgain = false, nil, false
			s.mu.Unlock()
			if !completed {
				s.emitScan(ScanProgress{Phase: "cancelled", Message: "Escaneo detenido."})
			}
			return
		}
		s.scanAgain = false
		ctx, s.scanStop = context.WithCancel(context.Background())
		s.mu.Unlock()
	}
}

// scanOnce scans the music folders, saving tracks as it finds them, and reports
// whether it ran to the end. Unchanged files keep their catalog entry.
func (s *LibraryService) scanOnce(ctx context.Context) bool {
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

func (s *LibraryService) scanFolders(ctx context.Context, folders []string, known map[string]library.Track) bool {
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
	_, scanIssues := s.scanLibrary(ctx, folders, library.ScanOptions{
		Known: known,
		OnTrack: func(track library.Track) {
			present[track.ID] = struct{}{}
			batch = append(batch, track)
			if len(batch) >= scanBatchSize {
				flush()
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
	if err := s.store.RemoveTracksOutsideFolders(save); err != nil {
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

func (s *LibraryService) emitScan(progress ScanProgress) {
	if s.emit != nil {
		s.emit("library:scan-progress", progress)
	}
}
