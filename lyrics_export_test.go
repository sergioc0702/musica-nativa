package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteSyncedLyricsExport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "prueba.lrc")
	text := "[00:01.234]Línea de prueba\n[00:02.500]<00:02.500>Otra <00:02.800>línea"
	if err := writeSyncedLyricsFile(path, text); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != text+"\n" {
		t.Fatalf("export=%q error=%v", data, err)
	}
	if err := writeSyncedLyricsFile(path, "[00:03]Reemplazo"); err == nil {
		t.Fatal("existing LRC should be protected")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(data) {
		t.Fatal("existing file changed")
	}
}
func TestWriteSyncedLyricsRejectsInvalidOrWrongExtension(t *testing.T) {
	dir := t.TempDir()
	for _, entry := range []struct{ name, text string }{
		{"no-times.lrc", "Texto sin tiempo"},
		{"empty.lrc", "[00:01]"},
		{"wrong.mp3", "[00:01]Prueba"},
	} {
		path := filepath.Join(dir, entry.name)
		if err := writeSyncedLyricsFile(path, entry.text); err == nil {
			t.Fatalf("accepted %s", entry.name)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("invalid export created a file")
		}
	}
}
