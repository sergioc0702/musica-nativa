package audio

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

type sleepingTestDevice struct {
	starts, stops int
	startErr      error
}

func (d *sleepingTestDevice) Uninit()      {}
func (d *sleepingTestDevice) Start() error { d.starts++; return d.startErr }
func (d *sleepingTestDevice) Stop() error  { d.stops++; return nil }

func TestAudioIdleSuspendsAndRestartsOutput(t *testing.T) {
	d := &sleepingTestDevice{}
	p := &AudioPlayer{ring: newPCMRing(outputBufferSeconds), mode: "shared", volume: .72, openDevice: func(string, string) (OutputDevice, error) { return d, nil }}
	defer p.Close()
	if _, _, err := p.SetOutput("shared", ""); err != nil {
		t.Fatal(err)
	}
	p.SuspendIdleOutput()
	p.SuspendIdleOutput()
	if d.stops != 1 || !p.State().OutputReady {
		t.Fatalf("idle device did not sleep once, or configuration lost: %+v", p.State())
	}
	path := filepath.Join(t.TempDir(), "silent.wav")
	if err := writeTestWAV(path, 8000, 8000*10); err != nil {
		t.Fatal(err)
	}
	if err := p.Play(path, 0); err != nil {
		t.Fatal(err)
	}
	p.SuspendIdleOutput()
	if d.starts != 1 || d.stops != 1 || !p.State().IsPlaying {
		t.Fatalf("did not wake for playback: starts=%d stops=%d", d.starts, d.stops)
	}
	p.Pause()
	p.SuspendIdleOutput()
	if d.stops != 2 || p.State().IsPlaying {
		t.Fatal("pause did not suspend device")
	}
	if !p.Toggle() || d.starts != 2 || p.State().Path != path {
		t.Fatal("resume did not preserve track")
	}
	p.Pause()
	p.SuspendIdleOutput()
	d.startErr = errors.New("test wake failure")
	if p.Toggle() || p.State().IsPlaying || p.State().Error == "" {
		t.Fatal("failed wake must not claim playback")
	}
}

func TestDecoderWaitsForResumeAndCancellation(t *testing.T) {
	p := &AudioPlayer{ring: newPCMRing(1), generation: 7, decoderWake: make(chan struct{}, 1), path: "synthetic"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan bool, 1)
	go func() { result <- p.awaitPlayback(ctx, 7, p.decoderWake) }()
	select {
	case <-result:
		t.Fatal("paused decoder should be blocked")
	case <-time.After(30 * time.Millisecond):
	}
	p.mu.Lock()
	p.playing = true
	p.wakeDecoderLocked()
	p.mu.Unlock()
	select {
	case ok := <-result:
		if !ok {
			t.Fatal("resume reported cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("resume did not wake decoder")
	}
	p.mu.Lock()
	p.playing = false
	p.mu.Unlock()
	go func() { result <- p.awaitPlayback(ctx, 7, p.decoderWake) }()
	cancel()
	select {
	case ok := <-result:
		if ok {
			t.Fatal("cancel was ignored")
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not wake decoder")
	}
}

func TestRenderSignalsSpaceToCurrentDecoder(t *testing.T) {
	p := &AudioPlayer{ring: newPCMRing(1), generation: 2, decoderWake: make(chan struct{}, 1), playing: true, volume: 1}
	p.ring.reset(2)
	p.ring.push(2, []float32{.1, .1, .1, .1}, 2)
	p.render(make([]byte, 2*outputChannels*4), nil, 2)
	select {
	case <-p.decoderWake:
	default:
		t.Fatal("consumed PCM should wake decoder")
	}
}

func TestAudioPausedSeekDoesNotStartSleepingOutput(t *testing.T) {
	d := &sleepingTestDevice{}
	p := &AudioPlayer{ring: newPCMRing(1), mode: "shared", volume: .72, openDevice: func(string, string) (OutputDevice, error) { return d, nil }}
	defer p.Close()
	if _, _, err := p.SetOutput("shared", ""); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "silent.wav")
	if err := writeTestWAV(path, 8000, 8000*5); err != nil {
		t.Fatal(err)
	}
	if err := p.Play(path, 0); err != nil {
		t.Fatal(err)
	}
	p.Pause()
	p.SuspendIdleOutput()
	p.SeekTo(1500)
	if state := p.State(); state.IsPlaying || state.PositionMs != 1500 || d.starts != 0 {
		t.Fatalf("paused seek woke output: %+v, starts %d", state, d.starts)
	}
	if !p.Toggle() || d.starts != 1 {
		t.Fatal("seek resume failed")
	}
}
