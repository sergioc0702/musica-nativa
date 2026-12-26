//go:build !wails

package core

import (
	"testing"
)

func TestNativeQueue(t *testing.T) {
	s := NewLibraryService(nil, nil)
	s.SetQueue([]string{"a", "b", "c"}, 1)
	ids, i := s.NativeQueueSnapshot()
	ids[0] = "x"
	if i != 1 || s.queue.ids[0] != "a" {
		t.Fatal(ids, i)
	}
}

func TestNativeQueueBoundaryRejectsInvalidSelection(t *testing.T) {
	s := NewLibraryService(nil, nil)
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
		if err := s.NativePlayQueueSnapshot(c.ids, c.index, c.id); err == nil {
			t.Fatalf("accepted invalid selection %+v", c)
		}
		_, at := s.NativeQueueSnapshot()
		if at != 1 {
			t.Fatal("rejected selection mutated queue", at)
		}
	}
}
func TestNativeQueueSnapshotUnchangedDoesNotAllocate(t *testing.T) {
	s := NewLibraryService(nil, nil)
	s.SetQueue([]string{"a", "b", "a"}, 1)
	known, _ := s.NativeQueueSnapshot()
	if ids, ok := s.NativeQueueSnapshotChanged(known, false); ok || ids != nil {
		t.Fatal("unchanged queue allocated")
	}
	if allocations := testing.AllocsPerRun(100, func() { s.NativeQueueSnapshotChanged(known, false) }); allocations != 0 {
		t.Fatal("unchanged queue allocated", allocations)
	}
	s.SetQueue([]string{"a", "a", "b"}, 1)
	if ids, ok := s.NativeQueueSnapshotChanged(known, false); !ok || len(ids) != 3 || ids[1] != "a" {
		t.Fatal("changed queue was not returned")
	}
	if _, ok := s.NativeQueueSnapshotChanged([]string{"a", "a", "b"}, true); !ok {
		t.Fatal("forced metadata refresh ignored")
	}
}
