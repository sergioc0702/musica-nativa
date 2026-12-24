//go:build gio

package main

import (
	"fmt"
	"gioui.org/widget/material"
	"image"
	"sort"
	"strings"
)

type nativeGroup struct {
	key, name, artist string
	tracks            []song
}

func groupText(s, fallback string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	return s
}
func nativeGroups(rows []song, albums bool) []nativeGroup {
	groups := map[string]*nativeGroup{}
	for _, t := range rows {
		artist := groupText(t.Artist, "Artista desconocido")
		title := artist
		if albums {
			artist = groupText(t.AlbumArtist, artist)
			title = groupText(t.Album, "Sin álbum")
		}
		k := strings.ToLower(title)
		if albums {
			k += "\x00" + strings.ToLower(artist)
		}
		g := groups[k]
		if g == nil {
			g = &nativeGroup{key: k, name: title, artist: artist}
			groups[k] = g
		}
		g.tracks = append(g.tracks, t)
	}
	ordered := make([]nativeGroup, 0, len(groups))
	for _, g := range groups {
		sort.SliceStable(g.tracks, func(i, j int) bool {
			a, b := g.tracks[i], g.tracks[j]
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
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].key < ordered[j].key })
	return ordered
}
func (u *ui) openNativeGroup(g nativeGroup, album bool) {
	u.groupKey = g.key
	u.groupName = g.name
	u.groupAlbum = album
	u.navigate("Grupo")
}
func (u *ui) groupPanel(g ctx, x, y, w, h int) {
	area(g, x, y, w, h, func(g ctx) {
		material.List(u.th, &u.groupList).Layout(g, len(u.groups), func(g ctx, i int) dim {
			item := u.groups[i]
			display := item.name
			if u.page == "Álbumes" {
				display += " · " + item.artist
			}
			display += fmt.Sprintf(" · %d canciones", len(item.tracks))
			if u.button(g, fmt.Sprint("group:", item.key), 0, 2, w-15, 66, nil, "", line, display) {
				u.openNativeGroup(item, u.page == "Álbumes")
			}
			if len(item.tracks) > 0 {
				u.art(g, 8, 8, 54, item.tracks[0])
			}
			u.label(g, 74, 5, w-100, 34, 17, item.name, fg, true)
			detail := fmt.Sprintf("%d canciones", len(item.tracks))
			if u.page == "Álbumes" {
				detail = item.artist + " · " + detail
			}
			u.label(g, 74, 36, w-100, 25, 13, detail, muted, false)
			return dim{Size: image.Pt(px(g, w-14), px(g, 72))}
		})
	})
}
