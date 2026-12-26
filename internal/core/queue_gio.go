//go:build !wails

package core

import (
	"fmt"
	"slices"
)

func editQueueOrder(q *playQueue, expected []string, row int, action string) error {
	if !slices.Equal(expected, q.ids) || row < 0 || row >= len(q.ids) {
		return fmt.Errorf("La cola cambió. Selecciona la pista de nuevo.")
	}
	if q.mode.Shuffle {
		return fmt.Errorf("Desactiva el modo aleatorio antes de editar el orden.")
	}
	switch action {
	case "up", "down":
		other := row - 1
		if action == "down" {
			other = row + 1
		}
		if other < 0 || other >= len(q.ids) {
			return nil
		}
		q.ids[row], q.ids[other] = q.ids[other], q.ids[row]
		if q.at == row {
			q.at = other
		} else if q.at == other {
			q.at = row
		}
	case "remove":
		if row == q.at {
			return fmt.Errorf("No quites la pista actual; cambia a otra primero.")
		}
		q.ids = slices.Delete(q.ids, row, row+1)
		if row < q.at {
			q.at--
		}
	default:
		return fmt.Errorf("Acción desconocida")
	}
	q.ordered = slices.Clone(q.ids)
	return nil
}
func (s *LibraryService) NativeEditQueue(expected []string, row int, action string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return editQueueOrder(s.queue, expected, row, action)
}

func (s *LibraryService) NativePlayQueueSnapshot(expected []string, i int, id string) error {
	s.mu.Lock()
	if !slices.Equal(s.queue.ids, expected) || i < 0 || i >= len(expected) || expected[i] != id {
		s.mu.Unlock()
		return fmt.Errorf("Cola actualizada; selecciona otra vez.")
	}
	old := s.queue.at
	s.queue.at = i
	s.mu.Unlock()
	if e := s.playTrackWithoutQueueChange(id); e != nil {
		s.mu.Lock()
		if slices.Equal(s.queue.ids, expected) && s.queue.at == i {
			s.queue.at = old
		}
		s.mu.Unlock()
		return e
	}
	return nil
}
func (s *LibraryService) NativeQueueViewState() (shuffle bool, at, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queue.mode.Shuffle, s.queue.at, len(s.queue.ids)
}

func (s *LibraryService) NativeQueueSnapshot() ([]string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.queue.ids...), s.queue.at
}

// NativeQueueSnapshotChanged avoids cloning the queue after unrelated audio
// commands. A library refresh can force regeneration of the presentation.
func (s *LibraryService) NativeQueueSnapshotChanged(known []string, force bool) ([]string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !force && slices.Equal(known, s.queue.ids) {
		return nil, false
	}
	return slices.Clone(s.queue.ids), true
}
