package library

import (
	"image"

	"gioui.org/widget/material"

	geom "musica-nativa/internal/frontend/geometry"
	"musica-nativa/internal/frontend/scenes"
	vaporwavegio "musica-nativa/internal/frontend/themes/vaporwave"
	"musica-nativa/internal/frontend/ui"
)

func groupPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	if len(u.Groups) == 0 {
		u.EmptyState(g, x, y, w, "Sin resultados", "Prueba con otra búsqueda.")
		return
	}
	cols, tw, rows := geom.CardGrid(max(1, w-16), len(u.Groups), 160)
	album := u.Page == "Álbumes"
	items := u.Groups
	d := geom.LibraryTileGeometry(tw)
	if u.VaporwaveChrome {
		d = vaporwavegio.TileGeometry(tw)
	}
	ui.Area(g, x, y, w, h, func(g ui.Context) {
		material.List(u.Material, &u.GroupList).Layout(g, rows, func(g ui.Context, row int) ui.Dimensions {
			for i := row * cols; i < min(len(items), (row+1)*cols); i++ {
				a := items[i]
				xx := (i % cols) * (tw + ui.SpaceMD)
				if u.VaporwaveChrome {
					scenes.DrawVaporwaveGroupTile(u, g, xx, 2, tw, a, album, "group:"+a.Key, d, false, i+1)
				} else {
					drawNativeGroupTile(u, g, xx, 2, tw, a, album, "group:"+a.Key)
				}
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, w-14), ui.Px(g, d.Card.Dy()+12))}
		})
	})
}
