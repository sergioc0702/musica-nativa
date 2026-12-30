package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestRenderLastFrameThenSilence(t *testing.T) {
	// El dispositivo pide dos cuadros estéreo, pero solo queda uno.
	p := &AudioPlayer{ring: newPCMRing(1), volume: 0.5, playing: true, decoderDone: true}
	p.ring.push(0, []float32{1, -0.5}, 1)
	out := bytes.Repeat([]byte{0xff}, 16)
	p.render(out, nil, 2)
	for i, want := range []float32{0.5, -0.25, 0, 0} {
		got := math.Float32frombits(binary.LittleEndian.Uint32(out[4*i:]))
		if got != want {
			t.Fatalf("muestra %d = %v, se esperaba %v", i, got, want)
		}
	}
	if p.positionFrames != 1 || p.playing || !p.TakeEnded() || p.TakeEnded() {
		t.Fatal("el silencio no debe avanzar la posición y el fin se debe señalar una sola vez")
	}
}
