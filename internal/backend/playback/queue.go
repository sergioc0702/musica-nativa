package playback

import (
	"context"
	"fmt"

	"musica-nativa/internal/backend/queue"
	"musica-nativa/internal/domain/library"
)

type PlayMode = queue.Mode

const (
	RepeatOff = queue.RepeatOff
	RepeatAll = queue.RepeatAll
	RepeatOne = queue.RepeatOne
)

func (s *Player) SetQueue(trackIDs []string, startAt int) {
	s.mu.Lock()
	s.queue.Set(trackIDs, startAt)
	s.mu.Unlock()
}

func (s *Player) AddToQueue(trackID string) error {
	if _, err := s.store.LookupTrack(trackID); err != nil {
		return err
	}
	s.mu.Lock()
	s.queue.Add(trackID)
	s.mu.Unlock()
	return nil
}

func (s *Player) Queue() ([]library.Track, error) {
	s.mu.Lock()
	ids := s.queue.Snapshot()
	s.mu.Unlock()
	return s.store.TracksByIDs(context.Background(), ids)
}

func (s *Player) EditQueue(expected []string, row int, action string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.Edit(expected, row, action)
}

func (s *Player) PlayQueueSnapshot(expected []string, i int, id string) error {
	s.mu.Lock()
	if !s.queue.Matches(expected) || i < 0 || i >= len(expected) || expected[i] != id {
		s.mu.Unlock()
		return fmt.Errorf("Cola actualizada; selecciona otra vez.")
	}
	old := s.queue.Position()
	s.queue.Select(i)
	s.mu.Unlock()
	if e := s.playTrackWithoutQueueChange(id); e != nil {
		s.mu.Lock()
		if s.queue.Matches(expected) && s.queue.Position() == i {
			s.queue.Select(old)
		}
		s.mu.Unlock()
		return e
	}
	return nil
}

func (s *Player) QueueViewState() (shuffle bool, at, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.Mode().Shuffle, s.queue.Position(), s.queue.Len()
}

func (s *Player) QueueSnapshot() ([]string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.Snapshot(), s.queue.Position()
}

// QueueSnapshotChanged avoids cloning the queue after unrelated audio
// commands. A library refresh can force regeneration of the presentation.
func (s *Player) QueueSnapshotChanged(known []string, force bool) ([]string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !force && s.queue.Matches(known) {
		return nil, false
	}
	return s.queue.Snapshot(), true
}

func (s *Player) ToggleShuffle() { s.SetShuffle(!s.PlayMode().Shuffle) }

func (s *Player) CycleRepeat() error {
	next := RepeatOff
	switch s.PlayMode().Repeat {
	case RepeatOff:
		next = RepeatAll
	case RepeatAll:
		next = RepeatOne
	}
	_, err := s.SetRepeat(next)
	return err
}
