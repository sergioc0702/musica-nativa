package core

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"os"
	"strings"
	"time"

	"musica-nativa/internal/library"
)

type LyricsBatchProgress struct {
	Phase     string `json:"phase"`
	Total     int    `json:"total"`
	Processed int    `json:"processed"`
	Synced    int    `json:"synced"`
	Kept      int    `json:"kept"`
	Pending   int    `json:"pending"`
	Errors    int    `json:"errors"`
	Message   string `json:"message,omitempty"`
}

type batchResult int

const (
	batchFound batchResult = iota
	batchKept
	batchPending
)

const lyricsBatchInterval = time.Second

// The batch only runs when explicitly requested. It neither changes audio files
// nor sends audio or file paths to the lyrics service.
func (s *LibraryService) StartLyricsBatch() (LyricsBatchProgress, error) {
	s.lyricsBatchMu.Lock()
	defer s.lyricsBatchMu.Unlock()
	if s.lyricsBatchClosed {
		return s.lyricsBatch, fmt.Errorf("la aplicación se está cerrando")
	}
	if s.lyricsBatchCancel != nil {
		return s.lyricsBatch, nil
	}
	if !s.LyricsOnline() {
		return s.lyricsBatch, fmt.Errorf("activa la búsqueda de letras en internet")
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.lyricsBatchCancel, s.lyricsBatchDone = cancel, done
	s.lyricsBatch = LyricsBatchProgress{Phase: "running"}
	go s.runLyricsBatch(ctx, done)
	return s.lyricsBatch, nil
}
func (s *LibraryService) LyricsBatchStatus() LyricsBatchProgress {
	s.lyricsBatchMu.Lock()
	defer s.lyricsBatchMu.Unlock()
	p := s.lyricsBatch
	if p.Phase == "" {
		p.Phase = "idle"
	}
	return p
}
func (s *LibraryService) CancelLyricsBatch() LyricsBatchProgress {
	s.lyricsBatchMu.Lock()
	defer s.lyricsBatchMu.Unlock()
	if s.lyricsBatchCancel != nil {
		s.lyricsBatch.Phase = "cancelling"
		s.lyricsBatchCancel()
	}
	return s.lyricsBatch
}
func (s *LibraryService) stopLyricsBatch() {
	s.lyricsBatchMu.Lock()
	s.lyricsBatchClosed = true
	if s.lyricsBatchCancel != nil {
		s.lyricsBatchCancel()
	}
	done := s.lyricsBatchDone
	s.lyricsBatchMu.Unlock()
	if done != nil {
		<-done
	}
}
func (s *LibraryService) runLyricsBatch(ctx context.Context, done chan struct{}) {
	finishPhase := "complete"
	message := ""
	defer func() {
		s.lyricsBatchMu.Lock()
		if ctx.Err() != nil {
			finishPhase = "cancelled"
		}
		s.lyricsBatch.Phase = finishPhase
		s.lyricsBatch.Message = message
		if s.lyricsBatchCancel != nil {
			s.lyricsBatchCancel()
		}
		s.lyricsBatchCancel = nil
		close(done)
		s.lyricsBatchMu.Unlock()
	}()
	tracks, err := s.store.Tracks(ctx, "")
	if err != nil {
		finishPhase = "error"
		message = "No se pudo leer la biblioteca."
		return
	}
	s.lyricsBatchMu.Lock()
	for _, track := range tracks {
		if track.Available {
			s.lyricsBatch.Total++
		}
	}
	s.lyricsBatchMu.Unlock()
	client := *s.lrclib
	// One HTTP request per second, including fallbacks, and context cancellation.
	var next time.Time
	client.beforeRequest = func(ctx context.Context) error {
		if delay := time.Until(next); delay > 0 {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
		next = time.Now().Add(lyricsBatchInterval)
		return ctx.Err()
	}
	for _, track := range tracks {
		if ctx.Err() != nil {
			return
		}
		if !track.Available {
			continue
		}
		result, err := s.batchLookupTrack(ctx, &client, track)
		if ctx.Err() != nil {
			return
		}
		s.lyricsBatchMu.Lock()
		s.lyricsBatch.Processed++
		if err != nil {
			s.lyricsBatch.Errors++
		} else {
			switch result {
			case batchFound:
				s.lyricsBatch.Synced++
			case batchKept:
				s.lyricsBatch.Kept++
			case batchPending:
				s.lyricsBatch.Pending++
			}
		}
		s.lyricsBatchMu.Unlock()
		// Do not repeatedly hit an unavailable or rate-limited external service.
		if err != nil {
			finishPhase = "error"
			message = "La búsqueda se detuvo por un error de conexión o almacenamiento. Puedes volver a intentarlo."
			return
		}
	}
}

// A strict batch comparison retains full edition names, unlike the more
// permissive interactive search. Incorrect or incomplete metadata stays pending.
func batchRecordMatches(record lrclibRecord, track library.Track) bool {
	if track.DurationSeconds <= 0 || record.Duration <= 0 || math.Abs(record.Duration-float64(track.DurationSeconds)) > 3 {
		return false
	}
	title, artist := normalizeName(track.Title), normalizeName(mainArtist(track.Artist))
	if title == "" || artist == "" || normalizeName(record.TrackName) != title || normalizeName(mainArtist(record.ArtistName)) != artist {
		return false
	}
	if record.Instrumental {
		return true
	}
	parsed := lyricsFrom("lrclib", record.SyncedLyrics, false)
	if !parsed.Synced || len(parsed.Lines) == 0 {
		return false
	}
	visible := false
	for _, line := range parsed.Lines {
		if line.TimeMs > int64(track.DurationSeconds+3)*1000 {
			return false
		}
		if strings.TrimSpace(line.Text) != "" {
			visible = true
		}
	}
	return visible
}
func (c *lrclibClient) findBatch(ctx context.Context, track library.Track) (lrclibRecord, bool, error) {
	if track.DurationSeconds <= 0 || normalizeName(mainArtist(track.Artist)) == "" || normalizeName(track.Title) == "" {
		return lrclibRecord{}, false, nil
	}
	var exact lrclibRecord
	ok, err := c.request(ctx, "/api/get", url.Values{"track_name": {track.Title}, "artist_name": {track.Artist}, "album_name": {track.Album}, "duration": {fmt.Sprint(track.DurationSeconds)}}, &exact)
	if err != nil {
		return lrclibRecord{}, false, err
	}
	if ok && batchRecordMatches(exact, track) {
		return exact, true, nil
	}
	var candidates []lrclibRecord
	ok, err = c.request(ctx, "/api/search", url.Values{"track_name": {track.Title}, "artist_name": {track.Artist}}, &candidates)
	if err != nil || !ok {
		return lrclibRecord{}, false, err
	}
	bestDiff := math.Inf(1)
	var best lrclibRecord
	for _, record := range candidates {
		if !batchRecordMatches(record, track) {
			continue
		}
		diff := math.Abs(record.Duration - float64(track.DurationSeconds))
		if diff < bestDiff {
			best, bestDiff = record, diff
		}
	}
	return best, !math.IsInf(bestDiff, 1), nil
}

func (s *LibraryService) batchLookupTrack(ctx context.Context, client *lrclibClient, track library.Track) (batchResult, error) {
	if err := ctx.Err(); err != nil {
		return batchPending, err
	}
	stored, hasStored, err := s.store.StoredLyrics(ctx, track.ID)
	if err != nil {
		return batchPending, err
	}
	if hasStored && stored.Source == "manual" {
		return batchKept, nil
	}
	if hasStored && stored.Source == "lrclib" {
		lyrics := lyricsFrom("lrclib", stored.Text, stored.Instrumental)
		if lyrics.Synced || lyrics.Instrumental {
			return batchKept, nil
		}
	}
	if _, err := os.Stat(track.Path); err != nil {
		return batchPending, nil
	}
	for _, text := range []string{readSidecarLyrics(track.Path), library.ReadLyrics(track.Path)} {
		if _, synced := parseLyrics(text); synced {
			return batchKept, nil
		}
	}
	if hasStored && time.Since(stored.Checked) < lyricsRetryAfter {
		return batchPending, nil
	}
	if track.DurationSeconds <= 0 || normalizeName(mainArtist(track.Artist)) == "" || normalizeName(track.Title) == "" {
		return batchPending, nil
	}
	record, ok, err := client.findBatch(ctx, track)
	if err != nil {
		return batchPending, err
	}
	if err := ctx.Err(); err != nil {
		return batchPending, err
	}
	next := stored
	next.Checked = time.Now()
	if ok {
		next = storedLyrics{Source: "lrclib", Text: record.SyncedLyrics, Instrumental: record.Instrumental, Checked: time.Now()}
	} else if !hasStored {
		next.Source = "none"
	}
	saved, err := s.store.saveBatchLyrics(ctx, track.ID, stored, hasStored, next)
	if err != nil {
		return batchPending, err
	}
	if !saved {
		return batchKept, nil
	} // another operation changed this track
	if ok && !record.Instrumental {
		return batchFound, nil
	}
	if ok && record.Instrumental {
		return batchKept, nil
	}
	return batchPending, nil
}

// saveBatchLyrics is a compare-and-swap with the value read before the network
// request. It never replaces manual text or results changed during the request.
func (s *Store) saveBatchLyrics(ctx context.Context, trackID string, before storedLyrics, hadBefore bool, next storedLyrics) (bool, error) {
	if hadBefore {
		res, err := s.db.ExecContext(ctx, `UPDATE lyrics SET source=?,text=?,instrumental=?,checked_unix=? WHERE track_id=? AND source!='manual' AND source=? AND text=? AND instrumental=? AND checked_unix=?`, next.Source, next.Text, next.Instrumental, next.Checked.Unix(), trackID, before.Source, before.Text, before.Instrumental, before.Checked.Unix())
		if err != nil {
			return false, err
		}
		rows, err := res.RowsAffected()
		return rows > 0, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO lyrics(track_id,source,text,instrumental,checked_unix) VALUES(?,?,?,?,?) ON CONFLICT(track_id) DO NOTHING`, trackID, next.Source, next.Text, next.Instrumental, next.Checked.Unix())
	if err != nil {
		return false, err
	}
	rows, err := res.RowsAffected()
	return rows > 0, err
}
