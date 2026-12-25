//go:build gio

package main

import (
	"fmt"
	"gioui.org/text"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
)

func (u *ui) table(g ctx, x, y, w, h int, p PlaybackState) {
	rowW := max(1, w-14)
	c := nativeLibraryTrackColumns(rowW, u.page != "Cola")
	box(g, x, y, rowW, 36, radiusMD, surfaceRaised())
	u.caption(g, x+c.Number.Min.X+4, y, c.Number.Dx(), 36, "#", muted)
	for i, col := range []struct {
		Name string
		R    image.Rectangle
	}{
		{"Título", c.Title}, {"Artista", c.Artist}, {"Álbum", c.Album}, {"Tiempo", c.Duration},
	} {
		if col.R.Empty() {
			continue
		}
		label := col.Name
		if i == 3 && col.R.Dx() < 64 {
			label = "Dur."
		}
		if !u.usesOriginalOrder() && u.col == i {
			if u.desc {
				label += " ↓"
			} else {
				label += " ↑"
			}
		}
		if u.page == "Cola" {
			u.caption(g, x+col.R.Min.X, y, col.R.Dx(), 36, label, muted)
			continue
		}
		clicked := false
		if i == 3 {
			tone := ink{}
			if !u.usesOriginalOrder() && u.col == 3 {
				tone = active
			}
			clicked = u.button(g, "track-sort-3", x+col.R.Min.X, y, col.R.Dx(), 36, icons.ActionSchedule, "", tone, "Ordenar por duración")
		} else {
			clicked = u.buttonLeading(g, fmt.Sprintf("track-sort-%d", i), x+col.R.Min.X, y, col.R.Dx(), 36, nil, label, ink{})
		}
		if clicked {
			u.chooseNativeTrackSort(i)
		}
	}
	if !c.Favorite.Empty() {
		icon(g, x+c.Favorite.Min.X+7, y+8, 19, icons.ActionFavoriteBorder, muted)
	}
	area(g, x, y+40, w, h-40, func(g ctx) {
		material.List(u.th, &u.list).Layout(g, len(u.rows), func(g ctx, i int) dim {
			u.drawNativeTrackRow(g, c, rowW, i, p)
			return dim{Size: image.Pt(px(g, rowW), px(g, nativeLibraryRowHeight))}
		})
	})
}

func (u *ui) drawNativeTrackRow(g ctx, c nativeTrackColumns, rowW, i int, p PlaybackState) {
	t := u.rows[i]
	now := p.Path != "" && t.Path == p.Path
	fill := ink{}
	if now {
		fill = active
	} else if i == u.selected {
		fill = line
	}
	hitW := rowW
	if !c.Favorite.Empty() {
		hitW = c.Favorite.Min.X - 4
	}
	rowID := fmt.Sprintf("row:%d:%s", i, t.ID)
	if u.button(g, rowID, 0, 2, hitW, nativeLibraryRowHeight-4, nil, "", fill, t.Title+" - "+t.Artist) {
		if u.page == "Cola" {
			u.selectRow(i)
		} else {
			u.play(i)
		}
	}
	if now {
		box(g, 1, 10, 3, nativeLibraryRowHeight-20, radiusPill, coral)
		icon(g, c.Number.Min.X+3, 17, 18, icons.AVEqualizer, coral)
	} else {
		u.text(g, c.Number.Min.X, 0, c.Number.Dx(), nativeLibraryRowHeight, fmt.Sprint(i+1), nativeTextStyle{Size: typeMicro, Color: muted, Align: text.Middle})
	}
	a := c.Cover
	u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), t, 96, radiusMD)
	col := fg
	if !t.Available {
		col = muted
	}
	ti := c.Title
	if c.Artist.Empty() {
		u.text(g, ti.Min.X, 5, ti.Dx(), 25, t.Title, nativeTextStyle{Size: typeUI, Color: col, Bold: true})
		u.caption(g, ti.Min.X, 30, ti.Dx(), 18, t.Artist, muted)
	} else {
		u.text(g, ti.Min.X, 0, ti.Dx(), nativeLibraryRowHeight, t.Title, nativeTextStyle{Size: typeUI, Color: col, Bold: true})
		u.text(g, c.Artist.Min.X, 0, c.Artist.Dx(), nativeLibraryRowHeight, t.Artist, nativeTextStyle{Size: typeUI, Color: muted})
		u.text(g, c.Album.Min.X, 0, c.Album.Dx(), nativeLibraryRowHeight, t.Album, nativeTextStyle{Size: typeUI, Color: muted})
	}
	duration := clock(t.DurationSeconds)
	if !t.Available {
		duration = "—"
	}
	u.text(g, c.Duration.Min.X, 0, c.Duration.Dx(), nativeLibraryRowHeight, duration, nativeTextStyle{Size: typeCaption, Color: muted})
	if !c.Favorite.Empty() {
		u.drawNativeTrackFavorite(g, c.Favorite, rowID, t, i == u.selected, now)
	}
}

func nativeFavoriteIndicatorVisible(favorite, selected, playing, rowHover, actionHover, focused bool) bool {
	return favorite || selected || playing || rowHover || actionHover || focused
}
func (u *ui) drawNativeTrackFavorite(g ctx, r image.Rectangle, rowID string, t song, selected, playing bool) {
	id := rowID + ":favorite"
	if u.button(g, id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ink{}, "Favorito: "+t.Title) {
		u.toggleNativeFavorite(t.ID)
	}
	row, action := u.buttons[rowID], u.buttons[id]
	if !nativeFavoriteIndicatorVisible(t.Favorite, selected, playing, row != nil && row.Hovered(), action != nil && action.Hovered(), action != nil && g.Focused(action)) {
		return
	}
	ic, c := icons.ActionFavoriteBorder, fg
	if t.Favorite {
		ic, c = icons.ActionFavorite, coral
	}
	icon(g, r.Min.X+(r.Dx()-iconMD)/2, r.Min.Y+(r.Dy()-iconMD)/2, iconMD, ic, c)
}
