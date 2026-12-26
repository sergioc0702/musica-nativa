package core

import (
	"musica-nativa/internal/core/audio"
	"musica-nativa/internal/testsupport"
)

type fakeOutputs = testsupport.FakeOutputs

func newTestPlayer(outputs *fakeOutputs) *AudioPlayer {
	return &AudioPlayer{audio.NewWithOutput(outputs.Open)}
}
func writeTestWAV(path string, sampleRate, frames int) error {
	return testsupport.WriteSilentWAV(path, sampleRate, frames)
}
