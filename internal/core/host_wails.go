//go:build wails

package core

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"path/filepath"
	"strings"
)

type desktopHost struct {
	app     *application.App
	updates updateSource
	emit    func(string, any)
}

func (s *LibraryService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	return s.startup(ctx)
}
func (s *LibraryService) ChooseMusicFolders() ([]string, error) {
	if s.app == nil {
		return nil, fmt.Errorf("la aplicación todavía no está lista")
	}
	selected, err := s.app.Dialog.OpenFile().
		SetTitle("Elige tus carpetas de música").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForMultipleSelection()
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		return []string{}, nil
	}
	return s.addFolders(selected)
}

func (s *LibraryService) ExportSyncedLyrics(trackID, text string) (bool, error) {
	if err := validateSyncedLyricsExport(text); err != nil {
		return false, err
	}
	track, err := s.trackByID(trackID)
	if err != nil {
		return false, err
	}
	if s.app == nil {
		return false, fmt.Errorf("la aplicación todavía no está lista")
	}
	name := strings.TrimSuffix(filepath.Base(track.Path), filepath.Ext(track.Path)) + ".lrc"
	path, err := s.app.Dialog.SaveFile().
		SetDirectory(filepath.Dir(track.Path)).
		SetFilename(name).
		AddFilter("Letra sincronizada LRC", "*.lrc").
		PromptForSingleSelection()
	if err != nil {
		return false, err
	}
	if path == "" {
		return false, nil
	}
	if filepath.Ext(path) == "" {
		path += ".lrc"
	}
	if err := writeSyncedLyricsFile(path, text); err != nil {
		return false, err
	}
	return true, nil
}
