//go:build gio

package main

import (
	"fmt"
	"gioui.org/io/pointer"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
	"math"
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
		cardRaised(g, x, y, ww, hh, radiusXL, surfaceRaised())
		border := lineStrong()
		if u.shell.top() == i {
			border = accentBorder()
		}
		strokeBox(g, x+1, y+1, ww-2, hh-2, radiusXL-1, 1, border)
		nativeFloatHit(g, image.Rect(x+8, y+3, x+ww-152, y+46), &f.move, pointer.CursorGrab)
		u.cardTitle(g, x+16, y+3, ww-155, 43, nativeFloatTitles[i])
		if u.button(g, fmt.Sprintf("float-full-%d", i), x+ww-152, y+7, 104, 32, icons.ActionOpenInNew, "Abrir vista", line) {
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
	u.cardTitle(g, x, y, w, 33, t.Title)
	u.caption(g, x, y+32, w, 21, t.Artist, muted)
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
		u.text(g, x, y+65, w, 56, msg, nativeTextStyle{Size: typeBody, Color: muted, Lines: 2})
		return
	}
	a := -1
	if l.Synced {
		a = lyricActiveLine(l.Lines, p.PositionMs)
	}
	if a != f.lyricActive {
		f.lyricActive = a
		if a >= 0 {
			f.list.ScrollTo(a)
		}
	}
	area(g, x, y+62, w, max(1, h-62), func(g ctx) {
		material.List(u.th, &f.list).Layout(g, len(l.Lines), func(g ctx, i int) dim {
			c := muted
			if i == a {
				c = accentOn()
				box(g, 0, 2, w-13, 44, radiusMD, coral)
			}
			u.text(g, 8, 0, w-30, 46, l.Lines[i].Text, nativeTextStyle{Size: typeTitle, Color: c, Bold: i == a, Lines: 2})
			return dim{Size: image.Pt(px(g, w-13), px(g, 50))}
		})
	})
}
func (u *ui) floatQueue(g ctx, x, y, w, h int, p PlaybackState, f *nativeFloat) {
	u.caption(g, x, y, w, 28, fmt.Sprintf("%d pistas en cola", len(u.queue)), muted)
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
			u.art(g, 8, 9, 34, t)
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
	if u.button(g, "float-eq-enable", x, y, 110, 32, icons.AVEqualizer, label, tone) {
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
	area(g, x, y+42, w, max(1, h-42), func(g ctx) {
		material.List(u.th, &f.list).Layout(g, len(nativeEQPresets)+10, func(g ctx, i int) dim {
			if i < len(nativeEQPresets) {
				preset := nativeEQPresets[i]
				fill := line
				if slices.Equal(preset.bands, p.Equalizer) {
					fill = active
				}
				if u.buttonLeading(g, "float-preset-"+preset.id, 0, 2, w-14, 34, nil, preset.name, fill) {
					u.setNativePreset(preset.id)
				}
				return dim{Size: image.Pt(px(g, w-14), px(g, 40))}
			}
			band := i - len(nativeEQPresets)
			gain := 0.0
			if band < len(p.Equalizer) {
				gain = p.Equalizer[band]
			}
			frequency := [10]string{"31 Hz", "62 Hz", "125 Hz", "250 Hz", "500 Hz", "1 kHz", "2 kHz", "4 kHz", "8 kHz", "16 kHz"}[band]
			u.caption(g, 4, 0, 76, 38, frequency, fg)
			area(g, 83, 0, w-160, 38, func(g ctx) {
				v := &f.eq[band]
				if v.Update(g) {
					next := math.Round((float64(v.Value)*24-12)*2) / 2
					u.send(func(s *LibraryService) error {
						st := s.player.State()
						if len(st.Equalizer) != 10 {
							return fmt.Errorf("Ecualizador no disponible")
						}
						bands := slices.Clone(st.Equalizer)
						bands[band] = next
						s.SetEqualizer(st.EqualizerOn, bands)
						return nil
					})
				} else if !v.Dragging() {
					v.Value = float32((gain + 12) / 24)
				}
				slider := material.Slider(u.th, v)
				slider.Color = coral
				slider.Layout(g)
			})
			u.caption(g, w-71, 0, 63, 38, fmt.Sprintf("%+.1f dB", gain), muted)
			return dim{Size: image.Pt(px(g, w-14), px(g, 42))}
		})
	})
}
