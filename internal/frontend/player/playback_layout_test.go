package player

import (
	"testing"

	"musica-nativa/internal/frontend/ui"
)

func TestNativeQueueHeaderUsesExactOccurrence(t *testing.T) {
	rows := []ui.Song{{ID: "a", Path: "path-a"}, {ID: "b", Path: "path-b"}, {ID: "a", Path: "path-a"}}
	got, at := nativeQueueHeaderTrack(rows, "path-a", 2, 3)
	if got.ID != "a" || at != 2 {
		t.Fatalf("picked wrong duplicate occurrence: %v %d", got, at)
	}
	_, at = nativeQueueHeaderTrack(rows, "path-a", 1, 3)
	if at != -1 {
		t.Fatal("reported stale queue position")
	}
}
