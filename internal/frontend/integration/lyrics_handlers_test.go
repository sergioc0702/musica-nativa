package integration

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/lyrics"
	lyricsview "musica-nativa/internal/frontend/lyrics"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
	"musica-nativa/internal/frontend/window"
)

func nativeLyricsTestUI(s ui.Service, t ui.Song) *ui.State {
	b := &session.Bridge{Jobs: make(chan session.Command, 8), Stop: make(chan struct{}), Service: s}
	u := &ui.State{Bridge: b, ByID: map[string]ui.Song{t.ID: t}, Page: "Letras", Lyrics: ui.LyricsState{TrackID: t.ID, Loaded: true,
		Results: make(chan ui.LyricResult, 4)}, Buttons: map[string]*widget.Clickable{}, Material: material.NewTheme()}
	u.Lyrics.Tools.Results = make(chan ui.LyricToolResult, 4)
	return u
}

func runNativeLyricJob(t *testing.T, u *ui.State, s ui.Service) {
	t.Helper()
	select {
	case job := <-u.Jobs:
		if err := job(s); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("handler did not enqueue job")
	}
	window.Drain(u)
}

func TestNativeTimingUIHandlersPersistAndExportSafely(t *testing.T) {
	fake := onlineSong("[00:01.00]Synthetic")
	s, tr := lyricsTestService(t, fake)
	u := nativeLyricsTestUI(s, tr)
	u.Lyrics.Data = lyrics.From("manual", "Uno dos\nTres", false)
	lyricsview.BeginTiming(u)
	if !u.Lyrics.Timing.Open || len(u.Lyrics.Timing.Draft) != 2 {
		t.Fatal("missing draft")
	}
	lyricsview.CaptureMark(u, ui.PlaybackState{Path: "another-path", PositionMs: 700})
	if u.Lyrics.Timing.Draft[0].TimeMs != -1 {
		t.Fatal("captured the wrong recording")
	}
	p := ui.PlaybackState{Path: tr.Path, PositionMs: 1000, DurationMs: 200000}
	u.Lyrics.Timing.Word = true
	lyricsview.CaptureMark(u, p)
	p.PositionMs = 1700
	lyricsview.CaptureMark(u, p)
	if u.Lyrics.Timing.Row != 1 {
		t.Fatal("did not advance after final word")
	}
	u.Lyrics.Timing.Word = false
	p.PositionMs = 2300
	lyricsview.CaptureMark(u, p)
	// Exercise real layout at the supported compact dimensions.
	var ops op.Ops
	g := layout.Context{Ops: &ops, Constraints: layout.Exact(image.Pt(569, 331))}
	lyricsview.TimingPanel(u, g, 0, 0, 569, 331, p)
	dest := filepath.Join(t.TempDir(), "export.lrc")
	u.Lyrics.Timing.ExportPath.SetText(dest)
	lyricsview.TimingExport(u, p)
	runNativeLyricJob(t, u, s)
	b, err := os.ReadFile(dest)
	if err != nil || !strings.Contains(string(b), "<00:01.700>dos") {
		t.Fatalf("export %q %v", b, err)
	}
	u.Lyrics.Timing.ExportPath.SetText(dest)
	lyricsview.TimingExport(u, p)
	runNativeLyricJob(t, u, s)
	existing, _ := os.ReadFile(dest)
	if string(existing) != string(b) || !strings.Contains(u.Message, "existe") {
		t.Fatal("export overwrite was not rejected")
	}
	lyricsview.TimingSave(u, p)
	runNativeLyricJob(t, u, s)
	l, err := s.LocalLyrics(tr.ID)
	if err != nil || !l.Synced || l.Source != "manual" || len(l.Lines) != 2 || len(l.Lines[0].Words) != 2 || u.Lyrics.Timing.Open {
		t.Fatalf("saved=%+v err=%v editor=%+v", l, err, u.Lyrics.Timing.Open)
	}
	if fake.count() != 0 {
		t.Fatal("local editor used a network lookup")
	}
}

func TestNativeLyricsPreferenceHandlersExplicitOnly(t *testing.T) {
	fake := onlineSong("[00:01.00]Texto sintético")
	s, tr := lyricsTestService(t, fake)
	u := nativeLyricsTestUI(s, tr)
	lyricsview.OpenSettings(u)
	runNativeLyricJob(t, u, s)
	if !u.Lyrics.Tools.Loaded || !u.Lyrics.Tools.Online || fake.count() != 0 {
		t.Fatal("opening settings made requests")
	}
	lyricsview.ChangeLyricPreferences(u, "toggle")
	runNativeLyricJob(t, u, s)
	if u.Lyrics.Tools.Online || s.LyricsOnline() {
		t.Fatal("offline preference was not saved")
	}
	lyricsview.ChangeLyricPreferences(u, "start")
	runNativeLyricJob(t, u, s)
	if !strings.Contains(u.Message, "activa") || fake.count() != 0 {
		t.Fatal("offline batch did not reject")
	}
	u.Lyrics.Tools.Settings = false
	lyricsview.SearchLyrics(u)
	runNativeLyricJob(t, u, s)
	if fake.count() != 0 {
		t.Fatal("offline foreground search used network")
	}
	lyricsview.ChangeLyricPreferences(u, "toggle")
	runNativeLyricJob(t, u, s)
	lyricsview.SearchLyrics(u)
	runNativeLyricJob(t, u, s)
	if fake.count() == 0 || !u.Lyrics.Data.Synced {
		t.Fatal("explicit fake lookup failed")
	}
}

func TestLyricsQueueFullPreservesDraftAndAllowsRetry(t *testing.T) {
	svc, song := lyricsTestService(t, onlineSong("unused"))
	u := nativeLyricsTestUI(svc, song)
	u.Lyrics.TrackID = "previous"
	u.Lyrics.Generation = 7
	u.Lyrics.Editing = true
	u.Lyrics.Editor.SetText("Borrador")
	for len(u.Jobs) < cap(u.Jobs) {
		u.Jobs <- func(ui.Service) error { return nil }
	}

	lyricsview.OpenLyrics(u, song.ID)
	window.Drain(u)
	if u.Message == "" || !u.Lyrics.Loaded || u.Lyrics.TrackID != "previous" || u.Lyrics.Generation != 7 ||
		!u.Lyrics.Editing || u.Lyrics.Editor.Text() != "Borrador" {
		t.Fatalf("rejected request changed the editor: track=%q loaded=%v generation=%d message=%q", u.Lyrics.TrackID, u.Lyrics.Loaded, u.Lyrics.Generation, u.Message)
	}
	for len(u.Jobs) > 0 {
		runNativeLyricJob(t, u, svc)
	}
	lyricsview.OpenLyrics(u, song.ID)
	if u.Lyrics.Loaded || u.Lyrics.Generation != 8 || len(u.Jobs) != 1 {
		t.Fatal("expected one pending lyric request after retry")
	}
	runNativeLyricJob(t, u, svc)
	if !u.Lyrics.Loaded || u.Lyrics.TrackID != song.ID || u.Lyrics.Editing || u.Message != "" {
		t.Fatalf("retry did not complete for the new track: %q", u.Message)
	}
}

func TestFullQueueDoesNotOpenLyricsPreferencesOrInvalidatePendingResults(t *testing.T) {
	u := nativeLyricsTestUI(nil, ui.Song{ID: "song"})
	u.Jobs = make(chan session.Command)
	u.Page = "Ajustes"
	lyricsview.OpenSettings(u)
	if u.Page != "Ajustes" || u.Lyrics.Tools.Busy || u.Lyrics.Tools.Settings {
		t.Fatal("preferences left in loading state without a job")
	}
	u.Page = "Letras"
	u.Lyrics.Generation = 3
	u.Lyrics.Editor.SetText("Letra pendiente")
	lyricsview.SearchLyrics(u)
	lyricsview.SaveLyrics(u)
	if !u.Lyrics.Loaded || u.Lyrics.Tools.Searching || u.Lyrics.Generation != 3 {
		t.Fatal("rejected lyric operation invalidated the current result")
	}
}
