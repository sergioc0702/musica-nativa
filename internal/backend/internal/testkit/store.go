package testkit

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/domain/library"
)

func OpenStore(t *testing.T) *storage.Store {
	t.Helper()
	store, err := storage.OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TrackIDs(tracks []library.Track) string {
	ids := make([]string, 0, len(tracks))
	for _, track := range tracks {
		ids = append(ids, track.ID)
	}
	sort.Strings(ids)
	return strings.Join(ids, ",")
}
