// Package collection builds lists, groups and recommendations from catalog data.
// It owns no widgets, database connections or playback state.
package collection

import (
	"sort"
	"strings"

	"musica-nativa/internal/domain/library"
)

type Group struct {
	Key, Name, Artist string
	Tracks            []library.Track
}

func TextOr(s, fallback string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	return s
}

func Groups(rows []library.Track, albums bool) []Group {
	groups := map[string]*Group{}
	for _, t := range rows {
		artist := TextOr(t.Artist, "Artista desconocido")
		title := artist
		if albums {
			artist = TextOr(t.AlbumArtist, artist)
			title = TextOr(t.Album, "Sin álbum")
		}
		k := strings.ToLower(title)
		if albums {
			k += "\x00" + strings.ToLower(artist)
		}
		g := groups[k]
		if g == nil {
			g = &Group{Key: k, Name: title, Artist: artist}
			groups[k] = g
		}
		g.Tracks = append(g.Tracks, t)
	}
	ordered := make([]Group, 0, len(groups))
	for _, g := range groups {
		sort.SliceStable(g.Tracks, func(i, j int) bool {
			a, b := g.Tracks[i], g.Tracks[j]
			if !albums && !strings.EqualFold(a.Album, b.Album) {
				return strings.ToLower(a.Album) < strings.ToLower(b.Album)
			}
			da, db := max(a.DiscNumber, 1), max(b.DiscNumber, 1)
			if da != db {
				return da < db
			}
			if a.TrackNumber != b.TrackNumber {
				if a.TrackNumber <= 0 {
					return false
				}
				if b.TrackNumber <= 0 {
					return true
				}
				return a.TrackNumber < b.TrackNumber
			}
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		})
		ordered = append(ordered, *g)
	}
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Key < ordered[j].Key })
	return ordered
}
