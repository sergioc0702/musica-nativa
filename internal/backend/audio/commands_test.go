package audio

import "testing"

func TestMediaCommandDoesNotToggleOrChangeAnotherTrack(t *testing.T) {
	p := &AudioPlayer{path: "first.wav", playing: true}
	p.SetPlayingForPath("first.wav", false)
	p.SetPlayingForPath("first.wav", false)
	if p.playing {
		t.Fatal("duplicate pause resumed playback")
	}
	p.SetPlayingForPath("old.wav", true)
	if p.playing {
		t.Fatal("stale command resumed another track")
	}
	p.SetPlayingForPath("first.wav", true)
	p.SetPlayingForPath("first.wav", true)
	if !p.playing {
		t.Fatal("duplicate play paused playback")
	}
}
