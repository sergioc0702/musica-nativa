//go:build gio

package main

import (
	"fmt"
	"gioui.org/font"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	icons "musica-nativa/internal/lucideicons"
	"strings"
)

func nativeNowPlayingStatus(p PlaybackState, cur song) string {
	if p.Path != "" {
		if p.IsPlaying {
			return "Sonando"
		}
		return "En pausa"
	}
	if cur.ID != "" {
		return "Seleccionada"
	}
	return "En espera"
}

func nativeNowPlayingQueueStart(at, total int, hasCurrent bool) (int, string) {
	if hasCurrent && at >= 0 && at < total {
		return at + 1, "A continuación"
	}
	return 0, "En cola"
}

func (u *ui) drawNativeNowPlaying(g ctx, r image.Rectangle, p PlaybackState, cur song, at int) {
	u.drawThemeChrome(g, r, panel, false)
	n := nativeNowPlayingGeometry(r)
	// A browsing selection is not the active track when the player has
	// loaded an unrecognized path.
	if p.Path != "" && cur.Path != p.Path {
		cur = song{}
	}
	h := n.Heading
	label := "Detalles"
	if h.Dx() < 226 {
		label = "Pista"
	}
	badgeW := min(112, h.Dx()/2+10)
	badge := image.Rect(h.Max.X-badgeW, h.Min.Y+4, h.Max.X, h.Max.Y-4)
	u.text(g, h.Min.X, h.Min.Y, h.Dx()-badgeW-8, h.Dy(), label, nativeTextStyle{Size: typeBody, Bold: true})
	tint := muted
	badgeFill := surfaceRaised()
	if p.IsPlaying {
		tint = coral
		badgeFill = blendTheme(panel, coral, 12)
	}
	box(g, badge.Min.X, badge.Min.Y, badge.Dx(), badge.Dy(), radiusPill, badgeFill)
	u.playbackAlignedText(g, badge.Min.X+4, badge.Min.Y, badge.Dx()-8, badge.Dy(), nativeNowPlayingStatus(p, cur), nativeTextStyle{Size: typeMicro, Color: tint, Bold: true, Align: text.Middle})

	a := n.Artwork
	if cur.ID != "" {
		u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, nativeNowPlayingBucket(px(g, a.Dx())), radiusXL)
	} else {
		box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), radiusXL, surfaceRaised())
		size := min(40, a.Dx()/2)
		icon(g, a.Min.X+(a.Dx()-size)/2, a.Min.Y+(a.Dy()-size)/2, size, icons.Music2, muted)
	}
	m := n.Metadata
	title := cur.Title
	if cur.ID == "" {
		title = "Nada en reproducción"
		if p.Path != "" {
			title = "Pista actual"
		}
	}
	titleHeight := u.nowPlayingTitle(g, image.Rect(m.Min.X, m.Min.Y, m.Max.X, m.Min.Y+43), title)
	// A single-line title must not leave a full empty line. Give that space
	// back to the contextual queue; reserve two complete lines for long titles.
	compact := max(0, 43-titleHeight)
	offset := image.Pt(0, -compact)
	n.Actions = n.Actions.Add(offset)
	n.Footer = n.Footer.Add(offset)
	n.Upcoming.Min.Y -= compact
	if cur.ID != "" {
		u.nowPlayingGroupLink(g, image.Rect(m.Min.X, m.Min.Y+titleHeight+1, m.Max.X, m.Min.Y+titleHeight+22), cur, false)
		u.nowPlayingGroupLink(g, image.Rect(m.Min.X, m.Min.Y+titleHeight+23, m.Max.X, m.Max.Y-compact), cur, true)
		u.nowPlayingContextActions(g, n.Actions, cur)
	} else {
		u.caption(g, m.Min.X, m.Min.Y+titleHeight+1, m.Dx(), 25, "Elige música de tu biblioteca", muted)
	}

	f := n.Footer
	half := (f.Dx() - 8) / 2
	if cur.ID != "" {
		if u.button(g, "lyrics", f.Min.X, f.Min.Y, half, f.Dy(), icons.Captions, "Letras", surfaceRaised(), "Letras de "+cur.Title) {
			u.openLyrics(cur.ID)
		}
	} else {
		box(g, f.Min.X, f.Min.Y, half, f.Dy(), radiusMD, surfaceRaised())
		u.playbackAlignedText(g, f.Min.X, f.Min.Y, half, f.Dy(), "Letras", nativeTextStyle{Size: typeCaption, Color: muted, Align: text.Middle})
	}
	if u.button(g, "queue", f.Min.X+half+8, f.Min.Y, f.Dx()-half-8, f.Dy(), icons.ListMusic, "Cola", surfaceRaised(), "Ver cola") {
		u.navigate("Cola")
	}
	u.nowPlayingUpcoming(g, n.Upcoming, p, at)
}

// Draw once using Gio's actual shaped text height, not a character estimate.
func (u *ui) nowPlayingTitle(g ctx, r image.Rectangle, title string) int {
	height := 43
	area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ctx) {
		g.Constraints.Min.Y = 0
		label := material.Label(u.th, unit.Sp(typeSubheading), title)
		label.Color = fg
		label.Font.Weight = font.Bold
		label.MaxLines = 2
		label.LineHeight = unit.Sp(21)
		label.Truncator = "…"
		d := label.Layout(g)
		height = max(20, min(43, int(g.Metric.PxToDp(d.Size.Y)+0.99)))
	})
	return height
}

func (u *ui) nowPlayingGroupLink(g ctx, r image.Rectangle, cur song, album bool) {
	title := strings.TrimSpace(cur.Artist)
	id := "now:artist"
	if album {
		title = strings.TrimSpace(cur.Album)
		id = "now:album"
	}
	if title == "" {
		title = "Artista desconocido"
		if album {
			title = "Sin álbum"
		}
		u.caption(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), title, muted)
		return
	}
	if u.button(g, id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ink{}, title) {
		groups := nativeGroups([]song{cur}, album)
		if len(groups) > 0 {
			u.search.SetText("")
			u.openNativeGroup(groups[0], album)
		}
	}
	tone := muted
	if b := u.buttons[id]; b != nil && (b.Hovered() || g.Focused(b)) {
		tone = coral
	}
	u.text(g, r.Min.X, r.Min.Y, r.Dx()-20, r.Dy(), title, nativeTextStyle{Size: typeCaption, Color: tone})
	icon(g, r.Max.X-15, r.Min.Y+(r.Dy()-13)/2, 13, icons.ChevronRight, tone)
}

func (u *ui) nowPlayingContextActions(g ctx, r image.Rectangle, t song) {
	cells := nativeNowPlayingActionCells(r)
	favoriteIcon := icons.Heart
	favoriteFill := surfaceRaised()
	if t.Favorite {
		favoriteIcon = icons.HeartFilled
		favoriteFill = active
	}
	actions := []struct {
		id, label, semantic string
		glyph               []byte
		fill                ink
		run                 func()
	}{
		{"heart", "Favorito", "Marcar o quitar favorito", favoriteIcon, favoriteFill, func() { u.toggleNativeFavorite(t.ID) }},
		{"addqueue", "Encolar", "Añadir a la cola", icons.ListMusic, surfaceRaised(), func() {
			id := t.ID
			u.send(func(s *LibraryService) error { return s.AddToQueue(id) })
			u.queueDirty = true
		}},
		{"addtoplaylist", "Playlist", "Añadir a una playlist", icons.ListPlus, surfaceRaised(), func() { u.playlistPendingTrack = t.ID; u.navigate("Playlists") }},
	}
	for i, action := range actions {
		c := cells[i]
		hit := u.button(g, action.id, c.Min.X, c.Min.Y, c.Dx(), c.Dy(), nil, "", action.fill, action.semantic)
		color := fg
		if i == 0 && t.Favorite {
			color = coral
		}
		icon(g, c.Min.X+(c.Dx()-18)/2, c.Min.Y+5, 18, action.glyph, color)
		u.playbackAlignedText(g, c.Min.X, c.Min.Y+25, c.Dx(), 18, action.label, nativeTextStyle{Size: typeMicro, Color: color, Align: text.Middle})
		if hit {
			action.run()
		}
	}
}

func (u *ui) nowPlayingUpcoming(g ctx, r image.Rectangle, p PlaybackState, at int) {
	if r.Dy() < 32 {
		return
	}
	start, title := nativeNowPlayingQueueStart(at, len(u.queue), p.Path != "")
	count := len(u.queue) - start
	u.cardTitle(g, r.Min.X, r.Min.Y, r.Dx()-38, 30, title)
	if count > 0 {
		u.playbackAlignedText(g, r.Max.X-36, r.Min.Y, 36, 30, fmt.Sprint(count), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
	}
	if r.Dy() < 76 {
		return
	}
	top := r.Min.Y + 34
	if count == 0 {
		height := min(92, r.Max.Y-top)
		card(g, r.Min.X, top, r.Dx(), height, radiusLG, surfaceSunken())
		message := "No hay canciones siguientes"
		if len(u.queue) == 0 {
			message = "Tu cola está vacía"
		}
		u.text(g, r.Min.X+10, top+6, r.Dx()-20, 25, message, nativeTextStyle{Size: typeCaption, Bold: true})
		if height >= 59 {
			u.text(g, r.Min.X+10, top+31, r.Dx()-20, 26, "Añade música desde tu biblioteca.", nativeTextStyle{Size: typeMicro, Color: muted, Lines: 2})
		}
		return
	}
	n := min(count, 6, max(0, (r.Max.Y-top-8)/44))
	if n == 0 {
		return
	}
	card(g, r.Min.X, top, r.Dx(), n*44+8, radiusLG, surfaceSunken())
	for i := 0; i < n; i++ {
		index := start + i
		t := u.queue[index]
		y := top + 4 + i*44
		id := fmt.Sprintf("now:queue:%d:%s", index, t.ID)
		hit := u.button(g, id, r.Min.X+4, y, r.Dx()-8, 44, nil, "", ink{}, "Reproducir "+t.Title+" de la cola")
		u.art(g, r.Min.X+9, y+5, 34, t)
		u.text(g, r.Min.X+51, y+2, r.Dx()-75, 22, t.Title, nativeTextStyle{Size: typeUI, Bold: true})
		u.caption(g, r.Min.X+51, y+24, r.Dx()-75, 18, t.Artist, muted)
		icon(g, r.Max.X-20, y+15, 14, icons.ChevronRight, muted)
		if i+1 < n {
			divider(g, r.Min.X+51, y+43, r.Dx()-62)
		}
		if hit {
			u.playNativeQueueSnapshot(u.queue, index)
		}
	}
}
