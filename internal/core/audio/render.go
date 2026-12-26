package audio

import (
	"encoding/binary"
	"math"
)

func (p *AudioPlayer) render(output, _ []byte, frameCount uint32) {
	for i := range output {
		output[i] = 0
	}
	frames := int(frameCount)
	if maxFrames := len(output) / (outputChannels * 4); frames > maxFrames {
		frames = maxFrames
	}
	// Reading the ring and advancing the position under one lock means a track
	// change cannot happen in between and inherit this block's frames.
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.playing {
		return
	}
	if needed := frames * outputChannels; len(p.scratch) < needed {
		p.scratch = make([]float32, needed) // only when the device asks for a larger block
	}
	read := p.ring.popInto(p.scratch, frames)
	if read > 0 {
		p.wakeDecoderLocked()
	}
	samples := p.scratch[:read*outputChannels]
	// Equalizing here, after the queue, makes a change audible right away.
	p.eq.process(samples)
	for index, sample := range samples {
		binary.LittleEndian.PutUint32(output[index*4:index*4+4], math.Float32bits(toFloat32(float64(sample)*p.volume)))
	}
	p.positionFrames += int64(read)
	if p.decoderDone && p.ring.empty() {
		p.playing = false
		p.ended = true
	}
}
