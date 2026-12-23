package main

import (
	"errors"
	"github.com/xiaowumin-mark/smtc-suite-go/pkg/smtc"
	"testing"
)

type fakeMediaSession struct {
	states []mediaSessionSnapshot
	closed bool
}

func (f *fakeMediaSession) update(s mediaSessionSnapshot) error {
	f.states = append(f.states, s)
	return nil
}
func (f *fakeMediaSession) buttons() <-chan smtc.Button { return nil }
func (f *fakeMediaSession) close()                      { f.closed = true }

func TestMediaSessionTracksPlaybackAndReleasesOldTrack(t *testing.T) {
	var made []*fakeMediaSession
	syncer := mediaSessionSync{open: func(s mediaSessionSnapshot) (mediaSessionDriver, error) {
		f := &fakeMediaSession{states: []mediaSessionSnapshot{s}}
		made = append(made, f)
		return f, nil
	}}
	syncer.refresh(mediaSessionSnapshot{})
	if len(made) != 0 {
		t.Fatal("empty library must not publish a session")
	}
	playing := mediaSessionSnapshot{path: "first.mp3", playing: true, position: 100, duration: 1000}
	syncer.refresh(playing)
	syncer.refresh(playing)
	if len(made) != 1 || len(made[0].states) != 1 {
		t.Fatal("unchanged state must not republish")
	}
	playing.position = 400
	syncer.refresh(playing)
	playing.playing = false
	syncer.refresh(playing)
	if len(made[0].states) != 3 || made[0].states[2].playing {
		t.Fatal("seek and pause were not propagated")
	}
	syncer.refresh(mediaSessionSnapshot{path: "second.mp3", playing: true, duration: 2000})
	if len(made) != 2 || !made[0].closed {
		t.Fatal("track switch must release previous session and artwork")
	}
	syncer.refresh(mediaSessionSnapshot{})
	if !made[1].closed || syncer.driver != nil {
		t.Fatal("empty state must release session")
	}
}
func TestMediaSessionCreationFailureDoesNotRetryEveryTick(t *testing.T) {
	attempts := 0
	syncer := mediaSessionSync{open: func(s mediaSessionSnapshot) (mediaSessionDriver, error) {
		attempts++
		return nil, errors.New("test failure")
	}}
	playing := mediaSessionSnapshot{path: "first.mp3", playing: true, duration: 1000}
	for i := 0; i < 30; i++ {
		syncer.refresh(playing)
	}
	if attempts != 1 {
		t.Fatalf("attempts=%d, expected one", attempts)
	}
	playing.path = "second.mp3"
	syncer.refresh(playing)
	if attempts != 2 {
		t.Fatal("next track should retry")
	}
}

func TestMediaCommandDoesNotToggleOrChangeAnotherTrack(t *testing.T) {
	p := &AudioPlayer{path: "first.wav", playing: true}
	p.setPlayingForPath("first.wav", false)
	p.setPlayingForPath("first.wav", false)
	if p.playing {
		t.Fatal("duplicate pause resumed playback")
	}
	p.setPlayingForPath("old.wav", true)
	if p.playing {
		t.Fatal("stale command resumed another track")
	}
	p.setPlayingForPath("first.wav", true)
	p.setPlayingForPath("first.wav", true)
	if !p.playing {
		t.Fatal("duplicate play paused playback")
	}
}
func TestMediaTimelineClampsInvalidPosition(t *testing.T) {
	if actual := mediaTimeline(mediaSessionSnapshot{position: 1500, duration: 1000}); actual.Position != actual.EndTime {
		t.Fatalf("timeline exceeds duration: %+v", actual)
	}
	if actual := mediaTimeline(mediaSessionSnapshot{position: -100, duration: 1000}); actual.Position != 0 {
		t.Fatalf("negative position: %+v", actual)
	}
	if status := mediaStatus(mediaSessionSnapshot{position: 1000, duration: 1000}); status != smtc.PlaybackStatusStopped {
		t.Fatalf("ended track status=%v", status)
	}
}
