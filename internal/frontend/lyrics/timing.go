package lyrics

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/lyrics"
	geom "musica-nativa/internal/frontend/geometry"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

func timingInput(u *ui.State, g ui.Context, intx, y, w, h int, e *widget.Editor, hint string) {
	u.InputField(g, intx, y, w, h, 8, e, hint, ui.TypeBody)
}

func TimingPanel(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	d := &u.Lyrics.Timing
	if d.ID != u.Lyrics.TrackID {
		return
	}
	if d.ShowText {
		u.SectionTitle(g, x, y, w, 34, "Texto base")
		u.Caption(g, x, y+34, w, 24, "Preparar reemplaza los tiempos del borrador, no la letra guardada.", ui.Muted)
		timingInput(u, g, x, y+62, w, h-112, &d.Base, "Pega texto o LRC")
		if u.Button(g, "timing_prepare", x, y+h-40, w/2-3, 36, nil, "Preparar líneas", ui.Coral) {
			PrepareTiming(u)
		}
		if u.Button(g, "timing_canceltext", x+w/2+3, y+h-40, w/2-3, 36, nil, "Volver", ui.Line) {
			d.ShowText = false
		}
		return
	}
	if d.ExportOpen {
		ui.Box(g, x, y, w, 174, ui.RadiusXL, ui.Panel)
		u.SectionTitle(g, x+12, y+6, w-24, 32, "Exportar LRC")
		u.Text(g, x+12, y+38, w-24, 30, "Escribe la ruta completa del archivo nuevo. Nunca se sobrescribe.", ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted})
		timingInput(u, g, x+12, y+72, w-24, 38, &d.ExportPath, "C:\\Documentos\\letra.lrc")
		if u.Button(g, "timing_export_confirm", x, y+122, w/2-3, 36, nil, "Exportar archivo", ui.Coral) {
			TimingExport(u, p)
		}
		if u.Button(g, "timing_export_cancel", x+w/2+3, y+122, w/2-3, 36, nil, "Cancelar", ui.Line) {
			d.ExportOpen = false
		}
		return
	}
	marked := 0
	for _, l := range d.Draft {
		if l.TimeMs >= 0 {
			marked++
		}
	}
	t := u.ByID[u.Lyrics.TrackID]
	position := int64(0)
	if p.Path == t.Path {
		position = p.PositionMs
	}
	ui.Box(g, x, y, w, 26, ui.RadiusMD, ui.SurfaceRaised())
	u.Text(g, x+10, y, w/2-10, 26, fmt.Sprintf("Marcadas %d/%d", marked, len(d.Draft)), ui.TextStyle{Size: ui.TypeUI, Color: ui.Foreground, Bold: true})
	u.PlaybackAlignedText(g, x+w/2, y, w/2-10, 26, lyrics.TimeLabel(position)+" / "+lyrics.TimeLabel(timingDuration(u, p)), ui.TextStyle{Size: ui.TypeUI, Color: ui.Coral, Bold: true, Align: text.End})
	q := geom.TimingWorkspaceGeometry(w, h)
	if q.Wide {
		u.SectionTitle(g, x, y+36, q.Controls.Dx(), 30, "Marcas y ajustes")
		u.SectionTitle(g, x+q.Lines.Min.X, y+36, q.Lines.Dx(), 30, "Líneas y vista previa")
		nativeTimingControls(u, g, x, y+q.Controls.Min.Y-30, q.Controls.Dx(), p, t, true)
		nativeTimingPreview(u, g, x+q.Lines.Min.X, y+q.Lines.Min.Y+36, q.Lines.Dx(), q.Lines.Dy()-36, p, t, position)
	} else {
		nativeTimingControls(u, g, x, y, q.Controls.Dx(), p, t, false)
		nativeTimingPreview(u, g, x, y+q.Lines.Min.Y, q.Lines.Dx(), q.Lines.Dy(), p, t, position)
	}
	timingToolbar(u, g, x, w, y+h-38, nativeTimingAction{"save", "Guardar tiempos", ui.Coral, func() { TimingSave(u, p) }}, nativeTimingAction{"export", "Exportar LRC", ui.Line, func() {
		if _, err := d.Draft.Serialize(timingDuration(u, p)); err != nil {
			u.Message = err.Error()
		} else {
			d.ExportOpen = true
		}
	}}, nativeTimingAction{"discard", "Descartar borrador", ui.Line, func() { d.Open = false; d.Draft = nil; d.ID = "" }})
}

type nativeTimingAction struct {
	id, title string
	fill      ui.Ink
	fn        func()
}

func timingToolbar(u *ui.State, g ui.Context, x, w, top int, actions ...nativeTimingAction) {
	cells := geom.ActionCells(image.Rect(x, top, x+w, top+32), len(actions), 6)
	for i, a := range actions {
		if u.PlaybackAction(g, "timing_"+a.id, cells[i], nil, a.title, a.fill) {
			a.fn()
		}
	}
}

func nativeTimingControls(u *ui.State, g ui.Context, x, y, w int, p ui.PlaybackState, t ui.Song, wide bool) {
	d := &u.Lyrics.Timing
	lm, wm := ui.Line, ui.Line
	if d.Word {
		wm = ui.Active
	} else {
		lm = ui.Active
	}
	timingToolbar(u, g, x, w, y+30, nativeTimingAction{"line", "Línea", lm, func() { d.Word = false; RefreshMarkInput(u) }}, nativeTimingAction{"word", "Palabra", wm, func() { d.Word = true; RefreshMarkInput(u) }}, nativeTimingAction{"capture", "Marcar M/W", ui.Coral, func() { CaptureMark(u, p) }}, nativeTimingAction{"text", "Texto", ui.Line, func() { d.ShowText = true }}, nativeTimingAction{"close", "Cerrar", ui.Line, func() { d.Open = false }})
	timingToolbar(u, g, x, w, y+68, nativeTimingAction{"prev", "Anterior", ui.Line, func() { MoveTimingSelection(u, -1) }}, nativeTimingAction{"next", "Siguiente", ui.Line, func() { MoveTimingSelection(u, 1) }}, nativeTimingAction{"minus", "−100 ms", ui.Line, func() {
		if at := nativeSelectedTime(u); at >= 0 {
			ApplyMark(u, max(0, at-100), p, false)
		}
	}}, nativeTimingAction{"plus", "+100 ms", ui.Line, func() {
		if at := nativeSelectedTime(u); at >= 0 {
			ApplyMark(u, min(lyrics.TimeLimit(timingDuration(u, p)), at+100), p, false)
		}
	}}, nativeTimingAction{"seek", "Ir a marca", ui.Line, func() {
		if at := nativeSelectedTime(u); at >= 0 && p.Path == t.Path {
			path := p.Path
			u.Send(func(s ui.Service) error {
				if s.Playback().Path != path {
					return fmt.Errorf("La pista cambió")
				}
				s.SeekTo(at)
				return nil
			})
		}
	}})

	selected := "Sin línea seleccionada"
	if d.Row < len(d.Draft) {
		selected = fmt.Sprintf("%d. %s", d.Row+1, d.Draft[d.Row].Text)
	}
	if d.Word {
		words := nativeTimingWords(u)
		if d.WordIndex < len(words) {
			selected = fmt.Sprintf("Palabra %d/%d: %s", d.WordIndex+1, len(words), words[d.WordIndex].Text)
		}
	}
	ui.Box(g, x, y+104, w, 26, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 8))
	u.Text(g, x+10, y+104, w-20, 26, selected, ui.TextStyle{Size: ui.TypeUI, Color: ui.Foreground, Bold: true})
	a := w / 5
	fieldY := y + 133
	if wide {
		u.Caption(g, x, fieldY, w/2, 20, "Marca exacta (ms)", ui.Muted)
		u.Caption(g, x+2*a, fieldY, w-2*a, 20, "Desfase global (ms)", ui.Muted)
		fieldY += 20
	}
	timingInput(u, g, x, fieldY, a-5, 32, &d.MarkInput, "Marca ms")
	if u.Button(g, "timing_set", x+a, fieldY, a-5, 32, nil, "Aplicar ms", ui.Line) {
		if n, e := strconv.ParseInt(strings.TrimSpace(d.MarkInput.Text()), 10, 64); e == nil {
			ApplyMark(u, n, p, false)
		} else {
			u.Message = "Escribe milisegundos válidos"
		}
	}
	timingInput(u, g, x+2*a, fieldY, a-5, 32, &d.OffsetInput, "Global ms")
	adjustment := func(sign int64) {
		n, e := strconv.ParseInt(strings.TrimSpace(d.OffsetInput.Text()), 10, 64)
		if e != nil || n < 1 || n > 60000 {
			u.Message = "Desfase entre 1 y 60000 ms"
			return
		}
		shiftNativeTiming(u, sign*n, p)
	}
	if u.Button(g, "timing_earlier", x+3*a, fieldY, a-5, 32, nil, "Adelantar", ui.Line) {
		adjustment(-1)
	}
	if u.Button(g, "timing_later", x+4*a, fieldY, w-4*a, 32, nil, "Retrasar", ui.Line) {
		adjustment(1)
	}
	playTitle := "Reproducir"
	if p.Path == t.Path && p.IsPlaying {
		playTitle = "Pausar"
	}
	if u.Button(g, "timing_play", x, fieldY+38, a-5, 31, nil, playTitle, ui.Line) {
		id := t.ID
		path := t.Path
		u.Send(func(s ui.Service) error {
			if s.Playback().Path == path {
				s.TogglePlayback()
				return nil
			}
			return s.PlayTrack(id)
		})
	}
	if u.Button(g, "timing_unword", x+a, fieldY+38, a*2-5, 31, nil, "Quitar marcas palabra", ui.Line) {
		if d.Row < len(d.Draft) {
			d.Draft[d.Row].Words = nil
			RefreshMarkInput(u)
		}
	}
}

func nativeTimingPreview(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, t ui.Song, position int64) {
	d := &u.Lyrics.Timing
	preview := "Vista previa: —"
	if p.Path == t.Path {
		i := -1
		for j, l := range d.Draft {
			if l.TimeMs >= 0 && l.TimeMs <= position {
				i = j
			}
		}
		if i >= 0 {
			l := d.Draft[i]
			preview = "Vista: " + l.Text
			if len(l.Words) > 0 {
				var sung, remaining strings.Builder
				for _, word := range l.Words {
					if word.TimeMs >= 0 && word.TimeMs <= position {
						sung.WriteString(word.Text)
					} else {
						remaining.WriteString(word.Text)
					}
				}
				preview = "Vista: " + sung.String() + " | " + remaining.String()
			}
		}
	}
	ui.Box(g, x, y, w, 25, ui.RadiusMD, ui.Panel)
	u.Text(g, x+10, y, w-20, 25, preview, ui.TextStyle{Size: ui.TypeUI, Color: ui.Coral, Bold: true})
	listHeight := h - 27
	ui.Area(g, x, y+27, w, listHeight, func(g ui.Context) {
		material.List(u.Material, &d.List).Layout(g, len(d.Draft), func(g ui.Context, i int) ui.Dimensions {
			l := d.Draft[i]
			rowW := w - 14
			fill := ui.Panel
			c := ui.Muted
			if i == d.Row {
				fill = ui.Active
				c = ui.Coral
			}
			if u.Button(g, fmt.Sprintf("timing_line_%d", i%128), 0, 2, rowW, 40, nil, "", fill, l.Text) {
				SelectTimingRow(u, i)
			}
			if i == d.Row {
				ui.Box(g, 3, 10, 3, 24, ui.RadiusPill, ui.Coral)
			}
			u.Text(g, 12, 2, 92, 40, lyrics.TimeLabel(l.TimeMs), ui.TextStyle{Size: ui.TypeCaption, Color: c, Bold: i == d.Row})
			u.Text(g, 112, 2, rowW-124, 40, l.Text, ui.TextStyle{Size: ui.TypeUI, Bold: i == d.Row})
			return ui.Dimensions{Size: image.Pt(ui.Px(g, rowW), ui.Px(g, 44))}
		})
	})
}
