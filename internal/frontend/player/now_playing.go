package player

import (
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/scenes"
	brutalistagio "musica-nativa/internal/frontend/themes/brutalista"
	mixtapegio "musica-nativa/internal/frontend/themes/mixtape"
	"musica-nativa/internal/frontend/ui"
)

func DrawNowPlaying(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState, cur ui.Song) {
	n := geom.NowPlayingGeometry(r)
	if u.BrutalistaChrome {
		n = brutalistagio.DetailsGeometry(r)
	}
	if u.MixtapeChrome || u.VaporwaveChrome {
		n = mixtapegio.DetailsGeometry(r)
	}
	// A browsing selection is not the active track when the player has
	// loaded an unrecognized path.
	if p.Path != "" && cur.Path != p.Path {
		cur = ui.Song{}
	}
	if u.NowPlayingMenuTrack != cur.ID {
		u.NowPlayingMenuTrack = ""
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
	titleHeight := nowPlayingTitle(u, g, image.Rect(m.Min.X, m.Min.Y, m.Max.X, m.Min.Y+43), title)
	titleCall := titleOps.Stop()
	compact := max(0, 43-titleHeight)
	offset := image.Pt(0, -compact)
	n.FileInfo = n.FileInfo.Add(offset)
	info := ui.NowPlayingFileInfo(cur)
	end := n.FileInfo.Max.Y + 12
	if cur.ID == "" {
		end = m.Min.Y + titleHeight + 26 + 12
	} else if info == "" && !u.BrutalistaChrome {
		end = m.Max.Y - compact + 12
	}
	n.Card.Max.Y = min(n.Card.Max.Y, end)
	scenes.DrawThemeChrome(u, g, n.Card, ui.Panel, false)
	h := n.Heading
	label := "Detalles"
	if u.VaporwaveChrome {
		label = "En sintonía"
	}
	if u.MixtapeChrome {
		label = "Ficha"
	}
	if u.TerminalChrome {
		label = "TRACK INFO"
	}
	if u.BrutalistaChrome {
		label = "Ficha técnica"
	}
	if h.Dx() < 226 {
		label = "Pista"
	}
	badgeW := min(112, h.Dx()/2+10)
	badge := image.Rect(h.Max.X-badgeW, h.Min.Y+4, h.Max.X, h.Max.Y-4)
	u.Text(g, h.Min.X, h.Min.Y, h.Dx()-badgeW-8, h.Dy(), label, ui.TextStyle{Size: ui.TypeBody, Bold: true})
	tint := ui.Muted
	if p.IsPlaying {
		tint = ui.Coral
	}
	u.PlaybackAlignedText(g, badge.Min.X+4, badge.Min.Y, badge.Dx()-8, badge.Dy(), ui.NowPlayingStatus(p, cur), ui.TextStyle{Size: ui.TypeMicro, Color: tint, Bold: true, Align: text.End})

	a := n.Artwork
	if cur.ID != "" {
		bucket := ui.NowPlayingBucket(ui.Px(g, a.Dx()))
		if u.BrutalistaChrome {
			bucket = scenes.BrutalistaCoverBucket(u.Page, g.Metric)
		}
		if u.MixtapeChrome {
			scenes.DrawMixtapeSleeve(u, g, a, cur, 256)
		} else {
			u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, bucket, ui.RadiusXL)
		}
	} else {
		ui.Box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), ui.RadiusXL, ui.SurfaceRaised())
		size := min(40, a.Dx()/2)
		ui.Icon(g, a.Min.X+(a.Dx()-size)/2, a.Min.Y+(a.Dy()-size)/2, size, icons.Music2, ui.Muted)
	}
	titleCall.Add(g.Ops)
	if cur.ID != "" {
		nowPlayingGroupLink(u, g, image.Rect(m.Min.X, m.Min.Y+titleHeight+1, m.Max.X, m.Min.Y+titleHeight+22), cur, false)
		nowPlayingGroupLink(u, g, image.Rect(m.Min.X, m.Min.Y+titleHeight+23, m.Max.X, m.Max.Y-compact), cur, true)
		if u.BrutalistaChrome {
			scenes.BrutalistaTrackInfo(u, g, n.FileInfo, cur, p)
		} else if info != "" {
			q := n.FileInfo
			ui.Divider(g, q.Min.X, q.Min.Y-5, q.Dx())
			u.Caption(g, q.Min.X, q.Min.Y, q.Dx(), q.Dy(), info, ui.Muted)
		}
		// The cover opens an on-demand menu; keep the ordinary card informational.
		if u.Button(g, "now:cover-actions", a.Min.X, a.Min.Y, a.Dx(), a.Dy(), nil, "", ui.Ink{}, "Acciones de la canción") {
			if u.NowPlayingMenuTrack == cur.ID {
				u.NowPlayingMenuTrack = ""
			} else {
				u.NowPlayingMenuTrack = cur.ID
			}
		}
		if u.NowPlayingMenuTrack == cur.ID {
			nowPlayingContextActions(u, g, a, cur, p.Path == "")
		} else if b := u.Buttons["now:cover-actions"]; b != nil && (b.Hovered() || g.Focused(b)) {
			ui.Box(g, a.Max.X-86, a.Min.Y+8, 78, 28, ui.RadiusMD, ui.WithAlpha(ui.Panel, 230))
			u.PlaybackAlignedText(g, a.Max.X-86, a.Min.Y+8, 78, 28, "Acciones", ui.TextStyle{Size: ui.TypeMicro, Color: ui.Foreground, Align: text.Middle})
		}
	} else {
		u.Caption(g, m.Min.X, m.Min.Y+titleHeight+1, m.Dx(), 25, "Elige música de tu biblioteca", ui.Muted)
	}
	related := RelatedSnapshot(u, cur)
	bounds := r
	if u.BrutalistaChrome && u.Page != "Escena" && r.Max.Y-n.Card.Max.Y >= 150 {
		footer := image.Rect(r.Min.X, r.Max.Y-72, r.Max.X, r.Max.Y)
		bounds.Max.Y = footer.Min.Y - 4
		scenes.BrutalistaMotionFooter(u, g, footer, p)
	}
	DrawRelated(u, g, RelatedGeometry(bounds, n.Card, related.Count), cur, related)
}

// Draw once using Gio's actual shaped text height, not a character estimate.
func nowPlayingTitle(u *ui.State, g ui.Context, r image.Rectangle, title string) int {
	height := 43
	ui.Area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ui.Context) {
		g.Constraints.Min.Y = 0
		label := material.Label(u.Material, unit.Sp(ui.TypeSubheading), title)
		label.Color = ui.Foreground
		label.Font.Weight = font.Bold
		label.MaxLines = 2
		label.LineHeight = unit.Sp(21)
		label.Truncator = "…"
		d := label.Layout(g)
		height = max(20, min(43, int(g.Metric.PxToDp(d.Size.Y)+0.99)))
	})
	return height
}

func nowPlayingGroupLink(u *ui.State, g ui.Context, r image.Rectangle, cur ui.Song, album bool) {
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
		u.Caption(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), title, ui.Muted)
		return
	}
	if u.Button(g, id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ui.Ink{}, title) {
		groups := collection.Groups([]ui.Song{cur}, album)
		if len(groups) > 0 {
			u.Search.SetText("")
			commands.OpenGroup(u, groups[0], album)
		}
	}
	tone := ui.Muted
	if b := u.Buttons[id]; b != nil && (b.Hovered() || g.Focused(b)) {
		tone = ui.Coral
	}
	u.Text(g, r.Min.X, r.Min.Y, r.Dx()-20, r.Dy(), title, ui.TextStyle{Size: ui.TypeCaption, Color: tone})
	ui.Icon(g, r.Max.X-15, r.Min.Y+(r.Dy()-13)/2, 13, icons.ChevronRight, tone)
}

func nowPlayingContextActions(u *ui.State, g ui.Context, r image.Rectangle, t ui.Song, showFavorite bool) {
	favoriteIcon := icons.Heart
	if t.Favorite {
		favoriteIcon = icons.HeartFilled
	}
	actions := []struct {
		id, label string
		glyph     []byte
		run       func()
	}{
		{"heart", "Favorito", favoriteIcon, func() { commands.ToggleFavorite(u, t.ID) }},
		{"addqueue", "Añadir a cola", icons.ListMusic, func() {
			id := t.ID
			u.Send(func(s ui.Service) error { return s.AddToQueue(id) })
			u.QueueDirty = true
		}},
		{"addtoplaylist", "Añadir a playlist", icons.ListPlus, func() { u.Playlists.PendingTrack = t.ID; u.Navigate("Playlists") }},
	}
	if !showFavorite {
		actions = actions[1:]
	}
	cells := geom.NowPlayingActionCells(r, len(actions))
	if len(actions) > 0 {
		first := cells[0]
		ui.Box(g, r.Min.X+2, first.Min.Y-4, r.Dx()-4, r.Max.Y-first.Min.Y+2, ui.RadiusLG, ui.Panel)
	}
	for i, action := range actions {
		c := cells[i]
		if u.ButtonLeading(g, action.id, c.Min.X, c.Min.Y, c.Dx(), c.Dy(), action.glyph, action.label, ui.SurfaceRaised()) {
			u.NowPlayingMenuTrack = ""
			action.run()
		}
	}
}
