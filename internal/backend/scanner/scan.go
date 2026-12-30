package scanner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"musica-nativa/internal/domain/library"
)

// ScanOptions configures ScanRoots.
type ScanOptions struct {
	// Known holds catalog entries keyed by PathKey. A file whose size and
	// modification time still match its entry is not read again.
	Known map[string]library.Track
	// OnTrack receives every file. Only new, modified or returning tracks need saving.
	OnTrack func(track library.Track, changed bool)
	// OnArtwork stores each distinct picture read during the scan. Tracks only
	// reference artwork that OnArtwork accepted.
	OnArtwork func(library.Artwork) error
}

// PathKey identifies a file path independently of letter case, as Windows does.
func PathKey(path string) string {
	if !filepath.IsAbs(path) {
		if absolute, err := filepath.Abs(path); err == nil {
			path = absolute
		}
	}
	return strings.ToLower(filepath.Clean(path))
}

// Supported reports whether a path uses one of the formats in the first release.
func Supported(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".wav", ".flac":
		return true
	default:
		return false
	}
}

// ScanRoots collects tracks for callers that need a complete slice.
func ScanRoots(ctx context.Context, roots []string, options ScanOptions) ([]library.Track, []error) {
	var tracks []library.Track
	visit := options.OnTrack
	options.OnTrack = func(t library.Track, changed bool) {
		tracks = append(tracks, t)
		if visit != nil {
			visit(t, changed)
		}
	}
	issues := WalkRoots(ctx, roots, options)
	return tracks, issues
}

// WalkRoots streams the catalog without retaining a second copy of every track.
func WalkRoots(ctx context.Context, roots []string, options ScanOptions) []error {
	scan := walker{
		options: options,
		seen:    make(map[string]bool),
		covers:  make(map[string]bool),
	}
	for _, root := range roots {
		if ctx.Err() != nil {
			break
		}
		root = filepath.Clean(strings.TrimSpace(root))
		if root == "" || root == "." {
			continue
		}
		if err := scan.walk(ctx, root); err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			scan.issues = append(scan.issues, err)
		}
	}
	return scan.issues
}

type walker struct {
	options      ScanOptions
	seen, covers map[string]bool
	issues       []error
}

func (w *walker) walk(ctx context.Context, root string) error {
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("%s: %w", root, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s: no es una carpeta", root)
	}
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			w.issues = append(w.issues, fmt.Errorf("%s: %w", path, err))
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.IsDir() && Supported(path) {
			if err := w.visit(path); err != nil {
				w.issues = append(w.issues, fmt.Errorf("%s: %w", path, err))
			}
		}
		return nil
	})
}

func (w *walker) visit(path string) error {
	key := PathKey(path)
	if w.seen[key] {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	track, known := w.options.Known[key]
	changed := !known || track.SizeBytes != info.Size() || track.ModifiedUnix != info.ModTime().Unix()
	if changed {
		var art *library.Artwork
		track, art, err = readTrack(path, info)
		if err != nil {
			return err
		}
		if art != nil {
			track.CoverID = w.saveCover(path, *art)
		}
	}
	w.seen[key] = true
	// A returning file may still match its old metadata. Restore availability.
	needsSave := changed || !track.Available
	track.Available = true
	if w.options.OnTrack != nil {
		w.options.OnTrack(track, needsSave)
	}
	return nil
}

func (w *walker) saveCover(path string, art library.Artwork) string {
	if w.covers[art.ID] {
		return art.ID
	}
	if w.options.OnArtwork == nil {
		return ""
	}
	if err := w.options.OnArtwork(art); err != nil {
		w.issues = append(w.issues, fmt.Errorf("%s: no se pudo guardar la portada: %w", path, err))
		return ""
	}
	w.covers[art.ID] = true
	return art.ID
}
