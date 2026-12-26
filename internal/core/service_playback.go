package core

import (
	"context"
	"fmt"
	"musica-nativa/internal/library"
)

func (s *LibraryService) SetQueue(trackIDs []string, startAt int) {
	s.mu.Lock()
	s.queue.set(trackIDs, startAt)
	s.mu.Unlock()
}

func (s *LibraryService) AddToQueue(trackID string) error {
	if _, err := s.trackByID(trackID); err != nil {
		return err
	}
	s.mu.Lock()
	s.queue.add(trackID)
	s.mu.Unlock()
	return nil
}

func (s *LibraryService) Queue() ([]library.Track, error) {
	s.mu.Lock()
	ids := append([]string(nil), s.queue.ids...)
	s.mu.Unlock()
	return s.store.TracksByIDs(context.Background(), ids)
}

func (s *LibraryService) PlayTrack(trackID string) error {
	track, err := s.trackByID(trackID)
	if err != nil {
		return err
	}
	if !track.Available {
		return fmt.Errorf("no se encuentra el archivo: %s", track.Path)
	}
	s.mu.Lock()
	queued := s.queue.index(trackID) >= 0
	s.mu.Unlock()
	if !queued {
		// Without a queue from the interface, play through the whole library.
		tracks, _ := s.store.Tracks(context.Background(), "")
		ids := make([]string, 0, len(tracks))
		for _, item := range tracks {
			if item.Available {
				ids = append(ids, item.ID)
			}
		}
		s.mu.Lock()
		s.queue.set(ids, queueIndex(ids, trackID))
		s.mu.Unlock()
	}
	s.mu.Lock()
	if index := s.queue.index(trackID); index >= 0 {
		s.queue.at = index
	}
	s.mu.Unlock()
	if err := s.player.Play(track.Path, 0); err != nil {
		return err
	}
	s.emitPlayback()
	return nil
}

func queueIndex(queue []string, trackID string) int {
	for index, id := range queue {
		if id == trackID {
			return index
		}
	}
	return -1
}

func (s *LibraryService) TogglePlayback() PlaybackState {
	s.player.Toggle()
	s.emitPlayback()
	return s.player.State()
}

func (s *LibraryService) NextTrack() error { return s.stepQueue(1, false) }

func (s *LibraryService) PreviousTrack() error {
	state := s.player.State()
	if state.PositionMs > 3000 {
		s.player.SeekTo(0)
		s.emitPlayback()
		return nil
	}
	return s.stepQueue(-1, false)
}

// stepQueue plays the next playable song in direction (1 or -1). ended means
// the song finished on its own, which is when repeat-one plays it again.
func (s *LibraryService) stepQueue(direction int, ended bool) error {
	s.mu.Lock()
	if len(s.queue.ids) == 0 {
		s.mu.Unlock()
		return fmt.Errorf("la cola está vacía")
	}
	start := s.queue.at
	for _, index := range s.queue.order(direction, ended) {
		if index >= len(s.queue.ids) {
			break // the queue was replaced while a song was starting
		}
		s.queue.at = index
		id := s.queue.ids[index]
		s.mu.Unlock()
		err := s.playTrackWithoutQueueChange(id)
		if err == nil {
			return nil
		}
		s.mu.Lock()
	}
	if start < len(s.queue.ids) {
		s.queue.at = start
	}
	s.mu.Unlock()
	return fmt.Errorf("no hay otra canción disponible en esta dirección de la cola")
}

// PlayMode says whether the queue is shuffled and how it repeats.
func (s *LibraryService) PlayMode() PlayMode {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.mode
}

// SetShuffle mixes the songs after the current one, or puts them back in
// the order they were chosen in.
func (s *LibraryService) SetShuffle(on bool) PlayMode {
	s.mu.Lock()
	s.queue.setShuffle(on)
	mode := s.queue.mode
	s.mu.Unlock()
	_ = s.store.SetPreference(context.Background(), "shuffle", fmt.Sprint(on))
	return mode
}

// SetRepeat sets the repeat mode: "off", "all" or "one".
func (s *LibraryService) SetRepeat(repeat string) (PlayMode, error) {
	if repeat != RepeatOff && repeat != RepeatAll && repeat != RepeatOne {
		return s.PlayMode(), fmt.Errorf("modo de repetición desconocido: %q", repeat)
	}
	s.mu.Lock()
	s.queue.mode.Repeat = repeat
	mode := s.queue.mode
	s.mu.Unlock()
	_ = s.store.SetPreference(context.Background(), "repeat", repeat)
	return mode, nil
}

// loadPlayMode restores shuffle and repeat from the last session.
func (s *LibraryService) loadPlayMode(ctx context.Context) {
	shuffle, _ := s.store.Preference(ctx, "shuffle", "false")
	repeat, _ := s.store.Preference(ctx, "repeat", RepeatOff)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue.setShuffle(shuffle == "true")
	if repeat == RepeatAll || repeat == RepeatOne {
		s.queue.mode.Repeat = repeat
	}
}

func (s *LibraryService) playTrackWithoutQueueChange(id string) error {
	track, err := s.trackByID(id)
	if err != nil {
		return err
	}
	if !track.Available {
		return fmt.Errorf("no se encuentra el archivo")
	}
	if err := s.player.Play(track.Path, 0); err != nil {
		return err
	}
	s.emitPlayback()
	return nil
}

// SeekTo moves playback to positionMs; the interface calls it when the
// listener releases the position slider.
func (s *LibraryService) SeekTo(positionMs int64) PlaybackState {
	s.player.SeekTo(positionMs)
	s.emitPlayback()
	return s.player.State()
}
