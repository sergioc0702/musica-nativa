//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/font"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	brutalistagio "musica-nativa/internal/themes/brutalista/gio"
	mixtapegio "musica-nativa/internal/themes/mixtape/gio"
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
	n := geom.NowPlayingGeometry(r)
	if u.brutalistaChrome {
		n = brutalistagio.DetailsGeometry(r)
	}
	if u.mixtapeChrome || u.vaporwaveChrome {
		n = mixtapegio.DetailsGeometry(r)
	}
	// A browsing selection is not the active track when the player has
	// loaded an unrecognized path.
	if p.Path != "" && cur.Path != p.Path {
		cur = song{}
	}
	if u.nowPlayingMenuTrack != cur.ID {
		u.nowPlayingMenuTrack = ""
	}
	m := n.Metadata
	title := cur.Title
	if cur.ID == "" {
		title = "Nada en reproducción"
		if p.Path != "" {
			title = "Pista actual"
		}
	}
	titleOps := op.Record(g.Ops)
	titleHeight := u.nowPlayingTitle(g, image.Rect(m.Min.X, m.Min.Y, m.Max.X, m.Min.Y+43), title)
	titleCall := titleOps.Stop()
	compact := max(0, 43-titleHeight)
	offset := image.Pt(0, -compact)
	n.FileInfo = n.FileInfo.Add(offset)
	info := nativeNowPlayingFileInfo(cur)
	end := n.FileInfo.Max.Y + 12
	if cur.ID == "" {
		end = m.Min.Y + titleHeight + 26 + 12
	} else if info == "" && !u.brutalistaChrome {
		end = m.Max.Y - compact + 12
	}
	n.Card.Max.Y = min(n.Card.Max.Y, end)
	u.drawThemeChrome(g, n.Card, panel, false)
	h := n.Heading
	label := "Detalles"
	if u.vaporwaveChrome {
		label = "En sintonía"
	}
	if u.mixtapeChrome {
		label = "Ficha"
	}
	if u.terminalChrome {
		label = "TRACK INFO"
	}
	if u.brutalistaChrome {
		label = "Ficha técnica"
	}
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
		bucket := nativeNowPlayingBucket(px(g, a.Dx()))
		if u.brutalistaChrome {
			bucket = nativeBrutalistaCoverBucket(u.page, g.Metric)
		}
		if u.mixtapeChrome {
			u.drawMixtapeSleeve(g, a, cur, 256)
		} else {
			u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, bucket, radiusXL)
		}
	} else {
		box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), radiusXL, surfaceRaised())
		size := min(40, a.Dx()/2)
		icon(g, a.Min.X+(a.Dx()-size)/2, a.Min.Y+(a.Dy()-size)/2, size, icons.Music2, muted)
	}
	titleCall.Add(g.Ops)
	if cur.ID != "" {
		u.nowPlayingGroupLink(g, image.Rect(m.Min.X, m.Min.Y+titleHeight+1, m.Max.X, m.Min.Y+titleHeight+22), cur, false)
		u.nowPlayingGroupLink(g, image.Rect(m.Min.X, m.Min.Y+titleHeight+23, m.Max.X, m.Max.Y-compact), cur, true)
		if u.brutalistaChrome {
			u.brutalistaTrackInfo(g, n.FileInfo, cur, p)
		} else if info != "" {
			q := n.FileInfo
			divider(g, q.Min.X, q.Min.Y-5, q.Dx())
			u.caption(g, q.Min.X, q.Min.Y, q.Dx(), q.Dy(), info, muted)
		}
		// The cover opens an on-demand menu; keep the ordinary card informational.
		if u.button(g, "now:cover-actions", a.Min.X, a.Min.Y, a.Dx(), a.Dy(), nil, "", ink{}, "Acciones de la canción") {
			if u.nowPlayingMenuTrack == cur.ID {
				u.nowPlayingMenuTrack = ""
			} else {
				u.nowPlayingMenuTrack = cur.ID
			}
		}
		if u.nowPlayingMenuTrack == cur.ID {
			u.nowPlayingContextActions(g, a, cur, p.Path == "")
		} else if b := u.buttons["now:cover-actions"]; b != nil && (b.Hovered() || g.Focused(b)) {
			box(g, a.Max.X-86, a.Min.Y+8, 78, 28, radiusMD, withAlpha(panel, 230))
			u.playbackAlignedText(g, a.Max.X-86, a.Min.Y+8, 78, 28, "Acciones", nativeTextStyle{Size: typeMicro, Color: fg, Align: text.Middle})
		}
	} else {
		u.caption(g, m.Min.X, m.Min.Y+titleHeight+1, m.Dx(), 25, "Elige música de tu biblioteca", muted)
	}
	related := u.nativeRelatedSnapshot(cur)
	bounds := r
	if u.brutalistaChrome && u.page != "Escena" && r.Max.Y-n.Card.Max.Y >= 150 {
		footer := image.Rect(r.Min.X, r.Max.Y-72, r.Max.X, r.Max.Y)
		bounds.Max.Y = footer.Min.Y - 4
		u.brutalistaMotionFooter(g, footer, p)
	}
	u.drawNativeRelated(g, nativeRelatedGeometry(bounds, n.Card, related.count), cur, related)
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

func (u *ui) nowPlayingContextActions(g ctx, r image.Rectangle, t song, showFavorite bool) {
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
	cells := geom.NowPlayingActionCells(r, len(actions))
	if len(actions) > 0 {
		first := cells[0]
		box(g, r.Min.X+2, first.Min.Y-4, r.Dx()-4, r.Max.Y-first.Min.Y+2, radiusLG, panel)
	}
	for i, action := range actions {
		c := cells[i]
		if u.buttonLeading(g, action.id, c.Min.X, c.Min.Y, c.Dx(), c.Dy(), action.glyph, action.label, surfaceRaised()) {
			u.nowPlayingMenuTrack = ""
			action.run()
		}
	}
}
