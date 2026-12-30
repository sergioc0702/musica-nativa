package playback

import (
	"context"
	"testing"

	"musica-nativa/internal/backend/internal/testkit"
)

func TestQueueSnapshotDoesNotShareStorage(t *testing.T) {
	s := New(nil, nil)
	s.SetQueue([]string{"a", "b", "c"}, 1)
	ids, i := s.QueueSnapshot()
	ids[0] = "x"
	snapshot, _ := s.QueueSnapshot()
	if i != 1 || snapshot[0] != "a" {
		t.Fatal(ids, i)
	}
}

func TestNativeQueueBoundaryRejectsInvalidSelection(t *testing.T) {
	s := New(nil, nil)
	s.SetQueue([]string{"a", "b", "a"}, 1)
	for _, c := range []struct {
		ids   []string
		index int
		id    string
	}{
		{[]string{"a", "b", "a"}, -1, "a"},
		{[]string{"a", "b", "a"}, 3, "a"},
		{[]string{"a", "b", "a"}, 0, "b"},
		{[]string{"b", "a", "a"}, 1, "a"},
	} {
		if err := s.PlayQueueSnapshot(c.ids, c.index, c.id); err == nil {
			t.Fatalf("accepted invalid selection %+v", c)
		}
		_, at := s.QueueSnapshot()
		if at != 1 {
			t.Fatal("rejected selection mutated queue", at)
		}
	}
}

func TestNativeQueueSnapshotUnchangedDoesNotAllocate(t *testing.T) {
	s := New(nil, nil)
	s.SetQueue([]string{"a", "b", "a"}, 1)
	known, _ := s.QueueSnapshot()
	if ids, ok := s.QueueSnapshotChanged(known, false); ok || ids != nil {
		t.Fatal("unchanged queue allocated")
	}
	if allocations := testing.AllocsPerRun(100, func() { s.QueueSnapshotChanged(known, false) }); allocations != 0 {
		t.Fatal("unchanged queue allocated", allocations)
	}
	s.SetQueue([]string{"a", "a", "b"}, 1)
	if ids, ok := s.QueueSnapshotChanged(known, false); !ok || len(ids) != 3 || ids[1] != "a" {
		t.Fatal("changed queue was not returned")
	}
	if _, ok := s.QueueSnapshotChanged([]string{"a", "a", "b"}, true); !ok {
		t.Fatal("forced metadata refresh ignored")
	}
}

func TestPlayModeIsRemembered(t *testing.T) {
	store := testkit.OpenStore(t)
	service := New(store, newTestPlayer(&fakeOutputs{}))
	service.SetShuffle(true)
	if _, err := service.SetRepeat(RepeatOne); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetRepeat("sometimes"); err == nil {
		t.Fatal("SetRepeat accepted an unknown mode")
	}

	reopened := New(store, newTestPlayer(&fakeOutputs{}))
	reopened.loadPlayMode(context.Background())

	if got, want := reopened.PlayMode(), (PlayMode{Shuffle: true, Repeat: RepeatOne}); got != want {
		t.Fatalf("play mode = %+v; want %+v", got, want)
	}
}
