package audio

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/gen2brain/malgo"
)

const outputSampleRate = 48000
const outputChannels = 2
const outputBufferSeconds = 2

type PlaybackState struct {
	Path        string    `json:"path"`
	IsPlaying   bool      `json:"isPlaying"`
	PositionMs  int64     `json:"positionMs"`
	DurationMs  int64     `json:"durationMs"`
	Volume      int       `json:"volume"`
	OutputMode  string    `json:"outputMode"`
	DeviceID    string    `json:"deviceID"`
	OutputReady bool      `json:"outputReady"`
	EqualizerOn bool      `json:"equalizerOn"`
	Equalizer   []float64 `json:"equalizer"`
	Error       string    `json:"error,omitempty"`
}

type AudioDevice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

// OutputDevice is a started audio output.
type OutputDevice = interface{ Uninit() }

type AudioPlayer struct {
	deviceMu      sync.Mutex
	mu            sync.Mutex
	ctx           *malgo.AllocatedContext
	device        OutputDevice
	outputRunning bool // guarded by deviceMu, independent of configured readiness
	// openDevice starts an output in a share mode on a device ("" is the
	// Windows default). NewAudioPlayer uses WASAPI.
	openDevice func(mode, deviceID string) (OutputDevice, error)
	ring       *pcmRing
	mode       string
	deviceID   string
	volume     float64
	eqOn       bool
	eqBands    [eqBandCount]float64
	// eq shapes the sound in render, as it leaves for the device; scratch
	// holds the samples of one device block while that happens.
	eq             eqProcessor
	scratch        []float32
	path           string
	durationMs     int64
	positionFrames int64
	playing        bool
	decoderDone    bool
	ended          bool
	lastErr        string
	generation     uint64
	cancel         context.CancelFunc
	decoderWake    chan struct{} // one coalescing notification per track generation
	ready          bool
}

func NewAudioPlayer() *AudioPlayer {
	p := &AudioPlayer{ring: newPCMRing(outputBufferSeconds), mode: "shared", volume: 0.72}
	p.openDevice = p.openWASAPIDevice
	ctx, err := malgo.InitContext([]malgo.Backend{malgo.BackendWasapi}, malgo.ContextConfig{}, nil)
	if err != nil {
		p.lastErr = "No se pudo iniciar el audio WASAPI: " + err.Error()
		return p
	}
	p.ctx = ctx
	_, _, _ = p.SetOutput("shared", "")
	return p
}

func (p *AudioPlayer) Close() {
	p.stopTrack()
	p.deviceMu.Lock()
	p.closeDevice()
	if p.ctx != nil {
		_ = p.ctx.Uninit()
		p.ctx.Free()
		p.ctx = nil
	}
	p.deviceMu.Unlock()
}

func (p *AudioPlayer) Play(path string, positionMs int64) error {
	return p.playAt(path, positionMs, true)
}

func (p *AudioPlayer) playAt(path string, positionMs int64, startPlaying bool) error {
	stream, format, err := openAudio(path)
	if err != nil {
		p.mu.Lock()
		p.lastErr = err.Error()
		p.mu.Unlock()
		return err
	}
	if format.SampleRate <= 0 {
		stream.Close()
		return fmt.Errorf("frecuencia de muestreo inválida")
	}

	totalSamples := stream.Len()
	seekSamples := int(float64(format.SampleRate) * float64(positionMs) / 1000)
	if seekSamples < 0 {
		seekSamples = 0
	}
	if seekSamples > totalSamples {
		seekSamples = totalSamples
	}
	if err := stream.Seek(seekSamples); err != nil {
		stream.Close()
		return fmt.Errorf("no se pudo buscar la posición solicitada: %w", err)
	}
	durationMs := audioDurationMs(totalSamples, format.SampleRate)
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	p.mu.Lock()
	ready, outputError := p.ready, p.lastErr
	p.mu.Unlock()
	if !ready {
		stream.Close()
		if outputError == "" {
			outputError = "No hay un dispositivo de audio disponible. Revisa Ajustes > Audio."
		}
		return fmt.Errorf("%s", outputError)
	}
	if startPlaying {
		if err := p.wakeOutputLocked(); err != nil {
			stream.Close()
			return err
		}
	}

	p.mu.Lock()
	if p.cancel != nil {
		p.cancel()
	}
	p.generation++
	generation := p.generation
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	wake := make(chan struct{}, 1)
	p.decoderWake = wake
	p.path = path
	p.durationMs = durationMs
	p.positionFrames = positionMs * outputSampleRate / 1000
	p.playing = startPlaying
	p.decoderDone = false
	p.ended = false
	p.lastErr = ""
	// Emptying the ring while holding mu keeps the device callback from playing
	// leftovers of the previous track as part of this one.
	p.ring.reset(generation)
	p.mu.Unlock()
	go p.decode(ctx, generation, wake, stream, format)
	return nil
}

func (p *AudioPlayer) Toggle() bool {
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	p.mu.Lock()
	if p.path == "" {
		p.mu.Unlock()
		return false
	}
	if p.playing {
		p.playing = false
		p.wakeDecoderLocked()
		p.mu.Unlock()
		return false
	}
	p.mu.Unlock()
	if err := p.wakeOutputLocked(); err != nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.path == "" {
		return false
	}
	p.playing = true
	p.wakeDecoderLocked()
	return true
}

// SetPlayingForPath applies an explicit media command only to the current track.
func (p *AudioPlayer) SetPlayingForPath(path string, playing bool) {
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	p.mu.Lock()
	if path == "" || p.path != path || p.playing == playing {
		p.mu.Unlock()
		return
	}
	if !playing {
		p.playing = false
		p.wakeDecoderLocked()
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()
	if err := p.wakeOutputLocked(); err != nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.path == path {
		p.playing = true
		p.wakeDecoderLocked()
	}
}

func (p *AudioPlayer) Pause() {
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	p.mu.Lock()
	p.playing = false
	p.wakeDecoderLocked()
	p.mu.Unlock()
}

func (p *AudioPlayer) SetVolume(value int) {
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}
	p.mu.Lock()
	p.volume = float64(value) / 100
	p.mu.Unlock()
}

// SetEqualizer changes the equalizer's ten bands (dB). The change is heard
// within milliseconds, because render applies it as the audio leaves.
func (p *AudioPlayer) SetEqualizer(enabled bool, values []float64) {
	bands := eqBands(values)
	preamp := eqPreampDB(bands) // outside the lock: render waits on it
	p.mu.Lock()
	p.eqOn, p.eqBands = enabled, bands
	p.eq.setTarget(enabled, bands, preamp)
	p.mu.Unlock()
}

// SeekTo restarts the current track at positionMs, keeping it paused if it was.
func (p *AudioPlayer) SeekTo(positionMs int64) {
	p.mu.Lock()
	path := p.path
	wasPlaying := p.playing
	if positionMs < 0 {
		positionMs = 0
	}
	if positionMs > p.durationMs {
		positionMs = p.durationMs
	}
	p.mu.Unlock()
	if path != "" {
		_ = p.playAt(path, positionMs, wasPlaying)
	}
}

func (p *AudioPlayer) State() PlaybackState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return PlaybackState{
		Path: p.path, IsPlaying: p.playing,
		PositionMs: p.positionFrames * 1000 / outputSampleRate,
		DurationMs: p.durationMs,
		Volume:     int(math.Round(p.volume * 100)),
		OutputMode: p.mode, DeviceID: p.deviceID, OutputReady: p.ready,
		EqualizerOn: p.eqOn, Equalizer: append([]float64(nil), p.eqBands[:]...),
		Error: p.lastErr,
	}
}

func (p *AudioPlayer) TakeEnded() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	ended := p.ended
	p.ended = false
	return ended
}

func (p *AudioPlayer) stopTrack() {
	p.mu.Lock()
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.decoderWake = nil
	p.generation++
	p.path = ""
	p.playing = false
	p.decoderDone = false
	p.ended = false
	p.positionFrames = 0
	p.durationMs = 0
	p.ring.reset(p.generation)
	p.mu.Unlock()
}

// NewWithOutput starts an engine with a caller-supplied output opener.
func NewWithOutput(open func(mode, deviceID string) (OutputDevice, error)) *AudioPlayer {
	return &AudioPlayer{ring: newPCMRing(outputBufferSeconds), mode: "shared", volume: 0.72, openDevice: open}
}
