package scanner_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"musica-nativa/internal/backend/internal/testkit"
	"musica-nativa/internal/backend/scanner"
	"musica-nativa/internal/domain/library"
	"musica-nativa/internal/testsupport"
)

func TestScanRootsFindsSupportedFilesAndUsesFallbackMetadata(t *testing.T) {
	root := t.TempDir()
	paths := []string{
		filepath.Join(root, "album", "song.mp3"),
		filepath.Join(root, "album", "second.FLAC"),
		filepath.Join(root, "cover.png"),
	}
	for _, path := range paths {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("not a real audio file"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var progress []library.Track
	tracks, issues := scanner.ScanRoots(context.Background(), []string{root}, scanner.ScanOptions{OnTrack: func(track library.Track, _ bool) {
		progress = append(progress, track)
	}})
	if len(issues) != 0 {
		t.Fatalf("ScanRoots returned issues: %v", issues)
	}
	if len(tracks) != 2 || len(progress) != 2 {
		t.Fatalf("found %d tracks and %d progress updates, want 2", len(tracks), len(progress))
	}
	for _, track := range tracks {
		if track.Title == "" || track.Artist != "Artista desconocido" || track.Album != "Sencillos" {
			t.Errorf("unexpected fallback metadata: %+v", track)
		}
		if track.ID == "" || track.DurationSeconds != 0 {
			t.Errorf("unexpected identity or duration defaults: %+v", track)
		}
	}
}

func TestScanRootsRoundsDurationUpAndClosesAudioFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "partial.WAV")
	if err := testsupport.WriteSilentWAV(path, 8000, 8001); err != nil {
		t.Fatal(err)
	}
	tracks, issues := scanner.ScanRoots(t.Context(), []string{root}, scanner.ScanOptions{})
	if len(issues) != 0 || len(tracks) != 1 || tracks[0].DurationSeconds != 2 {
		t.Fatalf("expected a 2-second track, got %+v with issues %v", tracks, issues)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("file still open after duration scan: %v", err)
	}
}

func TestScanRootsReportsMissingFolderAndContinues(t *testing.T) {
	root := t.TempDir()
	trackPath := filepath.Join(root, "keep.wav")
	if err := os.WriteFile(trackPath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	tracks, issues := scanner.ScanRoots(context.Background(), []string{filepath.Join(root, "gone"), root}, scanner.ScanOptions{})
	if len(tracks) != 1 {
		t.Fatalf("found %d tracks, want 1", len(tracks))
	}
	if len(issues) == 0 {
		t.Fatal("expected a missing folder issue")
	}
}

func TestScanRootsHandsOverEachDistinctCoverOnce(t *testing.T) {
	root := t.TempDir()
	albumArt := testkit.PNG("album art")
	singleArt := testkit.PNG("single art")
	testkit.WriteTaggedMP3(t, filepath.Join(root, "album", "01.mp3"), "Uno", albumArt)
	testkit.WriteTaggedMP3(t, filepath.Join(root, "album", "02.mp3"), "Dos", albumArt)
	testkit.WriteTaggedMP3(t, filepath.Join(root, "single.mp3"), "Tres", singleArt)
	testkit.WriteTaggedMP3(t, filepath.Join(root, "plain.mp3"), "Cuatro", nil)

	var saved []library.Artwork
	tracks, issues := scanner.ScanRoots(context.Background(), []string{root}, scanner.ScanOptions{
		OnArtwork: func(art library.Artwork) error {
			saved = append(saved, art)
			return nil
		},
	})
	if len(issues) != 0 {
		t.Fatalf("ScanRoots returned issues: %v", issues)
	}
	if len(saved) != 2 {
		t.Fatalf("handed over %d covers, want 2 distinct covers", len(saved))
	}
	for _, art := range saved {
		if art.ID == "" || art.MIME != "image/png" {
			t.Errorf("cover = id %q, mime %q; want an id and image/png", art.ID, art.MIME)
		}
		if !bytes.Equal(art.Data, albumArt) && !bytes.Equal(art.Data, singleArt) {
			t.Errorf("cover bytes do not match either embedded picture")
		}
	}

	byTitle := make(map[string]library.Track)
	for _, track := range tracks {
		byTitle[track.Title] = track
	}
	if byTitle["Uno"].CoverID == "" || byTitle["Uno"].CoverID != byTitle["Dos"].CoverID {
		t.Errorf("album tracks should share one cover: %q and %q", byTitle["Uno"].CoverID, byTitle["Dos"].CoverID)
	}
	if byTitle["Tres"].CoverID == "" || byTitle["Tres"].CoverID == byTitle["Uno"].CoverID {
		t.Errorf("single should have its own cover, got %q", byTitle["Tres"].CoverID)
	}
	if byTitle["Cuatro"].CoverID != "" {
		t.Errorf("track without artwork got cover %q", byTitle["Cuatro"].CoverID)
	}
}

func TestScanRootsReusesKnownTrackUntilFileChanges(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "song.mp3")
	testkit.WriteTaggedMP3(t, path, "Uno", nil)
	modified := time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	first, issues := scanner.ScanRoots(context.Background(), []string{root}, scanner.ScanOptions{})
	if len(issues) != 0 || len(first) != 1 || first[0].Title != "Uno" {
		t.Fatalf("first scan = %+v, issues %v", first, issues)
	}
	known := map[string]library.Track{scanner.PathKey(path): first[0]}

	// Same size and modification time: the catalog entry is trusted.
	testkit.WriteTaggedMP3(t, path, "Dos", nil)
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	unchanged, _ := scanner.ScanRoots(context.Background(), []string{root}, scanner.ScanOptions{Known: known})
	if len(unchanged) != 1 || unchanged[0].Title != "Uno" {
		t.Fatalf("unchanged file was read again: %+v", unchanged)
	}

	// A new modification time means the tags must be read again.
	later := modified.Add(time.Hour)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	changed, _ := scanner.ScanRoots(context.Background(), []string{root}, scanner.ScanOptions{Known: known})
	if len(changed) != 1 || changed[0].Title != "Dos" {
		t.Fatalf("changed file kept stale metadata: %+v", changed)
	}
}

func TestScanRootsReadsTrackAndDiscNumbers(t *testing.T) {
	root := t.TempDir()
	frames := testkit.TextFrame("TIT2", "Segunda parte")
	frames = append(frames, testkit.TextFrame("TRCK", "3/12")...)
	frames = append(frames, testkit.TextFrame("TPOS", "2/2")...)
	testkit.WriteID3File(t, filepath.Join(root, "song.mp3"), frames)

	tracks, issues := scanner.ScanRoots(context.Background(), []string{root}, scanner.ScanOptions{})
	if len(issues) != 0 {
		t.Fatalf("ScanRoots returned issues: %v", issues)
	}
	if len(tracks) != 1 || tracks[0].TrackNumber != 3 || tracks[0].DiscNumber != 2 {
		t.Fatalf("tracks = %+v; want track 3 on disc 2", tracks)
	}
}

func TestReadLyricsReturnsLyricsStoredInTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.mp3")
	uslt := append([]byte{3}, "spa"...) // UTF-8 text, Spanish
	uslt = append(uslt, 0)              // empty description
	uslt = append(uslt, "Primera línea\nSegunda"...)
	testkit.WriteID3File(t, path, append(testkit.TextFrame("TIT2", "Con letra"), testkit.ID3Frame("USLT", uslt)...))

	if got := scanner.ReadLyrics(path); got != "Primera línea\nSegunda" {
		t.Fatalf("lyrics = %q", got)
	}
	testkit.WriteTaggedMP3(t, path, "Sin letra", nil)
	if got := scanner.ReadLyrics(path); got != "" {
		t.Fatalf("lyrics of a file without them = %q; want none", got)
	}
}
