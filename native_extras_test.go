//go:build gio

package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNativeQueueEditingPreservesCurrentOccurrence(t *testing.T) {
	q := newPlayQueue()
	q.set([]string{"a", "b", "a", "c"}, 2)
	if err := editQueueOrder(q, []string{"a", "b", "a", "c"}, 0, "down"); err != nil {
		t.Fatal(err)
	}
	if q.at != 2 || !reflect.DeepEqual(q.ids, []string{"b", "a", "a", "c"}) {
		t.Fatalf("%v at %d", q.ids, q.at)
	}
	if err := editQueueOrder(q, []string{"b", "a", "a", "c"}, 2, "remove"); err == nil {
		t.Fatal("removed current song")
	}
	if err := editQueueOrder(q, []string{"b", "a", "a", "c"}, 2, "down"); err != nil {
		t.Fatal(err)
	}
	if q.at != 3 || !reflect.DeepEqual(q.ids, []string{"b", "a", "c", "a"}) {
		t.Fatalf("%v at %d", q.ids, q.at)
	}
	if err := editQueueOrder(q, []string{"b", "a", "a", "c"}, 0, "remove"); err == nil {
		t.Fatal("accepted stale queue")
	}
	if err := editQueueOrder(q, []string{"b", "a", "c", "a"}, 0, "remove"); err != nil {
		t.Fatal(err)
	}
	if q.at != 2 || !reflect.DeepEqual(q.ids, []string{"a", "c", "a"}) {
		t.Fatalf("%v at %d", q.ids, q.at)
	}
}
func TestNativeEQPresets(t *testing.T) {
	if len(nativeEQPresets) != 10 {
		t.Fatalf("expected 10 stable presets")
	}
	for _, preset := range nativeEQPresets {
		actual := nativeEQPreset(preset.id)
		if len(actual) != 10 {
			t.Fatal(actual)
		}
		for _, g := range actual {
			if g < -12 || g > 12 {
				t.Fatalf("invalid %v", preset)
			}
		}
		actual[0] = 99
		if nativeEQPreset(preset.id)[0] == 99 {
			t.Fatal("mutated preset")
		}
	}
	if got := nativeEQPreset("not-found"); got != nil {
		t.Fatal(got)
	}
}
func TestNativeFolderRemovalPreservesFiles(t *testing.T) {
	d := t.TempDir()
	folder := filepath.Join(d, "Musica")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(folder, "test.wav")
	if err := os.WriteFile(file, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(filepath.Join(d, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.ReplaceFolders(context.Background(), []string{folder}); err != nil {
		t.Fatal(err)
	}
	ls := NewLibraryService(s, nil)
	if err = ls.RemoveMusicFolder(folder); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(file); err != nil {
		t.Fatal("source removed", err)
	}
	folders, err := s.Folders(context.Background())
	if err != nil || len(folders) != 0 {
		t.Fatal(folders, err)
	}
}
