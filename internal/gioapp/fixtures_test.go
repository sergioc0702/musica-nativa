//go:build !wails

package gioapp

import (
	"context"
	"encoding/json"
	"musica-nativa/internal/core"
	"musica-nativa/internal/testsupport"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := core.OpenStore(filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

type silentOutput struct{}

func (silentOutput) Uninit() {}
func newHeadlessPlayer() *core.AudioPlayer {
	return core.NewAudioPlayerWithOutput(func(string, string) (core.AudioOutput, error) { return silentOutput{}, nil })
}
func writeTestWAV(path string, sampleRate, frames int) error {
	return testsupport.WriteSilentWAV(path, sampleRate, frames)
}

type fixtureLyricsServer struct {
	text     string
	requests atomic.Int64
}

func onlineSong(text string) *fixtureLyricsServer { return &fixtureLyricsServer{text: text} }
func (f *fixtureLyricsServer) count() int         { return int(f.requests.Load()) }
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
func lyricsTestService(t *testing.T, f *fixtureLyricsServer) (*LibraryService, song) {
	t.Helper()
	store := openTestStore(t)
	player := newHeadlessPlayer()
	t.Cleanup(player.Close)
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	service := core.NewLibraryServiceWithLyricsEndpoint(store, player, server.URL)
	path := filepath.Join(t.TempDir(), "Amanecer.wav")
	if err := writeTestWAV(path, 8000, 8000); err != nil {
		t.Fatal(err)
	}
	track := song{ID: "amanecer", Path: path, Title: "Amanecer", Artist: "Luna Verde", Album: "Horizonte", AlbumArtist: "Luna Verde", Format: "WAV", DurationSeconds: 200, Available: true}
	if err := store.UpsertTracks(context.Background(), []song{track}); err != nil {
		t.Fatal(err)
	}
	return service, track
}
