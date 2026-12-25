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
	if p.IsPlaying {
		tint = coral
	}
	u.playbackAlignedText(g, badge.Min.X+4, badge.Min.Y, badge.Dx()-8, badge.Dy(), nativeNowPlayingStatus(p, cur), nativeTextStyle{Size: typeMicro, Color: tint, Bold: true, Align: text.End})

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
		hint := u.nowPlayingContextActions(g, n.Actions, cur)
		if hint != "" {
			u.playbackAlignedText(g, n.Footer.Min.X, n.Footer.Min.Y, n.Footer.Dx(), n.Footer.Dy(), hint, nativeTextStyle{Size: typeMicro, Color: muted, Align: text.Middle})
		}
	} else {
		u.caption(g, m.Min.X, m.Min.Y+titleHeight+1, m.Dx(), 25, "Elige música de tu biblioteca", muted)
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

func (u *ui) nowPlayingContextActions(g ctx, r image.Rectangle, t song) string {
	cells := nativeNowPlayingActionCells(r)
	favoriteIcon := icons.Heart
	if t.Favorite {
		favoriteIcon = icons.HeartFilled
	}
	actions := []struct {
		id, label string
		glyph     []byte
		run       func()
	}{
		{"heart", "Favorito", favoriteIcon, func() { u.toggleNativeFavorite(t.ID) }},
		{"addqueue", "Añadir a cola", icons.ListMusic, func() {
			id := t.ID
			u.send(func(s *LibraryService) error { return s.AddToQueue(id) })
			u.queueDirty = true
		}},
		{"addtoplaylist", "Añadir a playlist", icons.ListPlus, func() { u.playlistPendingTrack = t.ID; u.navigate("Playlists") }},
		{"lyrics", "Ver letras", icons.Captions, func() { u.openLyrics(t.ID) }},
	}
	hint := ""
	for i, action := range actions {
		c := cells[i]
		hit := u.button(g, action.id, c.Min.X, c.Min.Y, c.Dx(), c.Dy(), nil, "", ink{}, action.label)
		color := muted
		if i == 0 && t.Favorite {
			color = coral
		}
		if b := u.buttons[action.id]; b != nil && (b.Hovered() || g.Focused(b)) {
			hint = action.label
			color = coral
		}
		icon(g, c.Min.X+(c.Dx()-20)/2, c.Min.Y+(c.Dy()-20)/2, 20, action.glyph, color)
		if hit {
			action.run()
		}
	}
	return hint
}

func nativeNowPlayingPreviewCount(count, height int) int {
	return min(3, max(0, count), max(0, (height-8)/44))
}

func (u *ui) nowPlayingUpcoming(g ctx, r image.Rectangle, p PlaybackState, at int) {
	if r.Dy() < 32 {
		return
	}
	start, title := nativeNowPlayingQueueStart(at, len(u.queue), p.Path != "")
	count := len(u.queue) - start
	header := title
	if count > 0 && r.Dx() >= 260 {
		header += fmt.Sprintf(" · %d", count)
	}
	const linkW = 64
	u.text(g, r.Min.X, r.Min.Y, r.Dx()-linkW-6, 30, header, nativeTextStyle{Size: typeBody, Bold: true})
	link := image.Rect(r.Max.X-linkW, r.Min.Y, r.Max.X, r.Min.Y+30)
	if u.button(g, "queue", link.Min.X, link.Min.Y, link.Dx(), link.Dy(), nil, "", ink{}, "Ver cola completa") {
		u.navigate("Cola")
	}
	u.playbackAlignedText(g, link.Min.X, link.Min.Y, link.Dx(), link.Dy(), "Ver cola", nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})

	if r.Dy() < 76 {
		return
	}
	top := r.Min.Y + 34
	if count == 0 {
		message := "No hay canciones siguientes"
		if len(u.queue) == 0 {
			message = "Tu cola está vacía"
		}
		u.caption(g, r.Min.X, top, r.Dx(), 22, message, muted)

		return
	}
	n := nativeNowPlayingPreviewCount(count, r.Max.Y-top)
	if n == 0 {
		return
	}
	for i := 0; i < n; i++ {
		index := start + i
		t := u.queue[index]
		y := top + 4 + i*44
		id := fmt.Sprintf("now:queue:%d:%s", index, t.ID)
		hit := u.button(g, id, r.Min.X+4, y, r.Dx()-8, 44, nil, "", ink{}, "Reproducir "+t.Title+" de la cola")
		u.art(g, r.Min.X+9, y+5, 34, t)
		u.text(g, r.Min.X+51, y+2, r.Dx()-75, 22, t.Title, nativeTextStyle{Size: typeUI, Bold: true})
		u.caption(g, r.Min.X+51, y+24, r.Dx()-75, 18, t.Artist, muted)
		if b := u.buttons[id]; b != nil && (b.Hovered() || g.Focused(b)) {
			icon(g, r.Max.X-20, y+15, 14, icons.PlayFilled, coral)
		}
		if i+1 < n {
			divider(g, r.Min.X+51, y+43, r.Dx()-62)
		}
		if hit {
			u.playNativeQueueSnapshot(u.queue, index)
		}
	}
}
