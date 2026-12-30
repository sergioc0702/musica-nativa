package queue

import (
	"reflect"
	"testing"
)

func TestNativeQueueEditingPreservesCurrentOccurrence(t *testing.T) {
	q := New()
	q.Set([]string{"a", "b", "a", "c"}, 2)
	if err := q.Edit([]string{"a", "b", "a", "c"}, 0, "down"); err != nil {
		t.Fatal(err)
	}
	if q.at != 2 || !reflect.DeepEqual(q.ids, []string{"b", "a", "a", "c"}) {
		t.Fatalf("%v at %d", q.ids, q.at)
	}
	if err := q.Edit([]string{"b", "a", "a", "c"}, 2, "remove"); err == nil {
		t.Fatal("removed current song")
	}
	if err := q.Edit([]string{"b", "a", "a", "c"}, 2, "down"); err != nil {
		t.Fatal(err)
	}
	if q.at != 3 || !reflect.DeepEqual(q.ids, []string{"b", "a", "c", "a"}) {
		t.Fatalf("%v at %d", q.ids, q.at)
	}
	if err := q.Edit([]string{"b", "a", "a", "c"}, 0, "remove"); err == nil {
		t.Fatal("accepted stale queue")
	}
	if err := q.Edit([]string{"b", "a", "c", "a"}, 0, "remove"); err != nil {
		t.Fatal(err)
	}
	if q.at != 2 || !reflect.DeepEqual(q.ids, []string{"a", "c", "a"}) {
		t.Fatalf("%v at %d", q.ids, q.at)
	}
}
