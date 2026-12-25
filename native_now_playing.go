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

func nativeNowPlayingFileInfo(t song) string {
	var parts []string
	if format := strings.TrimSpace(t.Format); format != "" {
		parts = append(parts, strings.ToUpper(strings.TrimPrefix(format, ".")))
	}
	if t.Year > 0 {
		parts = append(parts, fmt.Sprint(t.Year))
	}
	if t.SizeBytes > 0 {
		parts = append(parts, fmt.Sprintf("%.1f MiB", float64(t.SizeBytes)/(1<<20)))
	}
	return strings.Join(parts, " · ")
}

func (u *ui) drawNativeNowPlaying(g ctx, r image.Rectangle, p PlaybackState, cur song) {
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
	compact := max(0, 43-titleHeight)
	offset := image.Pt(0, -compact)
	n.FileInfo = n.FileInfo.Add(offset)
	n.Actions = n.Actions.Add(offset)
	n.Hint = n.Hint.Add(offset)
	if cur.ID != "" {
		u.nowPlayingGroupLink(g, image.Rect(m.Min.X, m.Min.Y+titleHeight+1, m.Max.X, m.Min.Y+titleHeight+22), cur, false)
		u.nowPlayingGroupLink(g, image.Rect(m.Min.X, m.Min.Y+titleHeight+23, m.Max.X, m.Max.Y-compact), cur, true)
		info := nativeNowPlayingFileInfo(cur)
		if info != "" {
			q := n.FileInfo
			u.caption(g, q.Min.X, q.Min.Y, q.Dx(), q.Dy(), info, muted)
		} else {
			offset := image.Pt(0, -n.FileInfo.Dy()-4)
			n.Actions = n.Actions.Add(offset)
			n.Hint = n.Hint.Add(offset)
		}
		// The bottom player owns favorites of the loaded track. A browsing
		// selection can still be favorited without starting playback.
		hint := u.nowPlayingContextActions(g, n.Actions, cur, p.Path == "")
		if hint != "" {
			u.playbackAlignedText(g, n.Hint.Min.X, n.Hint.Min.Y, n.Hint.Dx(), n.Hint.Dy(), hint, nativeTextStyle{Size: typeMicro, Color: muted, Align: text.Middle})
		}
	} else {
		u.caption(g, m.Min.X, m.Min.Y+titleHeight+1, m.Dx(), 25, "Elige música de tu biblioteca", muted)
	}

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

func (u *ui) nowPlayingContextActions(g ctx, r image.Rectangle, t song, showFavorite bool) string {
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
	}
	if !showFavorite {
		actions = actions[1:]
	}
	cells := nativeNowPlayingActionCells(r, len(actions))
	hint := ""
	for i, action := range actions {
		c := cells[i]
		hit := u.button(g, action.id, c.Min.X, c.Min.Y, c.Dx(), c.Dy(), nil, "", ink{}, action.label)
		color := muted
		if action.id == "heart" && t.Favorite {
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
