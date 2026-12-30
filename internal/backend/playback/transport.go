package playback

import (
	"context"
	"fmt"
	"slices"
)

func (s *Player) PlayTrack(trackID string) error {
	track, err := s.store.LookupTrack(trackID)
	if err != nil {
		return err
	}
	if !track.Available {
		return fmt.Errorf("no se encuentra el archivo: %s", track.Path)
	}
	s.mu.Lock()
	queued := s.queue.Index(trackID) >= 0
	s.mu.Unlock()
	if !queued {
		// Without a queue from the interface, play through the whole library.
		tracks, _ := s.store.Tracks(context.Background(), "")
		ids, _ := playableIDs(tracks, -1)
		s.mu.Lock()
		s.queue.Set(ids, slices.Index(ids, trackID))
		s.mu.Unlock()
	}
	s.mu.Lock()
	if index := s.queue.Index(trackID); index >= 0 {
		s.queue.Select(index)
	}
	s.mu.Unlock()
	if err := s.player.Play(track.Path, 0); err != nil {
		return err
	}
	s.emitPlayback()
	return nil
}

func (s *Player) TogglePlayback() PlaybackState {
	s.player.Toggle()
	s.emitPlayback()
	return s.player.State()
}

func (s *Player) NextTrack() error { return s.stepQueue(1, false) }

func (s *Player) PreviousTrack() error {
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
func (s *Player) stepQueue(direction int, ended bool) error {
	s.mu.Lock()
	if s.queue.Len() == 0 {
		s.mu.Unlock()
		return fmt.Errorf("la cola está vacía")
	}
	start := s.queue.Position()
	for _, index := range s.queue.Order(direction, ended) {
		if index >= s.queue.Len() {
			break // the queue was replaced while a song was starting
		}
		id := s.queue.Select(index)
		s.mu.Unlock()
		err := s.playTrackWithoutQueueChange(id)
		if err == nil {
			return nil
		}
		s.mu.Lock()
	}
	if start < s.queue.Len() {
		s.queue.Select(start)
	}
	s.mu.Unlock()
	return fmt.Errorf("no hay otra canción disponible en esta dirección de la cola")
}

// PlayMode says whether the queue is shuffled and how it repeats.
func (s *Player) PlayMode() PlayMode {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.Mode()
}

// SetShuffle mixes the songs after the current one, or puts them back in
// the order they were chosen in.
func (s *Player) SetShuffle(on bool) PlayMode {
	s.mu.Lock()
	s.queue.SetShuffle(on)
	mode := s.queue.Mode()
	s.mu.Unlock()
	_ = s.store.SetPreference(context.Background(), "shuffle", fmt.Sprint(on))
	return mode
}

// SetRepeat sets the repeat mode: "off", "all" or "one".
func (s *Player) SetRepeat(repeat string) (PlayMode, error) {
	if repeat != RepeatOff && repeat != RepeatAll && repeat != RepeatOne {
		return s.PlayMode(), fmt.Errorf("modo de repetición desconocido: %q", repeat)
	}
	s.mu.Lock()
	s.queue.SetRepeat(repeat)
	mode := s.queue.Mode()
	s.mu.Unlock()
	_ = s.store.SetPreference(context.Background(), "repeat", repeat)
	return mode, nil
}

// loadPlayMode restores shuffle and repeat from the last session.
func (s *Player) loadPlayMode(ctx context.Context) {
	shuffle, _ := s.store.Preference(ctx, "shuffle", "false")
	repeat, _ := s.store.Preference(ctx, "repeat", RepeatOff)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue.SetShuffle(shuffle == "true")
	if repeat == RepeatAll || repeat == RepeatOne {
		s.queue.SetRepeat(repeat)
	}
}

func (s *Player) playTrackWithoutQueueChange(id string) error {
	track, err := s.store.LookupTrack(id)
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
func (s *Player) SeekTo(positionMs int64) PlaybackState {
	s.player.SeekTo(positionMs)
	s.emitPlayback()
	return s.player.State()
}

func (s *Player) Playback() PlaybackState { return s.player.State() }
