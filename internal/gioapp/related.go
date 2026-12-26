//go:build !wails

package gioapp

import (
	"gioui.org/text"
	"image"
	"strings"
)

const nativeRelatedLimit = 6

// One bounded snapshot per selected track. It is reset when a new library
// state arrives; normal playback frames do not scan or allocate song lists.
type nativeRelatedSelection struct {
	tracks [nativeRelatedLimit]song
	count  int
	album  bool
}
type nativeRelatedCache struct {
	id        string
	selection nativeRelatedSelection
}

func (s *nativeRelatedSelection) add(t song) {
	if s.count >= len(s.tracks) {
		return
	}
	for _, existing := range s.tracks[:s.count] {
		if existing.ID == t.ID || (t.Path != "" && existing.Path == t.Path) {
			return
		}
	}
	s.tracks[s.count] = t
	s.count++
}

func nativeRelatedTracks(cur song, library []song) nativeRelatedSelection {
	if cur.ID == "" {
		return nativeRelatedSelection{}
	}
	var sameArtist nativeRelatedSelection
	sameAlbum := nativeRelatedSelection{album: true}
	artist := strings.TrimSpace(cur.Artist)
	album := strings.TrimSpace(cur.Album)
	albumArtist := groupText(cur.AlbumArtist, artist)
	for _, t := range library {
		if t.ID == "" || !t.Available || t.ID == cur.ID || (cur.Path != "" && t.Path == cur.Path) {
			continue
		}
		if artist != "" && strings.EqualFold(strings.TrimSpace(t.Artist), artist) {
			sameArtist.add(t)
			if sameArtist.count == nativeRelatedLimit {
				return sameArtist
			}
		}
		// Album names alone are ambiguous. Match the same identity used by the
		// album view, including an album artist when the metadata provides one.
		if album != "" && albumArtist != "" && strings.EqualFold(strings.TrimSpace(t.Album), album) && strings.EqualFold(groupText(t.AlbumArtist, strings.TrimSpace(t.Artist)), albumArtist) {
			sameAlbum.add(t)
		}
	}
	if sameArtist.count > 0 {
		return sameArtist
	}
	return sameAlbum
}

func (u *ui) nativeRelatedSnapshot(cur song) nativeRelatedSelection {
	if u.related.id != cur.ID {
		u.related = nativeRelatedCache{id: cur.ID, selection: nativeRelatedTracks(cur, u.library.Tracks)}
	}
	return u.related.selection
}

type nativeRelatedLayout struct {
	card, heading, link image.Rectangle
	rows                [nativeRelatedLimit]image.Rectangle
	count               int
}

func nativeRelatedGeometry(bounds, details image.Rectangle, count int) nativeRelatedLayout {
	const gap, head, rowMin, rowMax, bottom = 10, 38, 44, 60, 8
	var l nativeRelatedLayout
	y := details.Max.Y + gap
	available := max(0, bounds.Max.Y-y-head-bottom)
	l.count = max(0, min(nativeRelatedLimit, count, available/rowMin))
	if l.count == 0 || bounds.Dx() < 200 {
		return nativeRelatedLayout{}
	}
	// Add only as many complete rows as fit. Distribute leftover pixels
	// evenly, with a cap so a sparse collection never looks stretched.
	rowsHeight := min(available, l.count*rowMax)
	l.card = image.Rect(bounds.Min.X, y, bounds.Max.X, y+head+rowsHeight+bottom)
	x, end := l.card.Min.X+12, l.card.Max.X-12
	linkW := 64
	l.heading = image.Rect(x, y+5, end-linkW-6, y+head-3)
	l.link = image.Rect(end-linkW, y+4, end, y+head-3)
	for i := 0; i < l.count; i++ {
		top := y + head + i*rowsHeight/l.count
		next := y + head + (i+1)*rowsHeight/l.count
		l.rows[i] = image.Rect(x, top, end, next)
	}
	return l
}

func (u *ui) drawNativeRelated(g ctx, l nativeRelatedLayout, cur song, related nativeRelatedSelection) {
	if l.count == 0 {
		return
	}
	u.drawThemeChrome(g, l.card, panel, false)
	title := "Más de este artista"
	if related.album {
		title = "Más de este álbum"
	}
	if l.heading.Dx() < 165 {
		title = "Más del artista"
		if related.album {
			title = "Más del álbum"
		}
	}
	size := typeBody
	if l.heading.Dx() < 135 {
		size = typeCaption
	}
	u.text(g, l.heading.Min.X, l.heading.Min.Y, l.heading.Dx(), l.heading.Dy(), title, nativeTextStyle{Size: size, Bold: true})
	if u.button(g, "related:all", l.link.Min.X, l.link.Min.Y, l.link.Dx(), l.link.Dy(), nil, "", ink{}, "Ver todo") {
		groups := nativeGroups([]song{cur}, related.album)
		if len(groups) > 0 {
			u.search.SetText("")
			u.openNativeGroup(groups[0], related.album)
		}
	}
	tone := muted
	if b := u.buttons["related:all"]; b != nil && (b.Hovered() || g.Focused(b)) {
		tone = coral
	}
	u.playbackAlignedText(g, l.link.Min.X, l.link.Min.Y, l.link.Dx(), l.link.Dy(), "Ver todo", nativeTextStyle{Size: typeCaption, Color: tone, Align: text.End})
	for i, t := range related.tracks[:l.count] {
		r := l.rows[i]
		if u.button(g, "related:track:"+t.ID, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ink{}, "Reproducir "+t.Title) {
			id := t.ID
			u.send(func(s *LibraryService) error { return s.PlayTrack(id) })
			u.queueDirty = true
		}
		const art = 36
		ax, ay := r.Min.X+3, r.Min.Y+(r.Dy()-art)/2
		u.artRounded(g, ax, ay, art, t, 96, radiusMD)
		x := ax + art + 10
		durW := 46
		copyW := max(1, r.Max.X-durW-8-x)
		textY := r.Min.Y + (r.Dy()-44)/2
		u.text(g, x, textY+4, copyW, 22, t.Title, nativeTextStyle{Size: typeUI, Bold: true})
		u.caption(g, x, textY+25, copyW, 19, groupText(t.Artist, "Artista desconocido"), muted)
		u.playbackAlignedText(g, r.Max.X-durW, r.Min.Y, durW-3, r.Dy(), clock(t.DurationSeconds), nativeTextStyle{Size: typeMicro, Color: muted, Align: text.End})
		if i+1 < l.count {
			box(g, x, r.Max.Y-1, r.Max.X-x, 1, 0, withAlpha(line, 145))
		}
	}
}
