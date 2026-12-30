package lyrics

import (
	"context"
	"strconv"
	"strings"
	"time"

	"musica-nativa/internal/backend/lyricsfile"
	"musica-nativa/internal/backend/scanner"
	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/domain/lyrics"
)

type Lyrics = lyrics.Document

// lyricsRetryAfter is how long LRCLIB is not asked again for a song it had
// no lyrics for. "Buscar de nuevo" asks right away.
const lyricsRetryAfter = 7 * 24 * time.Hour

const (
	lyricsNotFound = "No encontramos la letra de esta canción."
	lyricsOffline  = "La búsqueda de letras en internet está apagada en Ajustes."
	lyricsNoLink   = "No se pudo buscar la letra en internet: revisa tu conexión."
)

func notFound(local Lyrics, message string) Lyrics {
	if local.Found {
		return local
	}
	return Lyrics{Lines: []lyrics.Line{}, Message: message}
}

// Lyrics finds the lyrics of a track. Lyrics added in the app come first,
// then the song's own (.lrc next to it, then its tags), then LRCLIB. Lyrics
// without times are only used when nothing synced turns up.
func (s *Editor) Lyrics(trackID string) (Lyrics, error) {
	return s.lyricsForTrack(trackID, true)
}

func (s *Editor) lyricsForTrack(trackID string, allowOnline bool) (Lyrics, error) {
	ctx := context.Background()
	track, err := s.store.LookupTrack(trackID)
	if err != nil {
		return Lyrics{}, err
	}
	stored, hasStored, err := s.store.StoredLyrics(ctx, trackID)
	if err != nil {
		return Lyrics{}, err
	}
	if hasStored && stored.Source == "manual" {
		return lyrics.From("manual", stored.Text, stored.Instrumental), nil
	}
	var local Lyrics
	for _, own := range []struct{ source, text string }{
		{"lrc", lyricsfile.ReadSidecar(track.Path)},
		{"tags", scanner.ReadLyrics(track.Path)},
	} {
		if strings.TrimSpace(own.text) == "" {
			continue
		}
		result := lyrics.From(own.source, own.text, false)
		if result.Synced {
			return result, nil
		}
		if !local.Found {
			local = result
		}
	}
	if hasStored && stored.Source == "lrclib" {
		result := lyrics.From("lrclib", stored.Text, stored.Instrumental)
		if result.Synced || result.Instrumental || !local.Found {
			return result, nil
		}
		return local, nil
	}
	if hasStored && stored.Source == "none" && time.Since(stored.Checked) < lyricsRetryAfter {
		return notFound(local, lyricsNotFound), nil
	}
	if !allowOnline || !s.LyricsOnline() {
		return notFound(local, lyricsOffline), nil
	}
	persist := func(next storage.StoredLyric) (Lyrics, bool) {
		saved, err := s.store.SaveBatchLyrics(ctx, trackID, stored, hasStored, next)
		if err != nil || saved {
			return Lyrics{}, false
		}
		// A manual edit or a background search won the race. Prefer its result
		// instead of overwriting it with the old foreground request.
		current, exists, err := s.store.StoredLyrics(ctx, trackID)
		if err != nil || !exists || current.Source == "none" {
			return Lyrics{}, false
		}
		chosen := lyrics.From(current.Source, current.Text, current.Instrumental)
		if current.Source != "manual" && !chosen.Synced && !chosen.Instrumental && local.Found {
			return local, true
		}
		return chosen, true
	}
	record, ok, err := s.lrclib.find(ctx, track)
	if err != nil {
		return notFound(local, lyricsNoLink), nil
	}
	if !ok {
		if chosen, ok := persist(storage.StoredLyric{Source: "none", Checked: time.Now()}); ok {
			return chosen, nil
		}
		return notFound(local, lyricsNotFound), nil
	}
	text := record.SyncedLyrics
	if strings.TrimSpace(text) == "" {
		text = record.PlainLyrics
	}
	if chosen, ok := persist(storage.StoredLyric{Source: "lrclib", Text: text, Instrumental: record.Instrumental, Checked: time.Now()}); ok {
		return chosen, nil
	}
	result := lyrics.From("lrclib", text, record.Instrumental)
	if !result.Synced && !result.Instrumental && local.Found {
		return local, nil
	}
	return result, nil
}

// SaveLyrics keeps lyrics typed or loaded in the app for a track, plain or
// LRC. Empty text removes them, and the track's other lyrics come back.
func (s *Editor) SaveLyrics(trackID, text string) (Lyrics, error) {
	ctx := context.Background()
	if strings.TrimSpace(text) == "" {
		if err := s.store.DeleteStoredLyrics(ctx, trackID, "manual"); err != nil {
			return Lyrics{}, err
		}
		return s.Lyrics(trackID)
	}
	if _, err := s.store.LookupTrack(trackID); err != nil {
		return Lyrics{}, err
	}
	if err := s.store.SaveStoredLyrics(ctx, trackID, storage.StoredLyric{Source: "manual", Text: text, Checked: time.Now()}); err != nil {
		return Lyrics{}, err
	}
	return lyrics.From("manual", text, false), nil
}

// SearchLyricsAgain forgets what LRCLIB answered before and asks again.
func (s *Editor) SearchLyricsAgain(trackID string) (Lyrics, error) {
	if err := s.store.DeleteStoredLyrics(context.Background(), trackID, "lrclib", "none"); err != nil {
		return Lyrics{}, err
	}
	return s.Lyrics(trackID)
}

// LyricsOnline says whether lyrics are looked up on LRCLIB; it is on unless
// turned off in Ajustes.
func (s *Editor) LyricsOnline() bool {
	value, _ := s.store.Preference(context.Background(), "lyricsOnline", "true")
	return value != "false"
}

func (s *Editor) SetLyricsOnline(on bool) {
	_ = s.store.SetPreference(context.Background(), "lyricsOnline", strconv.FormatBool(on))
	if !on {
		s.CancelLyricsBatch()
	}
}

func (s *Editor) LocalLyrics(id string) (Lyrics, error) { return s.lyricsForTrack(id, false) }

func (s *Editor) ExportLyrics(path, text string) error {
	return lyricsfile.WriteFile(path, text)
}
