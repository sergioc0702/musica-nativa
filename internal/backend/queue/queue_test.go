package queue

import (
	"reflect"
	"testing"
)

// reverseShuffle stands in for rand.Shuffle so the tests know the order.
func reverseShuffle(n int, swap func(i, j int)) {
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		swap(i, j)
	}
}

func testQueue(ids []string, at int) *Queue {
	queue := New()
	queue.shuffle = reverseShuffle
	queue.Set(ids, at)
	return queue
}

func TestShuffleKeepsCurrentSongFirstAndEverySong(t *testing.T) {
	queue := testQueue([]string{"a", "b", "c", "d"}, 1)

	queue.SetShuffle(true)

	if want := []string{"b", "d", "c", "a"}; !reflect.DeepEqual(queue.ids, want) || queue.at != 0 {
		t.Fatalf("shuffled = %v at %d; want %v at 0", queue.ids, queue.at, want)
	}
}

func TestShuffleOffRestoresOrderAtCurrentSong(t *testing.T) {
	queue := testQueue([]string{"a", "b", "c", "d"}, 1)
	queue.SetShuffle(true)
	queue.at = 2 // now on "c"

	queue.SetShuffle(false)

	if want := []string{"a", "b", "c", "d"}; !reflect.DeepEqual(queue.ids, want) || queue.at != 2 {
		t.Fatalf("restored = %v at %d; want %v at 2", queue.ids, queue.at, want)
	}
}

func TestNewQueueIsShuffledWhileShuffleIsOn(t *testing.T) {
	queue := testQueue(nil, 0)
	queue.SetShuffle(true)

	queue.Set([]string{"a", "b", "c"}, 2)

	if want := []string{"c", "b", "a"}; !reflect.DeepEqual(queue.ids, want) || queue.at != 0 {
		t.Fatalf("queue = %v at %d; want %v at 0", queue.ids, queue.at, want)
	}
}

func TestSongAddedWhileShuffledStaysAfterShuffleOff(t *testing.T) {
	queue := testQueue([]string{"a", "b"}, 0)
	queue.SetShuffle(true)
	queue.Add("c")

	queue.SetShuffle(false)

	if want := []string{"a", "b", "c"}; !reflect.DeepEqual(queue.ids, want) {
		t.Fatalf("queue = %v; want %v", queue.ids, want)
	}
}

func TestRepeatOffStopsAtTheEnds(t *testing.T) {
	queue := testQueue([]string{"a", "b", "c"}, 2)
	if got := queue.Order(1, true); len(got) != 0 {
		t.Fatalf("after the last song = %v; want nothing", got)
	}
	queue.at = 0
	if got := queue.Order(-1, false); len(got) != 0 {
		t.Fatalf("before the first song = %v; want nothing", got)
	}
	queue.at = 1
	if got, want := queue.Order(1, false), []int{2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("next = %v; want %v", got, want)
	}
}

func TestRepeatAllWrapsAround(t *testing.T) {
	queue := testQueue([]string{"a", "b", "c"}, 2)
	queue.mode.Repeat = RepeatAll

	if got, want := queue.Order(1, true), []int{0, 1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after the last song = %v; want %v", got, want)
	}
	queue.at = 0
	if got, want := queue.Order(-1, false), []int{2, 1, 0}; !reflect.DeepEqual(got, want) {
		t.Fatalf("before the first song = %v; want %v", got, want)
	}
}

func TestRepeatOneReplaysOnlyWhenTheSongEnds(t *testing.T) {
	queue := testQueue([]string{"a", "b", "c"}, 1)
	queue.mode.Repeat = RepeatOne

	if got, want := queue.Order(1, true), []int{1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("song ended = %v; want %v", got, want)
	}
	if got, want := queue.Order(1, false), []int{2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("next pressed = %v; want %v", got, want)
	}
}
