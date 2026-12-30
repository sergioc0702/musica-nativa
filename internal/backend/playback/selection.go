package playback

import (
	"context"
	"fmt"
	"math/rand/v2"

	"musica-nativa/internal/domain/library"
)

// playableIDs keeps duplicate tracks and translates the row index to its
// position after unavailable files have been filtered out.
func playableIDs(rows []library.Track, selected int) ([]string, int) {
	ids := make([]string, 0, len(rows))
	at := -1
	for i, track := range rows {
		if !track.Available {
			continue
		}
		if i == selected {
			at = len(ids)
		}
		ids = append(ids, track.ID)
	}
	return ids, at
}

func (s *Player) PlaySelection(rows []library.Track, selected int) error {
	if selected < 0 || selected >= len(rows) {
		return fmt.Errorf("selección de pista no válida")
	}
	ids, at := playableIDs(rows, selected)
	if at < 0 {
		return fmt.Errorf("no se encuentra el archivo: %s", rows[selected].Path)
	}
	return s.startSelection(ids, at, false)
}

func (s *Player) PlayMix(rows []library.Track, shuffle bool) error {
	ids, _ := playableIDs(rows, -1)
	if len(ids) == 0 {
		return fmt.Errorf("No hay canciones disponibles")
	}
	first := 0
	if shuffle {
		first = rand.IntN(len(ids))
	}
	return s.startSelection(ids, first, shuffle)
}

// Do not replace the previous queue if the selected file cannot be opened.
// Select by position, since the same ID may appear more than once.
func (s *Player) startSelection(ids []string, at int, shuffle bool) error {
	track, err := s.store.LookupTrack(ids[at])
	if err != nil {
		return err
	}
	if !track.Available {
		return fmt.Errorf("no se encuentra el archivo: %s", track.Path)
	}
	if err := s.player.Play(track.Path, 0); err != nil {
		return err
	}
	s.mu.Lock()
	s.queue.Set(ids, at)
	if shuffle {
		s.queue.SetShuffle(true)
	}
	s.mu.Unlock()
	if shuffle {
		_ = s.store.SetPreference(context.Background(), "shuffle", "true")
	}
	s.emitPlayback()
	return nil
}
