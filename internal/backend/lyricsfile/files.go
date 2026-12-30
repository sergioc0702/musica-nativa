package lyricsfile

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"musica-nativa/internal/domain/lyrics"
)

// WriteFile saves a portable LRC copy without replacing an existing file.
func WriteFile(path, text string) error {
	if !strings.EqualFold(filepath.Ext(path), ".lrc") {
		return fmt.Errorf("elige un archivo con extensión .lrc")
	}
	if err := lyrics.ValidateExport(text); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return fmt.Errorf("ese archivo ya existe; elige otro nombre para conservarlo")
	}
	if err != nil {
		return err
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	_, writeErr := file.WriteString(text)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path) // only the new file opened with O_EXCL
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	return nil
}

// ReadSidecar reads the .lrc file next to a song (same name), in
// UTF-8 or, as older files often are, in Latin-1.
func ReadSidecar(songPath string) string {
	base := strings.TrimSuffix(songPath, filepath.Ext(songPath))
	for _, path := range []string{base + ".lrc", base + ".LRC"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
		if utf8.Valid(data) {
			return string(data)
		}
		runes := make([]rune, len(data))
		for i, b := range data {
			runes[i] = rune(b)
		}
		return string(runes)
	}
	return ""
}
