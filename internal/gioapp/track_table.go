//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/text"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
)

func (u *ui) table(g ctx, x, y, w, h int, p PlaybackState) {
	if w <= 0 || h <= 40 {
		return
	}
	rowW := max(1, w-14)
	c := geom.LibraryTrackColumns(rowW, u.page != "Cola")
	if u.terminalChrome {
		divider(g, x, y, rowW)
	} else {
		framedBox(g, x, y, rowW, geom.TrackTableHeight(h, len(u.rows)), radiusXL, 1, panel, line)
		box(g, x+1, y+1, rowW-2, 35, radiusMD, surfaceRaised())
	}
	divider(g, x+8, y+36, rowW-16)
	u.playbackAlignedText(g, x+c.Number.Min.X, y, c.Number.Dx(), 36, "#", nativeTextStyle{Size: typeCaption, Color: muted, Align: text.Middle})
	names := [4]string{"Título", "Artista", "Álbum", "Duración"}
	for i, r := range geom.TrackHeaderCells(c) {
		if r.Empty() {
			continue
		}
		label := names[i]
		sorted := !u.usesOriginalOrder() && u.col == i
		color := muted
		if sorted {
			color = coral
			if u.desc {
				label += " ↓"
			} else {
				label += " ↑"
			}
		}
		if u.page != "Cola" {
			if u.button(g, fmt.Sprintf("track-sort-%d", i), x+r.Min.X, y, r.Dx(), r.Dy(), nil, "", ink{}, "Ordenar por "+names[i]) {
				u.chooseNativeTrackSort(i)
			}
		}
		if i == 3 {
			// Right aligned with durations; the clock remains recognizable at narrow widths.
			icon(g, x+r.Max.X-22, y+9, 18, icons.Clock3, color)
			if sorted {
				arrow := icons.ArrowUp
				if u.desc {
					arrow = icons.ArrowDown
				}
				icon(g, x+r.Max.X-42, y+10, 16, arrow, color)
			}
		} else {
			u.text(g, x+r.Min.X, y, r.Dx(), r.Dy(), label, nativeTextStyle{Size: typeCaption, Color: color, Bold: sorted})
		}
	}
	if !c.Favorite.Empty() {
		icon(g, x+c.Favorite.Min.X+(c.Favorite.Dx()-19)/2, y+8, 19, icons.Heart, muted)
	}

	area(g, x, y+40, w, h-40, func(g ctx) {
		material.List(u.th, &u.list).Layout(g, len(u.rows), func(g ctx, i int) dim {
			u.drawNativeTrackRow(g, c, rowW, i, p)
			return dim{Size: image.Pt(px(g, rowW), px(g, geom.LibraryRowHeight))}
		})
	})
}

func (u *ui) drawNativeTrackRow(g ctx, c geom.TrackColumns, rowW, i int, p PlaybackState) {
	t := u.rows[i]
	now := p.Path != "" && t.Path == p.Path
	if now {
		box(g, 4, 2, rowW-8, geom.LibraryRowHeight-4, radiusMD, blendTheme(panel, coral, 10))
	} else if i == u.selected {
		box(g, 4, 2, rowW-8, geom.LibraryRowHeight-4, radiusMD, surfaceRaised())
	}

	hitW := rowW
	if !c.Favorite.Empty() {
		hitW = c.Favorite.Min.X - 4
	}
	rowID := fmt.Sprintf("row:%d:%s", i, t.ID)
	if u.button(g, rowID, 4, 2, hitW-4, geom.LibraryRowHeight-4, nil, "", ink{}, t.Title+" - "+t.Artist) {
		if u.page == "Cola" {
			u.selectRow(i)
		} else {
			u.play(i)
		}
	}
	if now {
		box(g, 4, 10, 3, geom.LibraryRowHeight-20, radiusPill, coral)
		status := icons.PauseFilled
		if p.IsPlaying {
			status = icons.PlayFilled
		}
		icon(g, c.Number.Min.X+7, 18, 16, status, coral)
	} else {
		u.playbackAlignedText(g, c.Number.Min.X, 0, c.Number.Dx(), geom.LibraryRowHeight, fmt.Sprint(i+1), nativeTextStyle{Size: typeMicro, Color: muted, Align: text.Middle})
	}
	a := c.Cover
	u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), t, 96, radiusMD)
	col := fg
	if now {
		col = coral
	}
	if !t.Available {
		col = muted
	}
	ti := c.Title
	if c.Artist.Empty() {
		u.text(g, ti.Min.X, 5, ti.Dx(), 25, t.Title, nativeTextStyle{Size: typeUI, Color: col, Bold: true})
		u.caption(g, ti.Min.X, 30, ti.Dx(), 18, t.Artist, muted)
	} else {
		u.text(g, ti.Min.X, 0, ti.Dx(), geom.LibraryRowHeight, t.Title, nativeTextStyle{Size: typeUI, Color: col, Bold: true})
		u.text(g, c.Artist.Min.X, 0, c.Artist.Dx(), geom.LibraryRowHeight, t.Artist, nativeTextStyle{Size: typeUI, Color: muted})
		u.text(g, c.Album.Min.X, 0, c.Album.Dx(), geom.LibraryRowHeight, t.Album, nativeTextStyle{Size: typeUI, Color: muted})
	}
	duration := clock(t.DurationSeconds)
	if !t.Available {
		duration = "—"
	}
	u.playbackAlignedText(g, c.Duration.Min.X, 0, c.Duration.Dx()-4, geom.LibraryRowHeight, duration, nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
	if !c.Favorite.Empty() {
		u.drawNativeTrackFavorite(g, c.Favorite, rowID, t, i == u.selected, now)
	}
	if i+1 < len(u.rows) {
		box(g, c.Cover.Min.X, geom.LibraryRowHeight-1, rowW-c.Cover.Min.X-8, 1, 0, withAlpha(line, 145))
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
	ic, c := icons.Heart, fg
	if t.Favorite {
		ic, c = icons.HeartFilled, coral
	}
	icon(g, r.Min.X+(r.Dx()-iconMD)/2, r.Min.Y+(r.Dy()-iconMD)/2, iconMD, ic, c)
}
