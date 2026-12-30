package player

import (
	"fmt"
	"image"
	"slices"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	lyricsview "musica-nativa/internal/frontend/lyrics"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/ui"
)

func floatTone(u *ui.State, i int) ui.Ink {
	if u.Shell.Panels[i].Open {
		return ui.Active
	}
	return ui.Ink{}
}

func DrawFloating(u *ui.State, g ui.Context, w, h int, p ui.PlaybackState, cur ui.Song) {
	for i := range u.Shell.Panels {
		if u.Shell.Panels[i].Open {
			u.Shell.UpdateFloat(g, i, w, h)
		}
	}
	for _, i := range u.Shell.Order() {
		f := &u.Shell.Panels[i]
		r := f.Rect
		x, y, ww, hh := r.Min.X, r.Min.Y, r.Dx(), r.Dy()
		ui.FloatBlock(g, r, &f.Blocker)
		if u.AuroraChrome {
			ui.Box(g, x, y+2, ww, hh, ui.RadiusXL, ui.WithAlpha(palette.RGB(0), 64))
			scenes.DrawAuroraGradient(g, r, ui.RadiusXL, false, scenes.AuroraPanel)
		} else {
			ui.CardRaised(g, x, y, ww, hh, ui.RadiusXL, ui.Panel)
		}
		border := ui.LineStrong()
		if u.Shell.Top() == i {
			border = ui.AccentBorder()
		}
		ui.StrokeBox(g, x+1, y+1, ww-2, hh-2, ui.RadiusXL-1, 1, border)
		q := geom.FloatChromeGeometry(r)
		ui.FloatHit(g, q.Drag, &f.Move, pointer.CursorGrab)
		glyphs := [3][]byte{icons.Library, icons.ListStart, icons.SlidersHorizontal}
		ui.Icon(g, q.Icon.Min.X, q.Icon.Min.Y, q.Icon.Dx(), glyphs[i], ui.Coral)
		u.Text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), ui.FloatTitles[i], ui.TextStyle{Size: ui.TypeTitle, Bold: true})
		if u.Button(g, fmt.Sprintf("float-full-%d", i), q.Expand.Min.X, q.Expand.Min.Y, q.Expand.Dx(), q.Expand.Dy(), icons.ExternalLink, "Ampliar", ui.Ink{}, "Abrir vista de "+ui.FloatTitles[i]) {
			f.Open = false
			if i == ui.FloatLyrics {
				if cur.ID != "" {
					lyricsview.OpenLyrics(u, cur.ID)
				}
			} else {
				u.Navigate(ui.FloatTitles[i])
			}
		}
		if u.Button(g, fmt.Sprintf("float-close-%d", i), q.Close.Min.X, q.Close.Min.Y, q.Close.Dx(), q.Close.Dy(), icons.X, "", ui.Ink{}, "Cerrar panel") {
			f.Open = false
		}
		ui.Divider(g, x+12, y+48, ww-24)

		if !f.Open {
			continue
		}
		switch i {
		case ui.FloatLyrics:
			floatLyrics(u, g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), p, cur, f)
		case ui.FloatQueue:
			floatQueue(u, g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), p, f)
		case ui.FloatEQ:
			floatEqualizer(u, g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), p, f)
		}
		ui.FloatHit(g, q.Resize, &f.Resize, pointer.CursorSouthEastResize)
		ui.Box(g, r.Max.X-15, r.Max.Y-9, 7, 2, 1, ui.Muted)
		ui.Box(g, r.Max.X-10, r.Max.Y-14, 2, 7, 1, ui.Muted)
	}
}

func floatLyrics(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, t ui.Song, f *ui.Float) {
	if p.Path == "" || t.ID == "" {
		u.Caption(g, x, y, w, 35, "Reproduce una canción para ver su letra.", ui.Muted)
		return
	}
	if f.LyricID != t.ID {
		id := t.ID
		// Enqueue only once per track; retry if the command queue was full.
		select {
		case u.Jobs <- func(s ui.Service) error {
			l, err := s.LocalLyrics(id)
			select {
			case u.Lyrics.FloatResults <- ui.FloatLyricsResult{ID: id, Lyrics: l, Err: err}:
			case <-u.Stop:
			}
			return nil
		}:
			f.LyricID = id
			f.LyricLoaded = false
			f.LyricActive = -1
			f.List.ScrollTo(0)
		default:
		}
	}
	// Compact track context; the window heading already says Letras.
	ui.Box(g, x, y, w, 56, ui.RadiusLG, palette.BlendTheme(ui.Panel, ui.Coral, 5))
	u.ArtRounded(g, x+8, y+6, 44, t, 96, ui.RadiusMD)
	u.Text(g, x+64, y+4, w-76, 25, t.Title, ui.TextStyle{Size: ui.TypeBody, Bold: true})
	u.Caption(g, x+64, y+29, w-76, 21, t.Artist, ui.Muted)
	if f.LyricID != t.ID || !f.LyricLoaded {
		u.Caption(g, x, y+62, w, 32, "Cargando letra local.", ui.Muted)
		return
	}

	l := f.Lyrics
	if !l.Found || l.Instrumental {
		msg := l.Message
		if l.Instrumental {
			msg = "Pista instrumental"
		}
		if msg == "" {
			msg = "Sin letra local. Abre la vista para añadirla."
		}
		u.Text(g, x, y+64, w, 56, msg, ui.TextStyle{Size: ui.TypeBody, Color: ui.Muted, Lines: 2})
		return
	}
	a := -1
	if l.Synced {
		a = lyricsview.LyricActiveLine(l.Lines, p.PositionMs)
	}
	if a != f.LyricActive {
		f.LyricActive = a
		if a >= 0 {
			f.List.ScrollTo(max(0, a-1))
		}
	}
	ui.Area(g, x, y+64, w, max(1, h-64), func(g ui.Context) {
		material.List(u.Material, &f.List).Layout(g, len(l.Lines), func(g ui.Context, i int) ui.Dimensions {
			line := l.Lines[i]
			selected := i == a
			// Keep the existing word-by-word synchronizer untouched.
			if selected && len(line.Words) > 0 {
				lyricsview.DrawLyricRow(u, g, w, 66, line, l.Synced, true, p.PositionMs)
				return ui.Dimensions{Size: image.Pt(ui.Px(g, w-14), ui.Px(g, 66))}
			}
			return floatLyricTextRow(u, g, w-14, line, l.Synced, selected)
		})
	})
}

func floatLyricTextRow(u *ui.State, g ui.Context, w int, lineData ui.LyricLine, synced, selected bool) ui.Dimensions {
	left := 12
	if synced {
		left = 66
	}
	size := ui.TypeBody
	color := ui.Foreground
	if synced && !selected {
		color = ui.Muted
	}
	if selected {
		size = ui.TypeTitle
	}
	// Shape one time, then paint its backdrop and replay the recorded text.
	// Long lines can wrap naturally instead of clipping to a fixed row height.
	rec := op.Record(g.Ops)
	tg := g
	tg.Constraints = layout.Constraints{Max: image.Pt(ui.Px(g, max(1, w-left-10)), ui.Px(g, 1200))}
	label := material.Label(u.Material, unit.Sp(size), lineData.Text)
	label.Color = color
	label.LineHeight = unit.Sp(size + 4)
	if selected {
		label.Font.Weight = font.Bold
	}
	d := label.Layout(tg)
	call := rec.Stop()
	textH := int(g.Metric.PxToDp(d.Size.Y) + .99)
	height := geom.FloatLyricHeight(textH)
	if selected {
		ui.Box(g, 0, 2, w, height-4, ui.RadiusLG, palette.BlendTheme(ui.Panel, ui.Coral, 10))
		ui.Box(g, 3, 9, 3, height-18, ui.RadiusPill, ui.Coral)
	}
	if synced {
		tone := ui.Muted
		if selected {
			tone = ui.Coral
		}
		u.PlaybackAlignedText(g, 8, 0, 50, height, ui.Clock(int(lineData.TimeMs/1000)), ui.TextStyle{Size: ui.TypeCaption, Color: tone, Bold: selected, Align: text.Middle})
	}
	off := op.Offset(image.Pt(ui.Px(g, left), ui.Px(g, (height-textH)/2))).Push(g.Ops)
	call.Add(g.Ops)
	off.Pop()
	return ui.Dimensions{Size: image.Pt(ui.Px(g, w), ui.Px(g, height))}
}

func floatQueue(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, f *ui.Float) {
	_, at, total := u.Service.QueueViewState()
	_, activeIndex := nativeQueueHeaderTrack(u.Queue, p.Path, at, total)
	info := fmt.Sprintf("%d pistas", len(u.Queue))
	if activeIndex >= 0 {
		info += fmt.Sprintf(" · %d de %d", activeIndex+1, total)
	}
	u.Text(g, x, y, w, 27, info, ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted})
	if len(u.Queue) == 0 {
		u.Caption(g, x, y+34, w, 30, "Tu cola está vacía.", ui.Muted)
		return
	}
	rowW := w - 14
	q := geom.FloatQueueRowGeometry(rowW)
	ui.Area(g, x, y+30, w, max(1, h-30), func(g ui.Context) {
		material.List(u.Material, &f.List).Layout(g, len(u.Queue), func(g ui.Context, i int) ui.Dimensions {
			t := u.Queue[i]
			current := i == activeIndex
			if current {
				ui.Box(g, 0, 2, rowW, q.Row.Dy()-4, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 10))
				ui.Box(g, 2, 9, 3, q.Row.Dy()-18, ui.RadiusPill, ui.Coral)
			}
			id := fmt.Sprintf("float-queue-%d:%s", i, t.ID)
			hit := u.Button(g, id, 0, 2, rowW, q.Row.Dy()-4, nil, "", ui.Ink{}, "Reproducir "+t.Title)
			tone := ui.Muted
			titleColor := ui.Foreground
			if current {
				tone = ui.Coral
				titleColor = ui.Coral
			}
			u.PlaybackAlignedText(g, q.Rank.Min.X, q.Rank.Min.Y, q.Rank.Dx(), q.Rank.Dy(), fmt.Sprint(i+1), ui.TextStyle{Size: ui.TypeMicro, Color: tone, Align: text.Middle})
			u.ArtRounded(g, q.Art.Min.X, q.Art.Min.Y, q.Art.Dx(), t, 96, ui.RadiusSM)
			u.Text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), t.Title, ui.TextStyle{Size: ui.TypeUI, Color: titleColor, Bold: true})
			u.Caption(g, q.Artist.Min.X, q.Artist.Min.Y, q.Artist.Dx(), q.Artist.Dy(), t.Artist, ui.Muted)
			u.PlaybackAlignedText(g, q.Duration.Min.X, q.Duration.Min.Y, q.Duration.Dx(), q.Duration.Dy(), ui.Clock(t.DurationSeconds), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.End})
			if i+1 < len(u.Queue) {
				ui.Box(g, q.Title.Min.X, q.Row.Dy()-1, rowW-q.Title.Min.X-8, 1, 0, ui.WithAlpha(ui.Line, 130))
			}
			if hit {
				commands.PlayQueueSnapshot(u, u.Queue, i)
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, rowW), ui.Px(g, q.Row.Dy()))}
		})
	})
}

func floatEqualizer(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, f *ui.Float) {
	label := "Activar"
	tone := ui.Line
	if p.EqualizerOn {
		label = "Desactivar"
		tone = ui.Active
	}
	if u.Button(g, "float-eq-enable", x, y, 110, 32, nil, label, tone) {
		u.Send(func(s ui.Service) error {
			s.ToggleEqualizer()
			return nil
		})
	}
	if u.Button(g, "float-eq-reset", x+118, y, 116, 32, nil, "Restablecer", ui.Ink{}) {
		u.Send(func(s ui.Service) error {
			s.ResetEqualizer()
			return nil
		})
	}
	u.Caption(g, x, y+32, w, 22, "Preajuste: "+nativeEQPresetName(p.Equalizer), ui.Muted)
	rowW := w - 14
	q := geom.FloatEQRowGeometry(rowW)
	ui.Area(g, x, y+54, w, max(1, h-54), func(g ui.Context) {
		rows := (len(nativeEQPresets) + 1) / 2
		material.List(u.Material, &f.List).Layout(g, 11+rows, func(g ui.Context, i int) ui.Dimensions {
			if i == 10 {
				u.CardTitle(g, 4, 0, rowW-8, 30, "Preajustes")
				return ui.Dimensions{Size: image.Pt(ui.Px(g, rowW), ui.Px(g, 32))}
			}
			if i > 10 {
				cells := geom.ActionCells(image.Rect(0, 2, rowW, 34), 2, 8)
				start := (i - 11) * 2
				for j, c := range cells {
					if start+j >= len(nativeEQPresets) {
						break
					}
					preset := nativeEQPresets[start+j]
					fill := ui.SurfaceRaised()
					if slices.Equal(preset.bands, p.Equalizer) {
						fill = ui.Active
					}
					if u.PlaybackAction(g, "float-preset-"+preset.id, c, nil, preset.name, fill) {
						SetPreset(u, preset.id)
					}
				}
				return ui.Dimensions{Size: image.Pt(ui.Px(g, rowW), ui.Px(g, 38))}
			}
			gain := ui.EQGain(p, i)
			u.Text(g, q.Frequency.Min.X, 0, q.Frequency.Dx(), q.Frequency.Dy(), ui.EQFrequencies[i], ui.TextStyle{Size: ui.TypeCaption, Color: ui.Foreground, Bold: true})
			ui.Area(g, q.Slider.Min.X, q.Slider.Min.Y, q.Slider.Dx(), q.Slider.Dy(), func(g ui.Context) { u.EQBandSlider(g, &f.Eq[i], i, gain, layout.Horizontal) })
			color := ui.Muted
			if gain != 0 {
				color = ui.Coral
			}
			u.PlaybackAlignedText(g, q.Value.Min.X, 0, q.Value.Dx(), q.Value.Dy(), fmt.Sprintf("%+.1f dB", gain), ui.TextStyle{Size: ui.TypeMicro, Color: color, Align: text.End})
			if i < 9 {
				ui.Box(g, q.Frequency.Min.X, q.Row.Dy()-1, rowW-8, 1, 0, ui.WithAlpha(ui.Line, 115))
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, rowW), ui.Px(g, q.Row.Dy()))}
		})
	})
}
