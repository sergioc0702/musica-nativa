//go:build windows && cgo

package playback

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xiaowumin-mark/smtc-suite-go/pkg/smtc"
	"github.com/xiaowumin-mark/smtc-suite-go/pkg/smtc/control"
	"github.com/xiaowumin-mark/smtc-suite-go/pkg/smtc/monitor"

	"musica-nativa/internal/backend/audio"
	"musica-nativa/internal/backend/internal/testkit"
	"musica-nativa/internal/domain/library"
)

// This opt-in test needs an interactive Windows desktop and a shared audio
// output. It uses a temporary library, synthetic silent WAVs and no user data.
func TestWindowsMediaSessionEndToEnd(t *testing.T) {
	if os.Getenv("MUSICA_NATIVA_SMTC_TEST") != "1" {
		t.Skip("requires interactive Windows desktop; set MUSICA_NATIVA_SMTC_TEST=1")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := testkit.OpenStore(t)
	p := audio.NewAudioPlayer()
	defer p.Close()
	p.SetVolume(0)
	if !p.State().OutputReady {
		t.Fatal("shared audio output unavailable")
	}
	svc := New(store, p)
	root := t.TempDir()
	first, second := filepath.Join(root, "first.wav"), filepath.Join(root, "second.wav")
	for _, path := range []string{first, second} {
		if err := writeTestWAV(path, 8000, 8000*90); err != nil {
			t.Fatal(err)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 30, G: uint8(x * 3), B: uint8(y * 3), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	art, ok := library.NewArtwork(buf.Bytes())
	if !ok {
		t.Fatal("invalid test artwork")
	}
	if err := store.SaveArtwork(ctx, art); err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{{ID: "first", Path: first, Title: "Musica Nativa SMTC Test A", Artist: "Dot QA", CoverID: art.ID, Available: true}, {ID: "second", Path: second, Title: "Musica Nativa SMTC Test B", Artist: "Dot QA", Available: true}}
	if err := store.UpsertTracks(ctx, tracks); err != nil {
		t.Fatal(err)
	}
	svc.mediaDone = make(chan struct{})
	go svc.runMediaSession(ctx)
	defer func() { cancel(); <-svc.mediaDone }()
	svc.SetQueue([]string{"first", "second"}, 0)
	if err := svc.PlayTrack("first"); err != nil {
		t.Fatal(err)
	}
	m, err := monitor.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	waitFor := func(title string, status smtc.PlaybackStatus) smtc.SessionInfo {
		deadline := time.Now().Add(8 * time.Second)
		for time.Now().Before(deadline) {
			for _, s := range m.Sessions() {
				if s.MediaInfo.Title == title && s.PlaybackStatus == status {
					if s.MediaInfo.Artist != "Dot QA" {
						t.Fatalf("wrong artist: %q", s.MediaInfo.Artist)
					}
					return s
				}
			}
			time.Sleep(200 * time.Millisecond)
		}
		t.Fatalf("session %q status %v not observed in Windows", title, status)
		return smtc.SessionInfo{}
	}
	a := waitFor(tracks[0].Title, smtc.PlaybackStatusPlaying)
	t.Logf("Windows session: %s, title=%s, artist=%s, artwork=%v, timeline=%v", a.SourceAppUserModelID, a.MediaInfo.Title, a.MediaInfo.Artist, a.MediaInfo.ThumbnailAvailable, a.TimelineInfo.EndTime)
	if !a.MediaInfo.ThumbnailAvailable {
		t.Fatal("Windows did not receive album artwork")
	}
	if a.TimelineInfo.EndTime != 90*time.Second {
		t.Fatal("Windows received incorrect duration")
	}
	c, err := control.New(a.SourceAppUserModelID)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Pause(); err != nil {
		t.Fatal(err)
	}
	waitFor(tracks[0].Title, smtc.PlaybackStatusPaused)
	if p.State().IsPlaying {
		t.Fatal("Windows pause did not reach WASAPI player")
	}
	// Model the idle check while paused; the Windows play command must wake
	// the actual WASAPI device, not only flip the logical playback flag.
	p.SuspendIdleOutput()
	sleeping := !p.OutputRunning()
	if !sleeping || !p.State().OutputReady {
		t.Fatal("paused WASAPI device did not sleep while staying ready")
	}
	if err := c.Play(); err != nil {
		t.Fatal(err)
	}
	waitFor(tracks[0].Title, smtc.PlaybackStatusPlaying)
	if !p.State().IsPlaying {
		t.Fatal("Windows play did not reach WASAPI player")
	}
	running := p.OutputRunning()
	if !running {
		t.Fatal("Windows play did not wake sleeping WASAPI device")
	}
	if err := c.Next(); err != nil {
		t.Fatal(err)
	}
	b := waitFor(tracks[1].Title, smtc.PlaybackStatusPlaying)
	if p.State().Path != second {
		t.Fatal("Windows next did not advance queue")
	}
	if b.MediaInfo.ThumbnailAvailable {
		t.Error("track without cover inherited artwork")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	previous, err := control.New(b.SourceAppUserModelID)
	if err != nil {
		t.Fatal(err)
	}
	if err := previous.Previous(); err != nil {
		_ = previous.Close()
		t.Fatal(err)
	}
	_ = previous.Close()
	waitFor(tracks[0].Title, smtc.PlaybackStatusPlaying)
	if p.State().Path != first {
		t.Fatal("Windows previous did not return to first track")
	}
	cancel()
	<-svc.mediaDone
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		present := false
		for _, session := range m.Sessions() {
			if session.MediaInfo.Title == tracks[0].Title || session.MediaInfo.Title == tracks[1].Title {
				present = true
			}
		}
		if !present {
			t.Log("Windows play, pause, next, previous, artwork and session removal verified")
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("Windows retained the session after shutdown")
}
