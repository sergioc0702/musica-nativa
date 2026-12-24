package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestBulkLyricsBackgroundCompletion(t *testing.T) {
	s, track := lyricsTestService(t, onlineSong("[00:01.00]Línea de prueba"))
	if err := s.store.ReplaceFolders(context.Background(), []string{filepath.Dir(track.Path)}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.stopLyricsBatch)
	start, err := s.StartLyricsBatch()
	if err != nil || start.Phase != "running" {
		t.Fatalf("start=%+v err=%v", start, err)
	}
	// Duplicate starts join the same job.
	if _, err := s.StartLyricsBatch(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		p := s.LyricsBatchStatus()
		if p.Phase == "complete" {
			if p.Total != 1 || p.Processed != 1 || p.Synced != 1 || p.Errors != 0 {
				t.Fatalf("progress=%+v", p)
			}
			return
		}
		if p.Phase == "error" {
			t.Fatalf("progress=%+v", p)
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("batch did not finish")
}
func TestBulkLyricsCancelInFlightRequest(t *testing.T) {
	s, track := lyricsTestService(t, onlineSong("[00:01.00]Línea de prueba"))
	if err := s.store.ReplaceFolders(context.Background(), []string{filepath.Dir(track.Path)}); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{}, 1)
	cancelled := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-r.Context().Done()
		select {
		case cancelled <- struct{}{}:
		default:
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(s.stopLyricsBatch)
	s.lrclib = newLRCLIBClient(server.URL)
	if _, err := s.StartLyricsBatch(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("no request started")
	}
	s.SetLyricsOnline(false)
	select {
	case <-cancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("network request not cancelled")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if p := s.LyricsBatchStatus(); p.Phase == "cancelled" {
			if p.Synced != 0 || p.Processed != 0 {
				t.Fatalf("unexpected progress %+v", p)
			}
			_, found, err := s.store.StoredLyrics(context.Background(), track.ID)
			if err != nil || found {
				t.Fatal("cancelled request saved data")
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("cancelled job did not exit")
}

func TestForegroundLookupCannotOverwriteManualDuringRequest(t *testing.T) {
	s, track := lyricsTestService(t, onlineSong("[00:01.00]Prueba"))
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"trackName":"Amanecer","artistName":"Luna Verde","duration":200,"syncedLyrics":"[00:01.00]Prueba"}`))
	}))
	defer server.Close()
	s.lrclib = newLRCLIBClient(server.URL)
	result := make(chan Lyrics, 1)
	go func() { ly, _ := s.Lyrics(track.ID); result <- ly }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("request did not start")
	}
	if _, err := s.SaveLyrics(track.ID, "Texto manual"); err != nil {
		close(release)
		t.Fatal(err)
	}
	close(release)
	select {
	case got := <-result:
		if got.Source != "manual" || got.Text != "Texto manual" {
			t.Fatalf("got %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("lookup did not finish")
	}
	stored, _, err := s.store.StoredLyrics(context.Background(), track.ID)
	if err != nil || stored.Source != "manual" {
		t.Fatal("foreground request overwrote manual")
	}
}
