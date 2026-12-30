// Package queue manages playback order and cursor positions.
// Its owner serializes access. No operation needs audio, storage or UI.
package queue

import (
	"math/rand/v2"
	"slices"

	"musica-nativa/internal/domain/playback"
)

type Mode = playback.Mode

const (
	RepeatOff = playback.RepeatOff
	RepeatAll = playback.RepeatAll
	RepeatOne = playback.RepeatOne
)

// Queue keeps the playback order (ids) and the original order (ordered).
// The cursor identifies one occurrence, even if the same song appears twice.
type Queue struct {
	ids     []string
	ordered []string
	at      int
	gap     int // If at == -1, the current file left the catalog. Next starts at gap.
	mode    Mode
	shuffle func(n int, swap func(i, j int))
}

func New() *Queue {
	return &Queue{mode: Mode{Repeat: RepeatOff}, shuffle: rand.Shuffle}
}

// Set replaces the queue, starting at startAt.
func (q *Queue) Set(ids []string, startAt int) {
	if startAt < 0 || startAt >= len(ids) {
		startAt = 0
	}
	q.ordered = slices.Clone(ids)
	q.ids = slices.Clone(ids)
	q.at, q.gap = startAt, 0
	if q.mode.Shuffle {
		q.mix()
	}
}

// Retain filters both play orders without losing the current occurrence of a repeated track.
// If that occurrence disappears, the player may finish the open file.
func (q *Queue) Retain(visible map[string]bool) {
	keepBefore := 0
	boundary := q.at
	if boundary < 0 {
		boundary = q.gap
	}
	for _, id := range q.ids[:min(boundary, len(q.ids))] {
		if visible[id] {
			keepBefore++
		}
	}
	if q.at >= 0 && q.at < len(q.ids) && visible[q.ids[q.at]] {
		q.at = keepBefore
	} else {
		q.at, q.gap = -1, keepBefore
	}
	hidden := func(id string) bool { return !visible[id] }
	q.ids = slices.DeleteFunc(q.ids, hidden)
	q.ordered = slices.DeleteFunc(q.ordered, hidden)
}

// Add puts a song at the end of the queue.
func (q *Queue) Add(id string) {
	q.ids = append(q.ids, id)
	q.ordered = append(q.ordered, id)
}

// Index is where id is in the play order, or -1.
func (q *Queue) Index(id string) int { return slices.Index(q.ids, id) }

func (q *Queue) SetShuffle(on bool) {
	if on == q.mode.Shuffle {
		return
	}
	q.mode.Shuffle = on
	if on {
		q.ordered = slices.Clone(q.ids)
		q.mix()
		return
	}
	current := q.current()
	q.ids = slices.Clone(q.ordered)
	q.at = q.Index(current)
	if q.at < 0 {
		q.gap = 0
	}
}

func (q *Queue) current() string {
	if q.at < 0 || q.at >= len(q.ids) {
		return ""
	}
	return q.ids[q.at]
}

// mix shuffles the songs and puts the one playing now first, so every other
// song is still ahead of it.
func (q *Queue) mix() {
	if len(q.ids) == 0 {
		return
	}
	if q.at < 0 {
		q.shuffle(len(q.ids), func(i, j int) { q.ids[i], q.ids[j] = q.ids[j], q.ids[i] })
		q.gap = 0
		return
	}
	current := q.ids[q.at]
	rest := make([]string, 0, len(q.ids)-1)
	rest = append(rest, q.ids[:q.at]...)
	rest = append(rest, q.ids[q.at+1:]...)
	q.shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	q.ids = append([]string{current}, rest...)
	q.at = 0
}

// Order lists the queue positions to try, one after another, to move a song
// in direction (1 or -1); the caller skips songs it cannot play. ended means
// the song finished on its own, the only time repeat-one plays it again.
func (q *Queue) Order(direction int, ended bool) []int {
	n := len(q.ids)
	if n == 0 {
		return nil
	}
	if ended && q.mode.Repeat == RepeatOne && q.at >= 0 {
		return []int{q.at}
	}
	start := q.at
	if start < 0 {
		start = q.gap
		if direction > 0 {
			start--
		}
	}
	positions := make([]int, 0, n)
	for step := 1; step <= n; step++ {
		index := start + direction*step
		if q.mode.Repeat == RepeatAll {
			index = ((index % n) + n) % n
		} else if index < 0 || index >= n {
			break
		}
		positions = append(positions, index)
	}
	return positions
}

func (q *Queue) Len() int                { return len(q.ids) }
func (q *Queue) Position() int           { return q.at }
func (q *Queue) Mode() Mode              { return q.mode }
func (q *Queue) SetRepeat(repeat string) { q.mode.Repeat = repeat }

// Snapshot returns a copy that the caller can retain across edits.
func (q *Queue) Snapshot() []string        { return slices.Clone(q.ids) }
func (q *Queue) Matches(ids []string) bool { return slices.Equal(q.ids, ids) }

// Select moves to an occurrence. The value -1 restores the gap left
// by a removed file if the attempted playback failed.
func (q *Queue) Select(index int) string {
	if index >= -1 && index < len(q.ids) {
		q.at = index
	}
	return q.current()
}
