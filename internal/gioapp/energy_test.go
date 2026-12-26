//go:build !wails

package gioapp

import (
	"fmt"
	"musica-nativa/internal/core"
	"testing"
)

func energyQueueUI(n int) *ui {
	tracks := make([]song, n)
	ids := make([]string, n)
	byID := make(map[string]song, n)
	for i := range tracks {
		id := fmt.Sprint(i)
		tracks[i] = song{ID: id, Path: id, Title: id, Available: true}
		ids[i] = id
		byID[id] = tracks[i]
	}
	svc := core.NewLibraryService(nil, nil)
	svc.SetQueue(ids, 0)
	u := &ui{bridge: &bridge{service: svc, playbackSource: func() PlaybackState { return PlaybackState{Path: ids[0]} }}, byID: byID, queueDirty: true}
	u.library.Tracks = tracks
	u.nativePlaybackSnapshot()
	return u
}
func TestNativeVolumeUpdateDoesNotRebuildQueue(t *testing.T) {
	u := energyQueueUI(1000)
	original := &u.queue[0]
	alloc := testing.AllocsPerRun(100, func() { u.changed.Store(true); u.nativePlaybackSnapshot() })
	if &u.queue[0] != original || alloc != 0 {
		t.Fatalf("unchanged audio command rebuilt queue: %g allocs", alloc)
	}
}
func TestNativeNavigationReleasesUnusedCollection(t *testing.T) {
	u := energyQueueUI(20)
	u.navigate("Álbumes")
	if len(u.groups) == 0 {
		t.Fatal("fixture has no groups")
	}
	u.navigate("Canciones")
	if u.groups != nil {
		t.Fatal("hidden collection retained every track")
	}
}
func BenchmarkNativeUnchangedQueueAfterCommand(b *testing.B) {
	u := energyQueueUI(10000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		u.changed.Store(true)
		u.nativePlaybackSnapshot()
	}
}
func TestNativeStoppedPlaybackClearsCachedTrack(t *testing.T) {
	u := energyQueueUI(20)
	u.playbackSource = func() PlaybackState { return PlaybackState{} }
	u.queueDirty = true
	_, cur := u.nativePlaybackSnapshot()
	if cur.ID != "" {
		t.Fatalf("stopped playback retained previous track: %s", cur.ID)
	}
}
