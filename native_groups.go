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
func nativeCardGrid(w, n, minWidth int) (cols, tile, rows int) {
	w = max(1, w)
	cols = max(1, min(7, max(1, n), (w+spaceMD)/(max(1, minWidth)+spaceMD)))
	tile = min(240, max(1, (w-(cols-1)*spaceMD)/cols))
	rows = (n + cols - 1) / cols
	return
}
func (u *ui) groupPanel(g ctx, x, y, w, h int) {
	if len(u.groups) == 0 {
		u.emptyState(g, x, y, w, "Sin resultados", "Prueba con otra búsqueda.")
		return
	}
	cols, tw, rows := nativeCardGrid(max(1, w-16), len(u.groups), 160)
	album := u.page == "Álbumes"
	items := u.groups
	area(g, x, y, w, h, func(g ctx) {
		material.List(u.th, &u.groupList).Layout(g, rows, func(g ctx, row int) dim {
			for i := row * cols; i < min(len(items), (row+1)*cols); i++ {
				a := items[i]
				xx := (i % cols) * (tw + spaceMD)
				card(g, xx, 2, tw, tw+62, radiusLG, surfaceRaised())
				r := radiusMD
				if !album {
					r = radiusPill
				}
				u.artRounded(g, xx+10, 12, tw-20, nativeHomeCover(a), 96, r)
				u.cardTitle(g, xx+10, tw-1, tw-20, 30, a.name)
				detail := fmt.Sprintf("%d canciones", len(a.tracks))
				if album {
					detail = a.artist + " · " + detail
				}
				u.caption(g, xx+10, tw+32, tw-20, 21, detail, muted)
				if u.button(g, "group:"+a.key, xx, 2, tw, tw+62, nil, "", ink{}, a.name) {
					u.openNativeGroup(a, album)
				}
			}
			return dim{Size: image.Pt(px(g, w-14), px(g, tw+74))}
		})
	})
}
