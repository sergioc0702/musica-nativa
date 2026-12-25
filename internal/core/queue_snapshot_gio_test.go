//go:build gio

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
