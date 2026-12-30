package window

import (
	"fmt"
	"testing"

	"musica-nativa/internal/backend"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func energyQueueUI(n int) *ui.State {
	tracks := make([]ui.Song, n)
	ids := make([]string, n)
	byID := make(map[string]ui.Song, n)
	for i := range tracks {
		id := fmt.Sprint(i)
		tracks[i] = ui.Song{ID: id, Path: id, Title: id, Available: true}
		ids[i] = id
		byID[id] = tracks[i]
	}
	svc := backend.NewLibraryService(nil, nil)
	svc.SetQueue(ids, 0)
	u := &ui.State{Bridge: &session.Bridge{Service: &fixtureService{Service: svc, playback: &ui.PlaybackState{Path: ids[0]}}}, ByID: byID, QueueDirty: true}
	u.Library.Tracks = tracks
	nativePlaybackSnapshot(u)
	return u
}

func TestNativeVolumeUpdateDoesNotRebuildQueue(t *testing.T) {
	u := energyQueueUI(1000)
	original := &u.Queue[0]
	alloc := testing.AllocsPerRun(100, func() { u.Changed.Store(true); nativePlaybackSnapshot(u) })
	if &u.Queue[0] != original || alloc != 0 {
		t.Fatalf("unchanged audio command rebuilt queue: %g allocs", alloc)
	}
}

func TestNativeNavigationReleasesUnusedCollection(t *testing.T) {
	u := energyQueueUI(20)
	u.Navigate("Álbumes")
	if len(u.Groups) == 0 {
		t.Fatal("fixture has no groups")
	}
	u.Navigate("Canciones")
	if u.Groups != nil {
		t.Fatal("hidden collection retained every track")
	}
}

func BenchmarkNativeUnchangedQueueAfterCommand(b *testing.B) {
	u := energyQueueUI(10000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		u.Changed.Store(true)
		nativePlaybackSnapshot(u)
	}
}

func TestNativeStoppedPlaybackClearsCachedTrack(t *testing.T) {
	u := energyQueueUI(20)
	u.Service.(*fixtureService).playback = &ui.PlaybackState{}
	u.QueueDirty = true
	_, cur := nativePlaybackSnapshot(u)
	if cur.ID != "" {
		t.Fatalf("stopped playback retained previous track: %s", cur.ID)
	}
}
