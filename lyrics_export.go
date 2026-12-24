package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const maxExportedLyricsBytes = 2 << 20

func validateSyncedLyricsExport(text string) error {
	if len(text) > maxExportedLyricsBytes || !utf8.ValidString(text) {
		return fmt.Errorf("el archivo LRC no es válido o supera 2 MB")
	}
	lines, synced := parseLyrics(text)
	if !synced {
		return fmt.Errorf("la letra no tiene tiempos: sincronízala antes de exportar")
	}
	for _, line := range lines {
		if strings.TrimSpace(line.Text) != "" {
			return nil
		}
	}
	return fmt.Errorf("la letra sincronizada no contiene texto")
}

// ExportSyncedLyrics opens a save dialog for an optional, portable LRC copy.
// The user chooses the path. Existing files (including an existing sidecar)
// are not overwritten and the audio itself is never modified.
func writeSyncedLyricsFile(path, text string) error {
	if !strings.EqualFold(filepath.Ext(path), ".lrc") {
		return fmt.Errorf("elige un archivo con extensión .lrc")
	}
	if err := validateSyncedLyricsExport(text); err != nil {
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
