package audio

import "sync"

// pcmRing buffers decoded audio between the decoder and the device callback.
// Frames are tagged with the track generation, so a decoder that is still
// finishing the previous track cannot write into the next one.
type pcmRing struct {
	mu         sync.Mutex
	data       []float32
	readAt     int
	writeAt    int
	frames     int
	capacity   int
	generation uint64
}

func newPCMRing(seconds int) *pcmRing {
	capacity := outputSampleRate * seconds
	return &pcmRing{data: make([]float32, capacity*outputChannels), capacity: capacity}
}

// reset empties the ring and accepts frames only for the given generation.
func (r *pcmRing) reset(generation uint64) {
	r.mu.Lock()
	r.readAt, r.writeAt, r.frames = 0, 0, 0
	r.generation = generation
	r.mu.Unlock()
}

// push stores up to frames frames and returns how many were stored. Frames from
// another generation are dropped.
func (r *pcmRing) push(generation uint64, samples []float32, frames int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if generation != r.generation {
		return 0
	}
	if available := r.capacity - r.frames; frames > available {
		frames = available
	}
	firstFrames := frames
	if remaining := r.capacity - r.writeAt; firstFrames > remaining {
		firstFrames = remaining
	}
	firstSamples := firstFrames * outputChannels
	copy(r.data[r.writeAt*outputChannels:(r.writeAt+firstFrames)*outputChannels], samples[:firstSamples])
	secondFrames := frames - firstFrames
	if secondFrames > 0 {
		copy(r.data[:secondFrames*outputChannels], samples[firstSamples:firstSamples+secondFrames*outputChannels])
	}
	r.writeAt = (r.writeAt + frames) % r.capacity
	r.frames += frames
	return frames
}

// popInto moves up to maxFrames frames into dst and returns how many it moved.
func (r *pcmRing) popInto(dst []float32, maxFrames int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	frames := min(maxFrames, r.frames, len(dst)/outputChannels)
	firstFrames := min(frames, r.capacity-r.readAt)
	copy(dst, r.data[r.readAt*outputChannels:(r.readAt+firstFrames)*outputChannels])
	if secondFrames := frames - firstFrames; secondFrames > 0 {
		copy(dst[firstFrames*outputChannels:], r.data[:secondFrames*outputChannels])
	}
	r.readAt = (r.readAt + frames) % r.capacity
	r.frames -= frames
	return frames
}

func (r *pcmRing) empty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.frames == 0
}
