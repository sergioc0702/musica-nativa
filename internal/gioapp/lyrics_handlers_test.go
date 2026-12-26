//go:build !wails

package gioapp

import (
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"musica-nativa/internal/core"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeLyricsTestUI(s *LibraryService, t song) *ui {
	b := &bridge{jobs: make(chan command, 8), stop: make(chan struct{}), service: s}
	u := &ui{bridge: b, byID: map[string]song{t.ID: t}, page: "Letras", lyricTrackID: t.ID, lyricLoaded: true,
		lyricResults: make(chan nativeLyricResult, 4), buttons: map[string]*widget.Clickable{}, th: material.NewTheme()}
	u.lyricTools.results = make(chan nativeLyricToolResult, 4)
	return u
}
func runNativeLyricJob(t *testing.T, u *ui, s *LibraryService) {
	t.Helper()
	select {
	case job := <-u.jobs:
		if err := job(s); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("handler did not enqueue job")
	}
	u.drain()
}
func TestNativeTimingUIHandlersPersistAndExportSafely(t *testing.T) {
	fake := onlineSong("[00:01.00]Synthetic")
	s, tr := lyricsTestService(t, fake)
	u := nativeLyricsTestUI(s, tr)
	u.lyricData = core.NativeLyricsFrom("manual", "Uno dos\nTres", false)
	u.beginNativeTiming()
	if !u.timing.open || len(u.timing.draft) != 2 {
		t.Fatal("missing draft")
	}
	u.captureNativeMark(PlaybackState{Path: "another-path", PositionMs: 700})
	if u.timing.draft[0].at != -1 {
		t.Fatal("captured the wrong recording")
	}
	p := PlaybackState{Path: tr.Path, PositionMs: 1000, DurationMs: 200000}
	u.timing.word = true
	u.captureNativeMark(p)
	p.PositionMs = 1700
	u.captureNativeMark(p)
	if u.timing.row != 1 {
		t.Fatal("did not advance after final word")
	}
	u.timing.word = false
	p.PositionMs = 2300
	u.captureNativeMark(p)
	// Exercise real layout at the supported compact dimensions.
	var ops op.Ops
	g := layout.Context{Ops: &ops, Constraints: layout.Exact(image.Pt(569, 331))}
	u.timingPanel(g, 0, 0, 569, 331, p)
	dest := filepath.Join(t.TempDir(), "export.lrc")
	u.timing.exportPath.SetText(dest)
	u.nativeTimingExport(p)
	runNativeLyricJob(t, u, s)
	b, err := os.ReadFile(dest)
	if err != nil || !strings.Contains(string(b), "<00:01.700>dos") {
		t.Fatalf("export %q %v", b, err)
	}
	u.timing.exportPath.SetText(dest)
	u.nativeTimingExport(p)
	runNativeLyricJob(t, u, s)
	existing, _ := os.ReadFile(dest)
	if string(existing) != string(b) || !strings.Contains(u.msg, "existe") {
		t.Fatal("export overwrite was not rejected")
	}
	u.nativeTimingSave(p)
	runNativeLyricJob(t, u, s)
	l, err := s.NativeLyrics(tr.ID)
	if err != nil || !l.Synced || l.Source != "manual" || len(l.Lines) != 2 || len(l.Lines[0].Words) != 2 || u.timing.open {
		t.Fatalf("saved=%+v err=%v editor=%+v", l, err, u.timing.open)
	}
	if fake.count() != 0 {
		t.Fatal("local editor used a network lookup")
	}
}
func TestNativeLyricsPreferenceHandlersExplicitOnly(t *testing.T) {
	fake := onlineSong("[00:01.00]Texto sintético")
	s, tr := lyricsTestService(t, fake)
	u := nativeLyricsTestUI(s, tr)
	u.openNativeLyricSettings()
	runNativeLyricJob(t, u, s)
	if !u.lyricTools.loaded || !u.lyricTools.online || fake.count() != 0 {
		t.Fatal("opening settings made requests")
	}
	u.changeNativeLyricPrefs("toggle")
	runNativeLyricJob(t, u, s)
	if u.lyricTools.online || s.LyricsOnline() {
		t.Fatal("offline preference was not saved")
	}
	u.changeNativeLyricPrefs("start")
	runNativeLyricJob(t, u, s)
	if !strings.Contains(u.msg, "activa") || fake.count() != 0 {
		t.Fatal("offline batch did not reject")
	}
	u.lyricTools.settings = false
	u.searchNativeLyrics()
	runNativeLyricJob(t, u, s)
	if fake.count() != 0 {
		t.Fatal("offline foreground search used network")
	}
	u.changeNativeLyricPrefs("toggle")
	runNativeLyricJob(t, u, s)
	u.searchNativeLyrics()
	runNativeLyricJob(t, u, s)
	if fake.count() == 0 || !u.lyricData.Synced {
		t.Fatal("explicit fake lookup failed")
	}
}
func TestNativeTimingPasteRejectsPartialLRC(t *testing.T) {
	if validateNativeTimingInput("[00:01.00]Uno\nDos") == nil {
		t.Fatal("partial timed paste silently discarded text")
	}
	if err := validateNativeTimingInput("[ar:Test]\n[00:01.00]Uno\n"); err != nil {
		t.Fatal(err)
	}
}
