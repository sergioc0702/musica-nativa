// Package audiofile opens the same audio formats for playback and metadata scans.
package audiofile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/flac"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/wav"
)

type decoder func(io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error)

// MP3 requires an io.ReadCloser. WAV and FLAC accept io.Reader and close
// the underlying file when the caller closes the decoded stream.
func decoderFor(path string) decoder {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		return mp3.Decode
	case ".wav":
		return func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) { return wav.Decode(r) }
	case ".flac":
		return func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) { return flac.Decode(r) }
	default:
		return nil
	}
}

// Supported checks the filename without opening the file.
func Supported(path string) bool { return decoderFor(path) != nil }

// Open returns a stream owned by the caller. Closing it releases the file.
func Open(path string) (beep.StreamSeekCloser, beep.Format, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, beep.Format{}, fmt.Errorf("no se puede abrir el archivo: %w", err)
	}
	decode := decoderFor(path)
	if decode == nil {
		_ = file.Close()
		return nil, beep.Format{}, fmt.Errorf("no se pudo decodificar la canción: formato no compatible. Usa MP3, WAV o FLAC")
	}
	stream, format, err := decode(file)
	if err != nil {
		_ = file.Close()
		return nil, beep.Format{}, fmt.Errorf("no se pudo decodificar la canción: %w", err)
	}
	return stream, format, nil
}
