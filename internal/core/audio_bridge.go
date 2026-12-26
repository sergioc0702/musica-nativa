package core

import "musica-nativa/internal/core/audio"

type PlaybackState audio.PlaybackState
type AudioDevice audio.AudioDevice
type AudioPlayer struct{ *audio.AudioPlayer }

func NewAudioPlayer() *AudioPlayer          { return &AudioPlayer{audio.NewAudioPlayer()} }
func (p *AudioPlayer) State() PlaybackState { return PlaybackState(p.AudioPlayer.State()) }
func (p *AudioPlayer) Devices() []AudioDevice {
	devices := p.AudioPlayer.Devices()
	result := make([]AudioDevice, len(devices))
	for i, d := range devices {
		result[i] = AudioDevice(d)
	}
	return result
}
