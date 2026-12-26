//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	"slices"
)

var nativeFloatTitles = [3]string{"Letras", "Cola", "Ecualizador"}

type floatLyricsResult struct {
	id     string
	lyrics Lyrics
	err    error
}

func (u *ui) floatTone(i int) ink {
	if u.shell.panels[i].open {
		return active
	}
	return ink{}
}
func (u *ui) drawFloating(g ctx, w, h int, p PlaybackState, cur song) {
	for i := range u.shell.panels {
		if u.shell.panels[i].open {
			u.shell.updateFloat(g, i, w, h)
		}
	}
	for _, i := range u.shell.order() {
		f := &u.shell.panels[i]
		r := f.rect
		x, y, ww, hh := r.Min.X, r.Min.Y, r.Dx(), r.Dy()
		nativeFloatBlock(g, r, &f.blocker)
		if u.auroraChrome {
			box(g, x, y+2, ww, hh, radiusXL, withAlpha(rgb(0), 64))
			nativeDrawAuroraGradient(g, r, radiusXL, false, nativeAuroraPanel)
		} else {
			cardRaised(g, x, y, ww, hh, radiusXL, panel)
		}
		border := lineStrong()
		if u.shell.top() == i {
			border = accentBorder()
		}
		strokeBox(g, x+1, y+1, ww-2, hh-2, radiusXL-1, 1, border)
		q := geom.FloatChromeGeometry(r)
		nativeFloatHit(g, q.Drag, &f.move, pointer.CursorGrab)
		glyphs := [3][]byte{icons.Library, icons.ListStart, icons.SlidersHorizontal}
		icon(g, q.Icon.Min.X, q.Icon.Min.Y, q.Icon.Dx(), glyphs[i], coral)
		u.text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), nativeFloatTitles[i], nativeTextStyle{Size: typeTitle, Bold: true})
		if u.button(g, fmt.Sprintf("float-full-%d", i), q.Expand.Min.X, q.Expand.Min.Y, q.Expand.Dx(), q.Expand.Dy(), icons.ExternalLink, "Ampliar", ink{}, "Abrir vista de "+nativeFloatTitles[i]) {
			f.open = false
			if i == floatLyrics {
				if cur.ID != "" {
					u.openLyrics(cur.ID)
				}
			} else {
				u.navigate(nativeFloatTitles[i])
			}
		}
		if u.button(g, fmt.Sprintf("float-close-%d", i), q.Close.Min.X, q.Close.Min.Y, q.Close.Dx(), q.Close.Dy(), icons.X, "", ink{}, "Cerrar panel") {
			f.open = false
		}
		divider(g, x+12, y+48, ww-24)

		if !f.open {
			continue
		}
		switch i {
		case floatLyrics:
			u.floatLyrics(g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), p, cur, f)
		case floatQueue:
			u.floatQueue(g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), p, f)
		case floatEQ:
			u.floatEqualizer(g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), p, f)
		}
		nativeFloatHit(g, q.Resize, &f.resize, pointer.CursorSouthEastResize)
		box(g, r.Max.X-15, r.Max.Y-9, 7, 2, 1, muted)
		box(g, r.Max.X-10, r.Max.Y-14, 2, 7, 1, muted)
	}
}
func (u *ui) floatLyrics(g ctx, x, y, w, h int, p PlaybackState, t song, f *nativeFloat) {
	if p.Path == "" || t.ID == "" {
		u.caption(g, x, y, w, 35, "Reproduce una canción para ver su letra.", muted)
		return
	}
	if f.lyricID != t.ID {
		id := t.ID
		// Enqueue only once per track; retry if the command queue was full.
		select {
		case u.jobs <- func(s *LibraryService) error {
			l, err := s.NativeLyrics(id)
			select {
			case u.floatLyricsResults <- floatLyricsResult{id, l, err}:
			case <-u.stop:
			}
			return nil
		}:
			f.lyricID = id
			f.lyricLoaded = false
			f.lyricActive = -1
			f.list.ScrollTo(0)
		default:
		}
	}
	// Compact track context; the window heading already says Letras.
	box(g, x, y, w, 56, radiusLG, blendTheme(panel, coral, 5))
	u.artRounded(g, x+8, y+6, 44, t, 96, radiusMD)
	u.text(g, x+64, y+4, w-76, 25, t.Title, nativeTextStyle{Size: typeBody, Bold: true})
	u.caption(g, x+64, y+29, w-76, 21, t.Artist, muted)
	if f.lyricID != t.ID || !f.lyricLoaded {
		u.caption(g, x, y+62, w, 32, "Cargando letra local.", muted)
		return
	}

	l := f.lyrics
	if !l.Found || l.Instrumental {
		msg := l.Message
		if l.Instrumental {
			msg = "Pista instrumental"
		}
		if msg == "" {
			msg = "Sin letra local. Abre la vista para añadirla."
		}
		u.text(g, x, y+64, w, 56, msg, nativeTextStyle{Size: typeBody, Color: muted, Lines: 2})
		return
	}
	a := -1
	if l.Synced {
		a = lyricActiveLine(l.Lines, p.PositionMs)
	}
	if a != f.lyricActive {
		f.lyricActive = a
		if a >= 0 {
			f.list.ScrollTo(max(0, a-1))
		}
	}
	area(g, x, y+64, w, max(1, h-64), func(g ctx) {
		material.List(u.th, &f.list).Layout(g, len(l.Lines), func(g ctx, i int) dim {
			line := l.Lines[i]
			selected := i == a
			// Keep the existing word-by-word synchronizer untouched.
			if selected && len(line.Words) > 0 {
				u.drawNativeLyricRow(g, w, 66, line, l.Synced, true, p.PositionMs)
				return dim{Size: image.Pt(px(g, w-14), px(g, 66))}
			}
			return u.floatLyricTextRow(g, w-14, line, l.Synced, selected)
		})
	})
}

func (u *ui) floatLyricTextRow(g ctx, w int, lineData LyricLine, synced, selected bool) dim {
	left := 12
	if synced {
		left = 66
	}
	size := typeBody
	color := fg
	if synced && !selected {
		color = muted
	}
	if selected {
		size = typeTitle
	}
	// Shape one time, then paint its backdrop and replay the recorded text.
	// Long lines can wrap naturally instead of clipping to a fixed row height.
	rec := op.Record(g.Ops)
	tg := g
	tg.Constraints = layout.Constraints{Max: image.Pt(px(g, max(1, w-left-10)), px(g, 1200))}
	label := material.Label(u.th, unit.Sp(size), lineData.Text)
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
		box(g, 0, 2, w, height-4, radiusLG, blendTheme(panel, coral, 10))
		box(g, 3, 9, 3, height-18, radiusPill, coral)
	}
	if synced {
		tone := muted
		if selected {
			tone = coral
		}
		u.playbackAlignedText(g, 8, 0, 50, height, clock(int(lineData.TimeMs/1000)), nativeTextStyle{Size: typeCaption, Color: tone, Bold: selected, Align: text.Middle})
	}
	off := op.Offset(image.Pt(px(g, left), px(g, (height-textH)/2))).Push(g.Ops)
	call.Add(g.Ops)
	off.Pop()
	return dim{Size: image.Pt(px(g, w), px(g, height))}
}

func (u *ui) floatQueue(g ctx, x, y, w, h int, p PlaybackState, f *nativeFloat) {
	_, at, total := u.service.NativeQueueViewState()
	_, activeIndex := nativeQueueHeaderTrack(u.queue, p.Path, at, total)
	info := fmt.Sprintf("%d pistas", len(u.queue))
	if activeIndex >= 0 {
		info += fmt.Sprintf(" · %d de %d", activeIndex+1, total)
	}
	u.text(g, x, y, w, 27, info, nativeTextStyle{Size: typeCaption, Color: muted})
	if len(u.queue) == 0 {
		u.caption(g, x, y+34, w, 30, "Tu cola está vacía.", muted)
		return
	}
	rowW := w - 14
	q := geom.FloatQueueRowGeometry(rowW)
	area(g, x, y+30, w, max(1, h-30), func(g ctx) {
		material.List(u.th, &f.list).Layout(g, len(u.queue), func(g ctx, i int) dim {
			t := u.queue[i]
			current := i == activeIndex
			if current {
				box(g, 0, 2, rowW, q.Row.Dy()-4, radiusMD, blendTheme(panel, coral, 10))
				box(g, 2, 9, 3, q.Row.Dy()-18, radiusPill, coral)
			}
			id := fmt.Sprintf("float-queue-%d:%s", i, t.ID)
			hit := u.button(g, id, 0, 2, rowW, q.Row.Dy()-4, nil, "", ink{}, "Reproducir "+t.Title)
			tone := muted
			titleColor := fg
			if current {
				tone = coral
				titleColor = coral
			}
			u.playbackAlignedText(g, q.Rank.Min.X, q.Rank.Min.Y, q.Rank.Dx(), q.Rank.Dy(), fmt.Sprint(i+1), nativeTextStyle{Size: typeMicro, Color: tone, Align: text.Middle})
			u.artRounded(g, q.Art.Min.X, q.Art.Min.Y, q.Art.Dx(), t, 96, radiusSM)
			u.text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), t.Title, nativeTextStyle{Size: typeUI, Color: titleColor, Bold: true})
			u.caption(g, q.Artist.Min.X, q.Artist.Min.Y, q.Artist.Dx(), q.Artist.Dy(), t.Artist, muted)
			u.playbackAlignedText(g, q.Duration.Min.X, q.Duration.Min.Y, q.Duration.Dx(), q.Duration.Dy(), clock(t.DurationSeconds), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
			if i+1 < len(u.queue) {
				box(g, q.Title.Min.X, q.Row.Dy()-1, rowW-q.Title.Min.X-8, 1, 0, withAlpha(line, 130))
			}
			if hit {
				u.playNativeQueueSnapshot(u.queue, i)
			}
			return dim{Size: image.Pt(px(g, rowW), px(g, q.Row.Dy()))}
		})
	})
}

func (u *ui) floatEqualizer(g ctx, x, y, w, h int, p PlaybackState, f *nativeFloat) {
	label := "Activar"
	tone := line
	if p.EqualizerOn {
		label = "Desactivar"
		tone = active
	}
	if u.button(g, "float-eq-enable", x, y, 110, 32, nil, label, tone) {
		u.send(func(s *LibraryService) error {
			st := s.NativePlayback()
			s.SetEqualizer(!st.EqualizerOn, st.Equalizer)
			return nil
		})
	}
	if u.button(g, "float-eq-reset", x+118, y, 116, 32, nil, "Restablecer", ink{}) {
		u.send(func(s *LibraryService) error {
			st := s.NativePlayback()
			s.SetEqualizer(st.EqualizerOn, make([]float64, 10))
			return nil
		})
	}
	u.caption(g, x, y+32, w, 22, "Preajuste: "+nativeEQPresetName(p.Equalizer), muted)
	rowW := w - 14
	q := geom.FloatEQRowGeometry(rowW)
	area(g, x, y+54, w, max(1, h-54), func(g ctx) {
		rows := (len(nativeEQPresets) + 1) / 2
		material.List(u.th, &f.list).Layout(g, 11+rows, func(g ctx, i int) dim {
			if i == 10 {
				u.cardTitle(g, 4, 0, rowW-8, 30, "Preajustes")
				return dim{Size: image.Pt(px(g, rowW), px(g, 32))}
			}
			if i > 10 {
				cells := geom.ActionCells(image.Rect(0, 2, rowW, 34), 2, 8)
				start := (i - 11) * 2
				for j, c := range cells {
					if start+j >= len(nativeEQPresets) {
						break
					}
					preset := nativeEQPresets[start+j]
					fill := surfaceRaised()
					if slices.Equal(preset.bands, p.Equalizer) {
						fill = active
					}
					if u.playbackAction(g, "float-preset-"+preset.id, c, nil, preset.name, fill) {
						u.setNativePreset(preset.id)
					}
				}
				return dim{Size: image.Pt(px(g, rowW), px(g, 38))}
			}
			gain := eqGain(p, i)
			u.text(g, q.Frequency.Min.X, 0, q.Frequency.Dx(), q.Frequency.Dy(), nativeEQFrequencies[i], nativeTextStyle{Size: typeCaption, Color: fg, Bold: true})
			area(g, q.Slider.Min.X, q.Slider.Min.Y, q.Slider.Dx(), q.Slider.Dy(), func(g ctx) { u.eqBandSlider(g, &f.eq[i], i, gain, layout.Horizontal) })
			color := muted
			if gain != 0 {
				color = coral
			}
			u.playbackAlignedText(g, q.Value.Min.X, 0, q.Value.Dx(), q.Value.Dy(), fmt.Sprintf("%+.1f dB", gain), nativeTextStyle{Size: typeMicro, Color: color, Align: text.End})
			if i < 9 {
				box(g, q.Frequency.Min.X, q.Row.Dy()-1, rowW-8, 1, 0, withAlpha(line, 115))
			}
			return dim{Size: image.Pt(px(g, rowW), px(g, q.Row.Dy()))}
		})
	})
}
