// Package testkit builds small local files for backend integration tests.
package testkit

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// PNG returns bytes that start with the PNG signature, which is all the
// content sniffing needs to recognise them as an image.
func PNG(body string) []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), body...)
}

// WriteTaggedMP3 writes an ID3v2.3 tag with a title and an optional front cover.
// The audio payload is not valid MPEG data, so the duration stays unknown.
func WriteTaggedMP3(t *testing.T, path, title string, picture []byte) {
	t.Helper()
	frames := TextFrame("TIT2", title)
	if picture != nil {
		apic := append([]byte{0}, "image/png"...)
		apic = append(apic, 0, 3, 0) // MIME terminator, front cover, empty description
		apic = append(apic, picture...)
		frames = append(frames, ID3Frame("APIC", apic)...)
	}
	WriteID3File(t, path, frames)
}

// TextFrame is an ID3v2.3 text frame such as TRCK or TPOS, in ISO-8859-1.
func TextFrame(id, value string) []byte {
	return ID3Frame(id, append([]byte{0}, value...))
}

// WriteID3File writes an ID3v2.3 tag holding frames, followed by bytes that
// are not valid MPEG audio.
func WriteID3File(t *testing.T, path string, frames []byte) {
	t.Helper()
	size := len(frames)
	data := []byte{'I', 'D', '3', 3, 0, 0, byte(size >> 21 & 0x7f), byte(size >> 14 & 0x7f), byte(size >> 7 & 0x7f), byte(size & 0x7f)}
	data = append(data, frames...)
	data = append(data, "not mpeg audio"...)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func ID3Frame(id string, payload []byte) []byte {
	frame := make([]byte, 10, 10+len(payload))
	copy(frame, id)
	binary.BigEndian.PutUint32(frame[4:8], uint32(len(payload)))
	return append(frame, payload...)
}
