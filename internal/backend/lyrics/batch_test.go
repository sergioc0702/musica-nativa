package lyrics

import (
	"context"
	"testing"
	"time"

	"musica-nativa/internal/backend/storage"
)

func TestBulkLyricsFindsSyncedAndPreservesLocal(t *testing.T) {
	fake := onlineSong("[00:01.00]Primera línea de prueba")
	s, track := lyricsTestService(t, fake)
	ctx := context.Background()
	got, err := s.batchLookupTrack(ctx, s.lrclib, track)
	if err != nil || got != batchFound {
		t.Fatalf("result=%v err=%v", got, err)
	}
	stored, ok, err := s.store.StoredLyrics(ctx, track.ID)
	if err != nil || !ok || stored.Source != "lrclib" || stored.Text != "[00:01.00]Primera línea de prueba" {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
	count := fake.count()
	got, err = s.batchLookupTrack(ctx, s.lrclib, track)
	if err != nil || got != batchKept || fake.count() != count {
		t.Fatal("cached synced lyrics should not be requested again")
	}
	if _, err := s.SaveLyrics(track.ID, "Texto manual de prueba"); err != nil {
		t.Fatal(err)
	}
	got, err = s.batchLookupTrack(ctx, s.lrclib, track)
	if err != nil || got != batchKept || fake.count() != count {
		t.Fatal("manual lyrics must be preserved")
	}
}

func TestBulkLyricsNeverUsesWrongRecording(t *testing.T) {
	fake := onlineSong("[00:01.00]Prueba")
	s, track := lyricsTestService(t, fake)
	track.Title = "Amanecer (Remix)"
	ctx := context.Background()
	got, err := s.batchLookupTrack(ctx, s.lrclib, track)
	if err != nil || got != batchPending {
		t.Fatalf("result=%v err=%v", got, err)
	}
	stored, _, err := s.store.StoredLyrics(ctx, track.ID)
	if err != nil || stored.Source == "lrclib" {
		t.Fatal("wrong recording stored")
	}
}

func TestBulkLyricsKeepsExistingPlainAndDoesNotOverwriteManualRace(t *testing.T) {
	fake := onlineSong("[00:01.00]Prueba")
	s, track := lyricsTestService(t, fake)
	ctx := context.Background()
	before := storage.StoredLyric{Source: "lrclib", Text: "Texto plano", Checked: time.Now().Add(-8 * 24 * time.Hour)}
	if err := s.store.SaveStoredLyrics(ctx, track.ID, before); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveLyrics(track.ID, "Manual"); err != nil {
		t.Fatal(err)
	}
	saved, err := s.store.SaveBatchLyrics(ctx, track.ID, before, true, storage.StoredLyric{Source: "lrclib", Text: "[00:01.00]Prueba", Checked: time.Now()})
	if err != nil || saved {
		t.Fatalf("manual race not protected: %v %v", saved, err)
	}
	stored, _, _ := s.store.StoredLyrics(ctx, track.ID)
	if stored.Source != "manual" || stored.Text != "Manual" {
		t.Fatal("manual text was overwritten")
	}
}

func TestBulkLyricsOfflineAndCancellation(t *testing.T) {
	s, track := lyricsTestService(t, onlineSong("[00:01.00]Prueba"))
	s.SetLyricsOnline(false)
	if _, err := s.StartLyricsBatch(); err == nil {
		t.Fatal("offline setting must prevent bulk requests")
	}
	s.SetLyricsOnline(true)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.batchLookupTrack(ctx, s.lrclib, track); err == nil {
		t.Fatal("cancelled batch should not continue")
	}
}

func TestBulkLyricsRespectsSidecarAndRejectsImpossibleTime(t *testing.T) {
	fake := onlineSong("[09:59.00]Prueba")
	s, track := lyricsTestService(t, fake)
	ctx := context.Background()
	got, err := s.batchLookupTrack(ctx, s.lrclib, track)
	if err != nil || got != batchPending {
		t.Fatalf("invalid timestamps: result=%v err=%v", got, err)
	}
	count := fake.count()
	writeSidecar(t, track, "[00:01.00]Letra local de prueba")
	got, err = s.batchLookupTrack(ctx, s.lrclib, track)
	if err != nil || got != batchKept || fake.count() != count {
		t.Fatal("local timed lyrics must be retained even after a cached miss")
	}
}
