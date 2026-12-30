package playback

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	ftcatalog "musica-nativa/internal/backend/catalog"
	"musica-nativa/internal/backend/internal/testkit"
	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/domain/library"
)

func folderFixture(t *testing.T) (*storage.Store, string) {
	t.Helper()
	ctx := context.Background()
	store := testkit.OpenStore(t)
	kept, removed := t.TempDir(), t.TempDir()
	if err := store.ReplaceFolders(ctx, []string{kept, removed}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertTracks(ctx, []library.Track{
		{ID: "a", Path: filepath.Join(kept, "a.wav")},
		{ID: "b", Path: filepath.Join(removed, "b.wav")},
		{ID: "c", Path: filepath.Join(kept, "c.wav")},
	}); err != nil {
		t.Fatal(err)
	}
	return store, removed
}

func TestRemovingFolderKeepsQueueEditable(t *testing.T) {
	store, removed := folderFixture(t)
	if err := store.ToggleFavorite(context.Background(), "b"); err != nil {
		t.Fatal(err)
	}
	service := New(store, nil)
	folders := ftcatalog.New(store, service.Retain)
	service.SetQueue([]string{"a", "b", "a", "c"}, 2)
	if err := folders.RemoveMusicFolder(removed); err != nil {
		t.Fatal(err)
	}
	ids, at := service.QueueSnapshot()
	if !slices.Equal(ids, []string{"a", "a", "c"}) || at != 1 {
		t.Fatalf("queue %v at %d", ids, at)
	}
	if err := service.EditQueue(ids, 2, "remove"); err != nil {
		t.Fatal(err)
	}
	if track, err := store.Track(context.Background(), "b"); err != nil || !track.Favorite {
		t.Fatalf("lost favorite: %+v %v", track, err)
	}
}

func TestRemovingCurrentFolderKeepsNextTrack(t *testing.T) {
	store, removed := folderFixture(t)
	service := New(store, nil)
	folders := ftcatalog.New(store, service.Retain)
	service.SetQueue([]string{"a", "b", "c"}, 1)
	if err := folders.RemoveMusicFolder(removed); err != nil {
		t.Fatal(err)
	}
	ids, at := service.QueueSnapshot()
	if !slices.Equal(ids, []string{"a", "c"}) || at != -1 {
		t.Fatalf("queue %v at %d", ids, at)
	}
	if !slices.Equal(service.queue.Order(1, true), []int{1}) || !slices.Equal(service.queue.Order(-1, false), []int{0}) {
		t.Fatal("lost position between songs")
	}
}
