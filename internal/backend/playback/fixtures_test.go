package playback

import (
	"musica-nativa/internal/backend/audio"
	"musica-nativa/internal/testsupport"
)

type fakeOutputs = testsupport.FakeOutputs

func newTestPlayer(outputs *fakeOutputs) *audio.AudioPlayer {
	return audio.NewWithOutput(outputs.Open)
}

func writeTestWAV(path string, sampleRate, frames int) error {
	return testsupport.WriteSilentWAV(path, sampleRate, frames)
}
