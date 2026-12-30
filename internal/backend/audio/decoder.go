package audio

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/flac"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/wav"
)

// wakeDecoderLocked coalesces notifications from PCM consumption and resume.
// It never blocks the real-time callback or allocates another timer.
func (p *AudioPlayer) wakeDecoderLocked() {
	select {
	case p.decoderWake <- struct{}{}:
	default:
	}
}

func (p *AudioPlayer) awaitPlayback(ctx context.Context, generation uint64, wake <-chan struct{}) bool {
	for {
		if ctx.Err() != nil {
			return false
		}
		p.mu.Lock()
		current, playing := p.generation == generation, p.playing
		p.mu.Unlock()
		if !current {
			return false
		}
		if playing {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-wake:
		}
	}
}

func openAudio(path string) (beep.StreamSeekCloser, beep.Format, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, beep.Format{}, fmt.Errorf("no se puede abrir el archivo: %w", err)
	}
	var stream beep.StreamSeekCloser
	var format beep.Format
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		stream, format, err = mp3.Decode(file)
	case ".wav":
		stream, format, err = wav.Decode(file)
	case ".flac":
		stream, format, err = flac.Decode(file)
	default:
		err = fmt.Errorf("formato no compatible. Usa MP3, WAV o FLAC")
	}
	if err != nil {
		_ = file.Close()
		return nil, beep.Format{}, fmt.Errorf("no se pudo decodificar la canción: %w", err)
	}
	return stream, format, nil
}

func audioDurationMs(samples int, sampleRate beep.SampleRate) int64 {
	if samples <= 0 || sampleRate <= 0 {
		return 0
	}
	return int64(samples) * 1000 / int64(sampleRate)
}

func (p *AudioPlayer) decode(ctx context.Context, generation uint64, wake <-chan struct{}, stream beep.StreamSeekCloser, format beep.Format) {
	defer stream.Close()
	resampler := beep.Resample(3, format.SampleRate, beep.SampleRate(outputSampleRate), stream)
	floatSamples := make([][2]float64, 1024)
	pcm := make([]float32, len(floatSamples)*outputChannels)
	for {
		if !p.awaitPlayback(ctx, generation, wake) {
			return
		}
		n, ok := resampler.Stream(floatSamples)
		if n > 0 {
			for i := 0; i < n; i++ {
				pcm[i*2] = float32(floatSamples[i][0])
				pcm[i*2+1] = float32(floatSamples[i][1])
			}
			remaining := n
			written := 0
			for remaining > 0 {
				if !p.awaitPlayback(ctx, generation, wake) {
					return
				}
				count := p.ring.push(generation, pcm[written*2:written*2+remaining*2], remaining)
				written += count
				remaining -= count
				if count == 0 {
					select {
					case <-ctx.Done():
						return
					case <-wake:
					}
				}
			}
		}
		if !ok {
			if err := resampler.Err(); err != nil {
				p.mu.Lock()
				if p.generation == generation {
					p.lastErr = "Error de lectura de audio: " + err.Error()
				}
				p.mu.Unlock()
			}
			p.mu.Lock()
			if p.generation == generation {
				p.decoderDone = true
			}
			p.mu.Unlock()
			return
		}
	}
}

func toFloat32(sample float64) float32 {
	if sample > 1 {
		sample = 1
	} else if sample < -1 {
		sample = -1
	}
	return float32(sample)
}
