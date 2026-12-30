package library

import (
	"fmt"
	"image"

	"gioui.org/text"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

func Table(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState) {
	if w <= 0 || h <= 40 {
		return
	}
	rowW := max(1, w-14)
	c := geom.LibraryTrackColumns(rowW, u.Page != "Cola")
	if u.TerminalChrome {
		ui.Divider(g, x, y, rowW)
	} else {
		ui.FramedBox(g, x, y, rowW, geom.TrackTableHeight(h, len(u.Rows)), ui.RadiusXL, 1, ui.Panel, ui.Line)
		ui.Box(g, x+1, y+1, rowW-2, 35, ui.RadiusMD, ui.SurfaceRaised())
	}
	ui.Divider(g, x+8, y+36, rowW-16)
	u.PlaybackAlignedText(g, x+c.Number.Min.X, y, c.Number.Dx(), 36, "#", ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.Middle})
	names := [4]string{"Título", "Artista", "Álbum", "Duración"}
	for i, r := range geom.TrackHeaderCells(c) {
		if r.Empty() {
			continue
		}
		label := names[i]
		sorted := !u.UsesOriginalOrder() && u.Column == i
		color := ui.Muted
		if sorted {
			color = ui.Coral
			if u.Descending {
				label += " ↓"
			} else {
				label += " ↑"
			}
		}
		if u.Page != "Cola" {
			if u.Button(g, fmt.Sprintf("track-sort-%d", i), x+r.Min.X, y, r.Dx(), r.Dy(), nil, "", ui.Ink{}, "Ordenar por "+names[i]) {
				u.ChooseTrackSort(i)
			}
		}
		if i == 3 {
			// Right aligned with durations; the clock remains recognizable at narrow widths.
			ui.Icon(g, x+r.Max.X-22, y+9, 18, icons.Clock3, color)
			if sorted {
				arrow := icons.ArrowUp
				if u.Descending {
					arrow = icons.ArrowDown
				}
				ui.Icon(g, x+r.Max.X-42, y+10, 16, arrow, color)
			}
		} else {
			u.Text(g, x+r.Min.X, y, r.Dx(), r.Dy(), label, ui.TextStyle{Size: ui.TypeCaption, Color: color, Bold: sorted})
		}
	}
	if !c.Favorite.Empty() {
		ui.Icon(g, x+c.Favorite.Min.X+(c.Favorite.Dx()-19)/2, y+8, 19, icons.Heart, ui.Muted)
	}

	ui.Area(g, x, y+40, w, h-40, func(g ui.Context) {
		material.List(u.Material, &u.List).Layout(g, len(u.Rows), func(g ui.Context, i int) ui.Dimensions {
			drawNativeTrackRow(u, g, c, rowW, i, p)
			return ui.Dimensions{Size: image.Pt(ui.Px(g, rowW), ui.Px(g, geom.LibraryRowHeight))}
		})
	})
}

func drawNativeTrackRow(u *ui.State, g ui.Context, c geom.TrackColumns, rowW, i int, p ui.PlaybackState) {
	t := u.Rows[i]
	now := p.Path != "" && t.Path == p.Path
	if now {
		ui.Box(g, 4, 2, rowW-8, geom.LibraryRowHeight-4, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 10))
	} else if i == u.Selected {
		ui.Box(g, 4, 2, rowW-8, geom.LibraryRowHeight-4, ui.RadiusMD, ui.SurfaceRaised())
	}

	hitW := rowW
	if !c.Favorite.Empty() {
		hitW = c.Favorite.Min.X - 4
	}
	rowID := fmt.Sprintf("row:%d:%s", i, t.ID)
	if u.Button(g, rowID, 4, 2, hitW-4, geom.LibraryRowHeight-4, nil, "", ui.Ink{}, t.Title+" - "+t.Artist) {
		if u.Page == "Cola" {
			u.SelectRow(i)
		} else {
			commands.Play(u, i)
		}
	}
	if now {
		ui.Box(g, 4, 10, 3, geom.LibraryRowHeight-20, ui.RadiusPill, ui.Coral)
		status := icons.PauseFilled
		if p.IsPlaying {
			status = icons.PlayFilled
		}
		ui.Icon(g, c.Number.Min.X+7, 18, 16, status, ui.Coral)
	} else {
		u.PlaybackAlignedText(g, c.Number.Min.X, 0, c.Number.Dx(), geom.LibraryRowHeight, fmt.Sprint(i+1), ui.TextStyle{Size: ui.TypeMicro, Color: ui.Muted, Align: text.Middle})
	}
	a := c.Cover
	u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), t, 96, ui.RadiusMD)
	col := ui.Foreground
	if now {
		col = ui.Coral
	}
	if !t.Available {
		col = ui.Muted
	}
	ti := c.Title
	if c.Artist.Empty() {
		u.Text(g, ti.Min.X, 5, ti.Dx(), 25, t.Title, ui.TextStyle{Size: ui.TypeUI, Color: col, Bold: true})
		u.Caption(g, ti.Min.X, 30, ti.Dx(), 18, t.Artist, ui.Muted)
	} else {
		u.Text(g, ti.Min.X, 0, ti.Dx(), geom.LibraryRowHeight, t.Title, ui.TextStyle{Size: ui.TypeUI, Color: col, Bold: true})
		u.Text(g, c.Artist.Min.X, 0, c.Artist.Dx(), geom.LibraryRowHeight, t.Artist, ui.TextStyle{Size: ui.TypeUI, Color: ui.Muted})
		u.Text(g, c.Album.Min.X, 0, c.Album.Dx(), geom.LibraryRowHeight, t.Album, ui.TextStyle{Size: ui.TypeUI, Color: ui.Muted})
	}
	duration := ui.Clock(t.DurationSeconds)
	if !t.Available {
		duration = "—"
	}
	u.PlaybackAlignedText(g, c.Duration.Min.X, 0, c.Duration.Dx()-4, geom.LibraryRowHeight, duration, ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.End})
	if !c.Favorite.Empty() {
		drawNativeTrackFavorite(u, g, c.Favorite, rowID, t, i == u.Selected, now)
	}
	if i+1 < len(u.Rows) {
		ui.Box(g, c.Cover.Min.X, geom.LibraryRowHeight-1, rowW-c.Cover.Min.X-8, 1, 0, ui.WithAlpha(ui.Line, 145))
	}

}

func nativeFavoriteIndicatorVisible(favorite, selected, playing, rowHover, actionHover, focused bool) bool {
	return favorite || selected || playing || rowHover || actionHover || focused
}

func drawNativeTrackFavorite(u *ui.State, g ui.Context, r image.Rectangle, rowID string, t ui.Song, selected, playing bool) {
	id := rowID + ":favorite"
	if u.Button(g, id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ui.Ink{}, "Favorito: "+t.Title) {
		commands.ToggleFavorite(u, t.ID)
	}
	row, action := u.Buttons[rowID], u.Buttons[id]
	if !nativeFavoriteIndicatorVisible(t.Favorite, selected, playing, row != nil && row.Hovered(), action != nil && action.Hovered(), action != nil && g.Focused(action)) {
		return
	}
	ic, c := icons.Heart, ui.Foreground
	if t.Favorite {
		ic, c = icons.HeartFilled, ui.Coral
	}
	ui.Icon(g, r.Min.X+(r.Dx()-ui.IconMD)/2, r.Min.Y+(r.Dy()-ui.IconMD)/2, ui.IconMD, ic, c)
}
