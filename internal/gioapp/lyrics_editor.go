//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"musica-nativa/internal/core"
	geom "musica-nativa/internal/gioapp/geometry"
	"path/filepath"
	"strconv"
	"strings"
)

type nativeTimingState struct {
	id                                       string
	draft                                    nativeTimingDraft
	open, word, showText, exportOpen, saving bool
	row, wordIndex                           int
	base, markInput, offsetInput, exportPath widget.Editor
	list                                     widget.List
}

func (u *ui) beginNativeTiming() {
	d := &u.timing
	if d.id != u.lyricTrackID || d.draft == nil {
		*d = nativeTimingState{id: u.lyricTrackID, draft: draftNativeTiming(u.lyricData.Text)}
		d.list.Axis = layout.Vertical
		d.markInput.SingleLine = true
		d.offsetInput.SingleLine = true
		d.offsetInput.SetText("100")
		d.exportPath.SingleLine = true
		var raw []string
		for _, l := range d.draft {
			raw = append(raw, l.text)
		}
		d.base.SetText(strings.Join(raw, "\n"))
	}
	d.open = true
	d.showText = len(d.draft) == 0
	d.exportOpen = false
	u.selectNativeTimingRow(d.row)
	u.msg = ""
}
func (u *ui) selectNativeTimingRow(i int) {
	d := &u.timing
	d.row = max(0, min(i, len(d.draft)-1))
	d.wordIndex = 0
	d.list.ScrollTo(d.row)
	u.refreshNativeMarkInput()
}
func (u *ui) nativeTimingWords() []nativeTimingWord {
	d := &u.timing
	if len(d.draft) == 0 || d.row < 0 || d.row >= len(d.draft) {
		return nil
	}
	l := d.draft[d.row]
	if len(l.words) > 0 {
		return l.words
	}
	return nativeSplitTimingWords(l.text)
}
func (u *ui) nativeSelectedTime() int64 {
	d := &u.timing
	if d.row < 0 || d.row >= len(d.draft) {
		return unmarkedNativeTime
	}
	if !d.word {
		return d.draft[d.row].at
	}
	words := u.nativeTimingWords()
	if d.wordIndex < 0 || d.wordIndex >= len(words) {
		return unmarkedNativeTime
	}
	return words[d.wordIndex].at
}
func (u *ui) refreshNativeMarkInput() {
	at := u.nativeSelectedTime()
	if at >= 0 {
		u.timing.markInput.SetText(strconv.FormatInt(at, 10))
	} else {
		u.timing.markInput.SetText("")
	}
}
func (u *ui) moveNativeTimingSelection(delta int) {
	d := &u.timing
	if d.word {
		n := len(u.nativeTimingWords())
		if n > 0 && d.wordIndex+delta >= 0 && d.wordIndex+delta < n {
			d.wordIndex += delta
			u.refreshNativeMarkInput()
			return
		}
		if delta < 0 && d.row > 0 {
			u.selectNativeTimingRow(d.row - 1)
			d.wordIndex = max(0, len(u.nativeTimingWords())-1)
			u.refreshNativeMarkInput()
			return
		}
	}
	if (delta < 0 && d.row == 0) || (delta > 0 && d.row+1 >= len(d.draft)) {
		return
	}
	u.selectNativeTimingRow(d.row + delta)
}
func (u *ui) timingDuration(p PlaybackState) int64 {
	t := u.byID[u.lyricTrackID]
	if p.Path == t.Path && p.DurationMs > 0 {
		return p.DurationMs
	}
	return int64(t.DurationSeconds) * 1000
}
func (u *ui) applyNativeMark(at int64, p PlaybackState, advance bool) {
	d := &u.timing
	if err := d.draft.mark(d.row, d.wordIndex, d.word, at, u.timingDuration(p)); err != nil {
		u.msg = err.Error()
		return
	}
	u.msg = ""
	if advance {
		u.moveNativeTimingSelection(1)
	} else {
		u.refreshNativeMarkInput()
	}
}
func (u *ui) captureNativeMark(p PlaybackState) {
	if p.Path == "" || p.Path != u.byID[u.lyricTrackID].Path {
		u.msg = "Reproduce esta pista antes de marcar sus tiempos"
		return
	}
	u.applyNativeMark(p.PositionMs, p, true)
}
func (u *ui) prepareNativeTiming() {
	d := &u.timing
	text := d.base.Text()
	if len(text) > maxExportedLyricsBytes {
		u.msg = "El texto supera 2 MB"
		return
	}
	if err := validateNativeTimingInput(text); err != nil {
		u.msg = err.Error()
		return
	}
	draft := draftNativeTiming(text)
	if len(draft) == 0 {
		u.msg = "Pega o escribe al menos una línea"
		return
	}
	if len(draft) > 20000 {
		u.msg = "Demasiadas líneas"
		return
	}
	d.draft = draft
	d.showText = false
	u.selectNativeTimingRow(0)
	u.msg = ""
}
func (u *ui) shiftNativeTiming(delta int64, p PlaybackState) {
	u.timing.draft.shift(delta, u.timingDuration(p))
	u.refreshNativeMarkInput()
	u.msg = ""
}
func (u *ui) nativeTimingSave(p PlaybackState) {
	if u.timing.saving {
		return
	}
	text, err := u.timing.draft.serialize(u.timingDuration(p))
	if err != nil {
		u.msg = err.Error()
		return
	}
	u.timing.saving = true
	u.lyricEditor.SetText(text)
	u.saveNativeLyrics()
}
func (u *ui) nativeTimingExport(p PlaybackState) {
	text, err := u.timing.draft.serialize(u.timingDuration(p))
	if err != nil {
		u.msg = err.Error()
		return
	}
	path := strings.Trim(strings.TrimSpace(u.timing.exportPath.Text()), "\"")
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".lrc") {
		u.msg = "Escribe una ruta absoluta de archivo .lrc"
		return
	}
	sent := u.nativeLyricEnqueue(func(s *LibraryService) error {
		err := core.NativeWriteLyricsExport(path, text)
		u.publishNativeLyricTool(nativeLyricToolResult{message: "Archivo LRC exportado", err: err})
		return nil
	})
	if sent {
		u.timing.exportOpen = false
	}
}
func (u *ui) nativeLyricsKeyboard(g ctx) bool {
	if u.page != "Letras" || !u.timing.open {
		return false
	}
	d := &u.timing
	if g.Focused(&d.base) || g.Focused(&d.markInput) || g.Focused(&d.offsetInput) || g.Focused(&d.exportPath) {
		return true
	}
	if d.showText || d.exportOpen || g.Focused(&u.search) || u.lyricTools.settings {
		return false
	}
	if ev, ok := g.Event(key.Filter{Name: "M"}, key.Filter{Name: "W"}); ok {
		if e, ok := ev.(key.Event); ok && e.State == key.Press {
			d.word = e.Name == "W"
			u.captureNativeMark(u.playbackState())
		}
		return true
	}
	return false
}

func (u *ui) timingInput(g ctx, intx, y, w, h int, e *widget.Editor, hint string) {
	u.inputField(g, intx, y, w, h, 8, e, hint, typeBody)
}
func (u *ui) timingPanel(g ctx, x, y, w, h int, p PlaybackState) {
	d := &u.timing
	if d.id != u.lyricTrackID {
		return
	}
	if d.showText {
		u.sectionTitle(g, x, y, w, 34, "Texto base")
		u.caption(g, x, y+34, w, 24, "Preparar reemplaza los tiempos del borrador, no la letra guardada.", muted)
		u.timingInput(g, x, y+62, w, h-112, &d.base, "Pega texto o LRC")
		if u.button(g, "timing_prepare", x, y+h-40, w/2-3, 36, nil, "Preparar líneas", coral) {
			u.prepareNativeTiming()
		}
		if u.button(g, "timing_canceltext", x+w/2+3, y+h-40, w/2-3, 36, nil, "Volver", line) {
			d.showText = false
		}
		return
	}
	if d.exportOpen {
		box(g, x, y, w, 174, radiusXL, panel)
		u.sectionTitle(g, x+12, y+6, w-24, 32, "Exportar LRC")
		u.text(g, x+12, y+38, w-24, 30, "Escribe la ruta completa del archivo nuevo. Nunca se sobrescribe.", nativeTextStyle{Size: typeCaption, Color: muted})
		u.timingInput(g, x+12, y+72, w-24, 38, &d.exportPath, "C:\\Documentos\\letra.lrc")
		if u.button(g, "timing_export_confirm", x, y+122, w/2-3, 36, nil, "Exportar archivo", coral) {
			u.nativeTimingExport(p)
		}
		if u.button(g, "timing_export_cancel", x+w/2+3, y+122, w/2-3, 36, nil, "Cancelar", line) {
			d.exportOpen = false
		}
		return
	}
	marked := 0
	for _, l := range d.draft {
		if l.at >= 0 {
			marked++
		}
	}
	t := u.byID[u.lyricTrackID]
	position := int64(0)
	if p.Path == t.Path {
		position = p.PositionMs
	}
	box(g, x, y, w, 26, radiusMD, surfaceRaised())
	u.text(g, x+10, y, w/2-10, 26, fmt.Sprintf("Marcadas %d/%d", marked, len(d.draft)), nativeTextStyle{Size: typeUI, Color: fg, Bold: true})
	u.playbackAlignedText(g, x+w/2, y, w/2-10, 26, nativeTimeLabel(position)+" / "+nativeTimeLabel(u.timingDuration(p)), nativeTextStyle{Size: typeUI, Color: coral, Bold: true, Align: text.End})
	q := geom.TimingWorkspaceGeometry(w, h)
	if q.Wide {
		u.sectionTitle(g, x, y+36, q.Controls.Dx(), 30, "Marcas y ajustes")
		u.sectionTitle(g, x+q.Lines.Min.X, y+36, q.Lines.Dx(), 30, "Líneas y vista previa")
		u.nativeTimingControls(g, x, y+q.Controls.Min.Y-30, q.Controls.Dx(), p, t, true)
		u.nativeTimingPreview(g, x+q.Lines.Min.X, y+q.Lines.Min.Y+36, q.Lines.Dx(), q.Lines.Dy()-36, p, t, position)
	} else {
		u.nativeTimingControls(g, x, y, q.Controls.Dx(), p, t, false)
		u.nativeTimingPreview(g, x, y+q.Lines.Min.Y, q.Lines.Dx(), q.Lines.Dy(), p, t, position)
	}
	u.timingToolbar(g, x, w, y+h-38, nativeTimingAction{"save", "Guardar tiempos", coral, func() { u.nativeTimingSave(p) }}, nativeTimingAction{"export", "Exportar LRC", line, func() {
		if _, err := d.draft.serialize(u.timingDuration(p)); err != nil {
			u.msg = err.Error()
		} else {
			d.exportOpen = true
		}
	}}, nativeTimingAction{"discard", "Descartar borrador", line, func() { d.open = false; d.draft = nil; d.id = "" }})
}

type nativeTimingAction struct {
	id, title string
	fill      ink
	fn        func()
}

func (u *ui) timingToolbar(g ctx, x, w, top int, actions ...nativeTimingAction) {
	cells := geom.ActionCells(image.Rect(x, top, x+w, top+32), len(actions), 6)
	for i, a := range actions {
		if u.playbackAction(g, "timing_"+a.id, cells[i], nil, a.title, a.fill) {
			a.fn()
		}
	}
}

func (u *ui) nativeTimingControls(g ctx, x, y, w int, p PlaybackState, t song, wide bool) {
	d := &u.timing
	lm, wm := line, line
	if d.word {
		wm = active
	} else {
		lm = active
	}
	u.timingToolbar(g, x, w, y+30, nativeTimingAction{"line", "Línea", lm, func() { d.word = false; u.refreshNativeMarkInput() }}, nativeTimingAction{"word", "Palabra", wm, func() { d.word = true; u.refreshNativeMarkInput() }}, nativeTimingAction{"capture", "Marcar M/W", coral, func() { u.captureNativeMark(p) }}, nativeTimingAction{"text", "Texto", line, func() { d.showText = true }}, nativeTimingAction{"close", "Cerrar", line, func() { d.open = false }})
	u.timingToolbar(g, x, w, y+68, nativeTimingAction{"prev", "Anterior", line, func() { u.moveNativeTimingSelection(-1) }}, nativeTimingAction{"next", "Siguiente", line, func() { u.moveNativeTimingSelection(1) }}, nativeTimingAction{"minus", "−100 ms", line, func() {
		if at := u.nativeSelectedTime(); at >= 0 {
			u.applyNativeMark(max(0, at-100), p, false)
		}
	}}, nativeTimingAction{"plus", "+100 ms", line, func() {
		if at := u.nativeSelectedTime(); at >= 0 {
			u.applyNativeMark(min(nativeTimeLimit(u.timingDuration(p)), at+100), p, false)
		}
	}}, nativeTimingAction{"seek", "Ir a marca", line, func() {
		if at := u.nativeSelectedTime(); at >= 0 && p.Path == t.Path {
			path := p.Path
			u.send(func(s *LibraryService) error {
				if s.NativePlayback().Path != path {
					return fmt.Errorf("La pista cambió")
				}
				s.SeekTo(at)
				return nil
			})
		}
	}})

	selected := "Sin línea seleccionada"
	if d.row < len(d.draft) {
		selected = fmt.Sprintf("%d. %s", d.row+1, d.draft[d.row].text)
	}
	if d.word {
		words := u.nativeTimingWords()
		if d.wordIndex < len(words) {
			selected = fmt.Sprintf("Palabra %d/%d: %s", d.wordIndex+1, len(words), words[d.wordIndex].text)
		}
	}
	box(g, x, y+104, w, 26, radiusMD, blendTheme(panel, coral, 8))
	u.text(g, x+10, y+104, w-20, 26, selected, nativeTextStyle{Size: typeUI, Color: fg, Bold: true})
	a := w / 5
	fieldY := y + 133
	if wide {
		u.caption(g, x, fieldY, w/2, 20, "Marca exacta (ms)", muted)
		u.caption(g, x+2*a, fieldY, w-2*a, 20, "Desfase global (ms)", muted)
		fieldY += 20
	}
	u.timingInput(g, x, fieldY, a-5, 32, &d.markInput, "Marca ms")
	if u.button(g, "timing_set", x+a, fieldY, a-5, 32, nil, "Aplicar ms", line) {
		if n, e := strconv.ParseInt(strings.TrimSpace(d.markInput.Text()), 10, 64); e == nil {
			u.applyNativeMark(n, p, false)
		} else {
			u.msg = "Escribe milisegundos válidos"
		}
	}
	u.timingInput(g, x+2*a, fieldY, a-5, 32, &d.offsetInput, "Global ms")
	adjustment := func(sign int64) {
		n, e := strconv.ParseInt(strings.TrimSpace(d.offsetInput.Text()), 10, 64)
		if e != nil || n < 1 || n > 60000 {
			u.msg = "Desfase entre 1 y 60000 ms"
			return
		}
		u.shiftNativeTiming(sign*n, p)
	}
	if u.button(g, "timing_earlier", x+3*a, fieldY, a-5, 32, nil, "Adelantar", line) {
		adjustment(-1)
	}
	if u.button(g, "timing_later", x+4*a, fieldY, w-4*a, 32, nil, "Retrasar", line) {
		adjustment(1)
	}
	playTitle := "Reproducir"
	if p.Path == t.Path && p.IsPlaying {
		playTitle = "Pausar"
	}
	if u.button(g, "timing_play", x, fieldY+38, a-5, 31, nil, playTitle, line) {
		id := t.ID
		path := t.Path
		u.send(func(s *LibraryService) error {
			if s.NativePlayback().Path == path {
				s.TogglePlayback()
				return nil
			}
			return s.PlayTrack(id)
		})
	}
	if u.button(g, "timing_unword", x+a, fieldY+38, a*2-5, 31, nil, "Quitar marcas palabra", line) {
		if d.row < len(d.draft) {
			d.draft[d.row].words = nil
			u.refreshNativeMarkInput()
		}
	}
}

func (u *ui) nativeTimingPreview(g ctx, x, y, w, h int, p PlaybackState, t song, position int64) {
	d := &u.timing
	preview := "Vista previa: —"
	if p.Path == t.Path {
		i := -1
		for j, l := range d.draft {
			if l.at >= 0 && l.at <= position {
				i = j
			}
		}
		if i >= 0 {
			l := d.draft[i]
			preview = "Vista: " + l.text
			if len(l.words) > 0 {
				var sung, remaining strings.Builder
				for _, word := range l.words {
					if word.at >= 0 && word.at <= position {
						sung.WriteString(word.text)
					} else {
						remaining.WriteString(word.text)
					}
				}
				preview = "Vista: " + sung.String() + " | " + remaining.String()
			}
		}
	}
	box(g, x, y, w, 25, radiusMD, panel)
	u.text(g, x+10, y, w-20, 25, preview, nativeTextStyle{Size: typeUI, Color: coral, Bold: true})
	listHeight := h - 27
	area(g, x, y+27, w, listHeight, func(g ctx) {
		material.List(u.th, &d.list).Layout(g, len(d.draft), func(g ctx, i int) dim {
			l := d.draft[i]
			rowW := w - 14
			fill := panel
			c := muted
			if i == d.row {
				fill = active
				c = coral
			}
			if u.button(g, fmt.Sprintf("timing_line_%d", i%128), 0, 2, rowW, 40, nil, "", fill, l.text) {
				u.selectNativeTimingRow(i)
			}
			if i == d.row {
				box(g, 3, 10, 3, 24, radiusPill, coral)
			}
			u.text(g, 12, 2, 92, 40, nativeTimeLabel(l.at), nativeTextStyle{Size: typeCaption, Color: c, Bold: i == d.row})
			u.text(g, 112, 2, rowW-124, 40, l.text, nativeTextStyle{Size: typeUI, Bold: i == d.row})
			return dim{Size: image.Pt(px(g, rowW), px(g, 44))}
		})
	})
}
