package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"musica-nativa/internal/backend"
	"musica-nativa/internal/backend/audio"
	lyricservice "musica-nativa/internal/backend/lyrics"
	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/frontend/ui"
	"musica-nativa/internal/testsupport"
)

func openTestStore(t *testing.T) *storage.Store {
	t.Helper()
	s, err := storage.OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

type silentOutput struct{}

func (silentOutput) Uninit() {}

func newHeadlessPlayer() *audio.AudioPlayer {
	return audio.NewWithOutput(func(string, string) (audio.OutputDevice, error) { return silentOutput{}, nil })
}

func writeTestWAV(path string, sampleRate, frames int) error {
	return testsupport.WriteSilentWAV(path, sampleRate, frames)
}

type fixtureLyricsServer struct {
	text     string
	requests atomic.Int64
}

func onlineSong(text string) *fixtureLyricsServer { return &fixtureLyricsServer{text: text} }

func (f *fixtureLyricsServer) count() int { return int(f.requests.Load()) }

func (f *fixtureLyricsServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.requests.Add(1)
	switch r.URL.Path {
	case "/api/get":
		http.NotFound(w, r)
	case "/api/search":
		json.NewEncoder(w).Encode([]map[string]any{{"trackName": "Amanecer", "artistName": "Luna Verde", "duration": 200, "syncedLyrics": f.text}})
	default:
		http.Error(w, "unknown route", http.StatusBadRequest)
	}
}

func lyricsTestService(t *testing.T, f *fixtureLyricsServer) (ui.Service, ui.Song) {
	t.Helper()
	store := openTestStore(t)
	player := newHeadlessPlayer()
	t.Cleanup(player.Close)
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	service := backend.NewLibraryService(store, player)
	service.Editor = lyricservice.NewWithEndpoint(store, server.URL)
	path := filepath.Join(t.TempDir(), "Amanecer.wav")
	if err := writeTestWAV(path, 8000, 8000); err != nil {
		t.Fatal(err)
	}
	track := ui.Song{ID: "amanecer", Path: path, Title: "Amanecer", Artist: "Luna Verde", Album: "Horizonte", AlbumArtist: "Luna Verde", Format: "WAV", DurationSeconds: 200, Available: true}
	if err := store.UpsertTracks(context.Background(), []ui.Song{track}); err != nil {
		t.Fatal(err)
	}
	return service, track
}
