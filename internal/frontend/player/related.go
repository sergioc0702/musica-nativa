package player

import (
	"image"

	"gioui.org/text"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/commands"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/ui"
)

func RelatedSnapshot(u *ui.State, cur ui.Song) collection.Selection {
	if u.Related.ID != cur.ID {
		u.Related = ui.RelatedCache{ID: cur.ID, Selection: collection.Related(cur, u.Library.Tracks)}
	}
	return u.Related.Selection
}

type nativeRelatedLayout struct {
	Card, Heading, Link image.Rectangle
	Rows                [collection.RelatedLimit]image.Rectangle
	Count               int
}

func RelatedGeometry(bounds, details image.Rectangle, count int) nativeRelatedLayout {
	const gap, head, rowMin, rowMax, bottom = 10, 38, 44, 60, 8
	var l nativeRelatedLayout
	y := details.Max.Y + gap
	available := max(0, bounds.Max.Y-y-head-bottom)
	l.Count = max(0, min(collection.RelatedLimit, count, available/rowMin))
	if l.Count == 0 || bounds.Dx() < 200 {
		return nativeRelatedLayout{}
	}
	// Add only as many complete rows as fit. Distribute leftover pixels
	// evenly, with a cap so a sparse collection never looks stretched.
	rowsHeight := min(available, l.Count*rowMax)
	l.Card = image.Rect(bounds.Min.X, y, bounds.Max.X, y+head+rowsHeight+bottom)
	x, end := l.Card.Min.X+12, l.Card.Max.X-12
	linkW := 64
	l.Heading = image.Rect(x, y+5, end-linkW-6, y+head-3)
	l.Link = image.Rect(end-linkW, y+4, end, y+head-3)
	for i := 0; i < l.Count; i++ {
		top := y + head + i*rowsHeight/l.Count
		next := y + head + (i+1)*rowsHeight/l.Count
		l.Rows[i] = image.Rect(x, top, end, next)
	}
	return l
}

func DrawRelated(u *ui.State, g ui.Context, l nativeRelatedLayout, cur ui.Song, related collection.Selection) {
	if l.Count == 0 {
		return
	}
	scenes.DrawThemeChrome(u, g, l.Card, ui.Panel, false)
	title := "Más de este artista"
	if related.Album {
		title = "Más de este álbum"
	}
	if l.Heading.Dx() < 165 {
		title = "Más del artista"
		if related.Album {
			title = "Más del álbum"
		}
	}
	size := ui.TypeBody
	if l.Heading.Dx() < 135 {
		size = ui.TypeCaption
	}
	u.Text(g, l.Heading.Min.X, l.Heading.Min.Y, l.Heading.Dx(), l.Heading.Dy(), title, ui.TextStyle{Size: size, Bold: true})
	if u.Button(g, "related:all", l.Link.Min.X, l.Link.Min.Y, l.Link.Dx(), l.Link.Dy(), nil, "", ui.Ink{}, "Ver todo") {
		groups := collection.Groups([]ui.Song{cur}, related.Album)
		if len(groups) > 0 {
			u.Search.SetText("")
			commands.OpenGroup(u, groups[0], related.Album)
		}
	}
	tone := ui.Muted
	if b := u.Buttons["related:all"]; b != nil && (b.Hovered() || g.Focused(b)) {
		tone = ui.Coral
	}
	u.PlaybackAlignedText(g, l.Link.Min.X, l.Link.Min.Y, l.Link.Dx(), l.Link.Dy(), "Ver todo", ui.TextStyle{Size: ui.TypeCaption, Color: tone, Align: text.End})
	for i, t := range related.Tracks[:l.Count] {
		r := l.Rows[i]
		if u.Button(g, "related:track:"+t.ID, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ui.Ink{}, "Reproducir "+t.Title) {
			id := t.ID
			u.Send(func(s ui.Service) error { return s.PlayTrack(id) })
			u.QueueDirty = true
		}
		const art = 36
		ax, ay := r.Min.X+3, r.Min.Y+(r.Dy()-art)/2
		u.ArtRounded(g, ax, ay, art, t, 96, ui.RadiusMD)
		x := ax + art + 10
		durW := 46
		copyW := max(1, r.Max.X-durW-8-x)
		textY := r.Min.Y + (r.Dy()-44)/2
		u.Text(g, x, textY+4, copyW, 22, t.Title, ui.TextStyle{Size: ui.TypeUI, Bold: true})
		u.Caption(g, x, textY+25, copyW, 19, collection.TextOr(t.Artist, "Artista desconocido"), ui.Muted)
		u.PlaybackAlignedText(g, r.Max.X-durW, r.Min.Y, durW-3, r.Dy(), ui.Clock(t.DurationSeconds), ui.TextStyle{Size: ui.TypeMicro, Color: ui.Muted, Align: text.End})
		if i+1 < l.Count {
			ui.Box(g, x, r.Max.Y-1, r.Max.X-x, 1, 0, ui.WithAlpha(ui.Line, 145))
		}
	}
}
