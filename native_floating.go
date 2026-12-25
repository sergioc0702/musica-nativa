//go:build gio

package main

import (
	"fmt"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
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
		nativeFloatHit(g, image.Rect(x+8, y+3, x+ww-152, y+46), &f.move, pointer.CursorGrab)
		glyphs := [3][]byte{icons.AVLibraryMusic, icons.AVPlaylistPlay, icons.AVEqualizer}
		icon(g, x+15, y+15, 22, glyphs[i], coral)
		u.cardTitle(g, x+45, y+3, ww-200, 43, nativeFloatTitles[i])
		if u.button(g, fmt.Sprintf("float-full-%d", i), x+ww-152, y+7, 104, 32, icons.ActionOpenInNew, "Vista", surfaceRaised()) {
			f.open = false
			if i == floatLyrics {
				if cur.ID != "" {
					u.openLyrics(cur.ID)
				}
			} else {
				u.navigate(nativeFloatTitles[i])
			}
		}
		if u.button(g, fmt.Sprintf("float-close-%d", i), x+ww-42, y+7, 32, 32, icons.NavigationClose, "", ink{}, "Cerrar panel") {
			f.open = false
		}
		divider(g, x+12, y+48, ww-24)
		if !f.open {
			continue
		}
		switch i {
		case floatLyrics:
			u.floatLyrics(g, x+14, y+54, ww-28, hh-74, p, cur, f)
		case floatQueue:
			u.floatQueue(g, x+14, y+54, ww-28, hh-74, p, f)
		case floatEQ:
			u.floatEqualizer(g, x+14, y+54, ww-28, hh-74, p, f)
		}
		nativeFloatHit(g, image.Rect(r.Max.X-23, r.Max.Y-23, r.Max.X, r.Max.Y), &f.resize, pointer.CursorSouthEastResize)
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
			l, err := s.lyricsForTrack(id, false)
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
	u.playbackTrackCard(g, x, y, w, 76, t, "LETRA ACTUAL", "")
	if f.lyricID != t.ID || !f.lyricLoaded {
		u.caption(g, x, y+68, w, 32, "Cargando letra local…", muted)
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
		u.text(g, x, y+84, w, 56, msg, nativeTextStyle{Size: typeBody, Color: muted, Lines: 2})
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
	area(g, x, y+82, w, max(1, h-82), func(g ctx) {
		material.List(u.th, &f.list).Layout(g, len(l.Lines), func(g ctx, i int) dim {
			u.drawNativeLyricRow(g, w, 64, l.Lines[i], l.Synced, i == a, p.PositionMs)
			return dim{Size: image.Pt(px(g, w-14), px(g, 64))}
		})
	})
}
func (u *ui) floatQueue(g ctx, x, y, w, h int, p PlaybackState, f *nativeFloat) {
	u.text(g, x, y, w, 28, fmt.Sprintf("%d pistas · orden de reproducción", len(u.queue)), nativeTextStyle{Size: typeCaption, Color: muted})
	if len(u.queue) == 0 {
		u.caption(g, x, y+38, w, 30, "No hay canciones en cola.", muted)
		return
	}
	area(g, x, y+32, w, max(1, h-32), func(g ctx) {
		material.List(u.th, &f.list).Layout(g, len(u.queue), func(g ctx, i int) dim {
			t := u.queue[i]
			fill := ink{}
			if t.Path == p.Path {
				fill = active
			}
			if u.button(g, fmt.Sprintf("float-queue-%d:%s", i, t.ID), 0, 2, w-14, 48, nil, "", fill, t.Title) {
				u.playNativeQueueSnapshot(u.queue, i)
			}
			u.artRounded(g, 8, 9, 34, t, 96, radiusMD)
			if t.Path == p.Path {
				box(g, 1, 10, 3, 32, radiusPill, coral)
			}
			u.text(g, 52, 2, w-72, 24, t.Title, nativeTextStyle{Size: typeUI, Bold: true})
			u.caption(g, 52, 26, w-72, 20, t.Artist, muted)
			return dim{Size: image.Pt(px(g, w-14), px(g, 52))}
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
			st := s.player.State()
			s.SetEqualizer(!st.EqualizerOn, st.Equalizer)
			return nil
		})
	}
	if u.button(g, "float-eq-reset", x+118, y, 116, 32, nil, "Restablecer", line) {
		u.send(func(s *LibraryService) error {
			st := s.player.State()
			s.SetEqualizer(st.EqualizerOn, make([]float64, 10))
			return nil
		})
	}
	u.caption(g, x, y+36, w, 24, "Preajuste: "+nativeEQPresetName(p.Equalizer), muted)
	area(g, x, y+64, w, max(1, h-64), func(g ctx) {
		material.List(u.th, &f.list).Layout(g, len(nativeEQPresets)+10, func(g ctx, i int) dim {
			if i >= 10 {
				preset := nativeEQPresets[i-10]
				fill := line
				if slices.Equal(preset.bands, p.Equalizer) {
					fill = active
				}
				if u.buttonLeading(g, "float-preset-"+preset.id, 0, 2, w-14, 34, nil, preset.name, fill) {
					u.setNativePreset(preset.id)
				}
				return dim{Size: image.Pt(px(g, w-14), px(g, 40))}
			}
			band := i
			gain := 0.0
			if band < len(p.Equalizer) {
				gain = p.Equalizer[band]
			}
			frequency := nativeEQFrequencies[band]
			box(g, 0, 2, w-14, 36, radiusMD, surfaceRaised())
			u.caption(g, 4, 0, 76, 38, frequency, fg)
			area(g, 83, 0, w-160, 38, func(g ctx) {
				u.eqBandSlider(g, &f.eq[band], band, gain, layout.Horizontal)
			})
			u.caption(g, w-71, 0, 63, 38, fmt.Sprintf("%+.1f dB", gain), muted)
			return dim{Size: image.Pt(px(g, w-14), px(g, 42))}
		})
	})
}
