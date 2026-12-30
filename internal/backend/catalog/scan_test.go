package catalog

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"musica-nativa/internal/backend/storage"
)

func TestRescanSkipsUnchangedRowsAndRestoresReturningFiles(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "library.db")
	store, err := storage.OpenStore(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.ReplaceFolders(ctx, []string{root}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "sample.wav")
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("fixture")
	service := New(store, nil)
	scan := func(available bool) {
		t.Helper()
		if !service.scanOnce(ctx) {
			t.Fatal("scan cancelled")
		}
		tracks, err := store.Tracks(ctx, "")
		if err != nil || len(tracks) != 1 || tracks[0].Available != available {
			t.Fatalf("tracks %v: %v", tracks, err)
		}
	}
	scan(true)
	// Count actual updates across connections, including writes that keep the same values.
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE writes(id TEXT);
 CREATE TRIGGER count_changes AFTER UPDATE ON tracks
 BEGIN
  INSERT INTO writes VALUES(NEW.id);
 END`); err != nil {
		t.Fatal(err)
	}
	check := func(want int) {
		t.Helper()
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM writes").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Fatalf("got %d updates, want %d", n, want)
		}
	}
	scan(true)
	check(0)
	write("changed fixture")
	scan(true)
	check(1)
	moved := file + ".bak"
	if err := os.Rename(file, moved); err != nil {
		t.Fatal(err)
	}
	scan(false)
	if err := os.Rename(moved, file); err != nil {
		t.Fatal(err)
	}
	scan(true)
	check(3)
}
