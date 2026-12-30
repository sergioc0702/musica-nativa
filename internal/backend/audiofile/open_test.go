package audiofile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenReleasesUnreadableFiles(t *testing.T) {
	for _, ext := range []string{".wav", ".MP3", ".flac", ".m4a"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid"+ext)
			if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
				t.Fatal(err)
			}
			if stream, _, err := Open(path); err == nil {
				stream.Close()
				t.Fatal("expected decoder failure")
			}
			if err := os.Remove(path); err != nil {
				t.Fatalf("failed to remove rejected file: %v", err)
			}
		})
	}
}

func TestSupportedAudioFormat(t *testing.T) {
	for _, path := range []string{"song.mp3", "song.WAV", "folder/track.FlAc"} {
		if !Supported(path) {
			t.Errorf("Supported(%q) = false, want true", path)
		}
	}
	for _, path := range []string{"cover.jpg", "song.m4a", "song.flac.txt", "song"} {
		if Supported(path) {
			t.Errorf("Supported(%q) = true, want false", path)
		}
	}
}
