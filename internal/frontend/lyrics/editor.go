package lyrics

import (
	"path/filepath"
	"strconv"
	"strings"

	"gioui.org/io/key"
	"gioui.org/layout"

	"musica-nativa/internal/domain/lyrics"
	"musica-nativa/internal/frontend/ui"
)

func BeginTiming(u *ui.State) {
	d := &u.Lyrics.Timing
	if d.ID != u.Lyrics.TrackID || d.Draft == nil {
		*d = ui.TimingState{ID: u.Lyrics.TrackID, Draft: lyrics.NewDraft(u.Lyrics.Data.Text)}
		d.List.Axis = layout.Vertical
		d.MarkInput.SingleLine = true
		d.OffsetInput.SingleLine = true
		d.OffsetInput.SetText("100")
		d.ExportPath.SingleLine = true
		var raw []string
		for _, l := range d.Draft {
			raw = append(raw, l.Text)
		}
		d.Base.SetText(strings.Join(raw, "\n"))
	}
	d.Open = true
	d.ShowText = len(d.Draft) == 0
	d.ExportOpen = false
	SelectTimingRow(u, d.Row)
	u.Message = ""
}

func SelectTimingRow(u *ui.State, i int) {
	d := &u.Lyrics.Timing
	d.Row = max(0, min(i, len(d.Draft)-1))
	d.WordIndex = 0
	d.List.ScrollTo(d.Row)
	RefreshMarkInput(u)
}

func nativeTimingWords(u *ui.State) []lyrics.Word {
	d := &u.Lyrics.Timing
	if len(d.Draft) == 0 || d.Row < 0 || d.Row >= len(d.Draft) {
		return nil
	}
	l := d.Draft[d.Row]
	if len(l.Words) > 0 {
		return l.Words
	}
	return lyrics.SplitWords(l.Text)
}

func nativeSelectedTime(u *ui.State) int64 {
	d := &u.Lyrics.Timing
	if d.Row < 0 || d.Row >= len(d.Draft) {
		return lyrics.Unmarked
	}
	if !d.Word {
		return d.Draft[d.Row].TimeMs
	}
	words := nativeTimingWords(u)
	if d.WordIndex < 0 || d.WordIndex >= len(words) {
		return lyrics.Unmarked
	}
	return words[d.WordIndex].TimeMs
}

func RefreshMarkInput(u *ui.State) {
	at := nativeSelectedTime(u)
	if at >= 0 {
		u.Lyrics.Timing.MarkInput.SetText(strconv.FormatInt(at, 10))
	} else {
		u.Lyrics.Timing.MarkInput.SetText("")
	}
}

func MoveTimingSelection(u *ui.State, delta int) {
	d := &u.Lyrics.Timing
	if d.Word {
		n := len(nativeTimingWords(u))
		if n > 0 && d.WordIndex+delta >= 0 && d.WordIndex+delta < n {
			d.WordIndex += delta
			RefreshMarkInput(u)
			return
		}
		if delta < 0 && d.Row > 0 {
			SelectTimingRow(u, d.Row-1)
			d.WordIndex = max(0, len(nativeTimingWords(u))-1)
			RefreshMarkInput(u)
			return
		}
	}
	if (delta < 0 && d.Row == 0) || (delta > 0 && d.Row+1 >= len(d.Draft)) {
		return
	}
	SelectTimingRow(u, d.Row+delta)
}

func timingDuration(u *ui.State, p ui.PlaybackState) int64 {
	t := u.ByID[u.Lyrics.TrackID]
	if p.Path == t.Path && p.DurationMs > 0 {
		return p.DurationMs
	}
	return int64(t.DurationSeconds) * 1000
}

func ApplyMark(u *ui.State, at int64, p ui.PlaybackState, advance bool) {
	d := &u.Lyrics.Timing
	if err := d.Draft.Mark(d.Row, d.WordIndex, d.Word, at, timingDuration(u, p)); err != nil {
		u.Message = err.Error()
		return
	}
	u.Message = ""
	if advance {
		MoveTimingSelection(u, 1)
	} else {
		RefreshMarkInput(u)
	}
}

func CaptureMark(u *ui.State, p ui.PlaybackState) {
	if p.Path == "" || p.Path != u.ByID[u.Lyrics.TrackID].Path {
		u.Message = "Reproduce esta pista antes de marcar sus tiempos"
		return
	}
	ApplyMark(u, p.PositionMs, p, true)
}

func PrepareTiming(u *ui.State) {
	d := &u.Lyrics.Timing
	text := d.Base.Text()
	if len(text) > lyrics.MaxExportBytes {
		u.Message = "El texto supera 2 MB"
		return
	}
	if err := lyrics.ValidateInput(text); err != nil {
		u.Message = err.Error()
		return
	}
	draft := lyrics.NewDraft(text)
	if len(draft) == 0 {
		u.Message = "Pega o escribe al menos una línea"
		return
	}
	if len(draft) > 20000 {
		u.Message = "Demasiadas líneas"
		return
	}
	d.Draft = draft
	d.ShowText = false
	SelectTimingRow(u, 0)
	u.Message = ""
}

func shiftNativeTiming(u *ui.State, delta int64, p ui.PlaybackState) {
	u.Lyrics.Timing.Draft.Shift(delta, timingDuration(u, p))
	RefreshMarkInput(u)
	u.Message = ""
}

func TimingSave(u *ui.State, p ui.PlaybackState) {
	if u.Lyrics.Timing.Saving {
		return
	}
	text, err := u.Lyrics.Timing.Draft.Serialize(timingDuration(u, p))
	if err != nil {
		u.Message = err.Error()
		return
	}
	u.Lyrics.Timing.Saving = true
	u.Lyrics.Editor.SetText(text)
	SaveLyrics(u)
}

func TimingExport(u *ui.State, p ui.PlaybackState) {
	text, err := u.Lyrics.Timing.Draft.Serialize(timingDuration(u, p))
	if err != nil {
		u.Message = err.Error()
		return
	}
	path := strings.Trim(strings.TrimSpace(u.Lyrics.Timing.ExportPath.Text()), "\"")
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".lrc") {
		u.Message = "Escribe una ruta absoluta de archivo .lrc"
		return
	}
	sent := nativeLyricEnqueue(u, func(s ui.Service) error {
		err := s.ExportLyrics(path, text)
		publishNativeLyricTool(u, ui.LyricToolResult{Message: "Archivo LRC exportado", Err: err})
		return nil
	})
	if sent {
		u.Lyrics.Timing.ExportOpen = false
	}
}

func LyricsKeyboard(u *ui.State, g ui.Context) bool {
	if u.Page != "Letras" || !u.Lyrics.Timing.Open {
		return false
	}
	d := &u.Lyrics.Timing
	if g.Focused(&d.Base) || g.Focused(&d.MarkInput) || g.Focused(&d.OffsetInput) || g.Focused(&d.ExportPath) {
		return true
	}
	if d.ShowText || d.ExportOpen || g.Focused(&u.Search) || u.Lyrics.Tools.Settings {
		return false
	}
	if ev, ok := g.Event(key.Filter{Name: "M"}, key.Filter{Name: "W"}); ok {
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			d.Word = e.Name == "W"
			CaptureMark(u, u.PlaybackState())
		}
		return true
	}
	return false
}
