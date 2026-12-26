//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	"strings"
)

func (u *ui) drawNativePlaylistArt(g ctx, x, y, n int, covers []string) {
	if n <= 0 {
		return
	}
	if len(covers) == 0 {
		box(g, x, y, n, n, radiusLG, blendTheme(panel, coral, 15))
		icon(g, x+(n-32)/2, y+(n-32)/2, 32, icons.ListMusic, coral)
		return
	}
	if len(covers) == 1 {
		u.artRounded(g, x, y, n, song{CoverID: covers[0]}, 96, radiusLG)
		return
	}
	area(g, x, y, n, n, func(g ctx) {
		defer clip.UniformRRect(image.Rectangle{Max: image.Pt(px(g, n), px(g, n))}, px(g, nativeCornerRadius(n, n, radiusLG))).Push(g.Ops).Pop()
		half := (n - 2) / 2
		box(g, 0, 0, n, n, 0, surfaceSunken())
		for j, id := range covers[:min(4, len(covers))] {
			u.artRounded(g, (j%2)*(half+2), (j/2)*(half+2), half, song{CoverID: id}, 96, radiusXS)
		}
	})
}

func (u *ui) playlistsPanel(g ctx, x, y, w, h int) {
	box(g, x, y, w, 82, radiusLG, surfaceRaised())
	u.cardTitle(g, x+12, y+2, w-24, 29, "Una lista para cada momento")
	u.inputField(g, x+12, y+34, w-146, 38, 12, &u.playlistName, "Nombre de la nueva playlist", typeBody)
	if u.button(g, "createpl", x+w-122, y+34, 110, 38, icons.Plus, "Crear", coral) {
		name := strings.TrimSpace(u.playlistName.Text())
		if name == "" {
			u.msg = "Escribe un nombre"
		} else {
			u.createNativePlaylist(name)
			u.playlistName.SetText("")
		}
	}
	title := "Tu colección de playlists"
	if t, ok := u.byID[u.playlistPendingTrack]; ok {
		title = "Añadir: " + t.Title
	}
	u.cardTitle(g, x, y+90, w-110, 32, title)
	if u.playlistPendingTrack != "" && u.button(g, "canceladd", x+w-102, y+90, 102, 32, nil, "Cancelar", line) {
		u.playlistPendingTrack = ""
	}
	if len(u.library.Playlists) == 0 {
		u.emptyState(g, x, y+136, w, "Crea tu primera lista", "Agrupa canciones por género, estado de ánimo o cualquier idea.")
		return
	}
	cols, tw, rows := geom.CardGrid(max(1, w-16), len(u.library.Playlists), 210)
	art := min(134, tw-20)
	height := art + 104
	area(g, x, y+128, w, h-128, func(g ctx) {
		material.List(u.th, &u.playlistList).Layout(g, rows, func(g ctx, row int) dim {
			for i := row * cols; i < min(len(u.library.Playlists), (row+1)*cols); i++ {
				pl := u.library.Playlists[i]
				u.drawNativePlaylistTile(g, (i%cols)*(tw+spaceMD), 0, tw, art, pl)
			}
			return dim{Size: imagePoint(px(g, w-14), px(g, height))}
		})
	})
}
func (u *ui) drawNativePlaylistTile(g ctx, x, y, w, art int, pl Playlist) {
	box(g, x, y, w, art+94, radiusXL, surfaceRaised())
	u.drawNativePlaylistArt(g, x+(w-art)/2, y+8, art, pl.Covers)
	u.cardTitle(g, x+12, y+art+10, w-24, 26, pl.Name)
	u.caption(g, x+12, y+art+36, w-24, 21, fmt.Sprintf("%d canciones", pl.TrackCount), muted)
	deleting := u.confirmPlaylistDelete && u.playlistID == pl.ID
	label := "Abrir"
	if u.playlistPendingTrack != "" {
		label = "Añadir"
	}
	if deleting {
		label = "Cancelar"
	}
	tone := coral
	if deleting {
		tone = surfaceRaised()
	}
	if u.button(g, "pl:"+pl.ID, x+10, y+art+59, w-110, 28, icons.ChevronRight, label, tone) {
		if deleting {
			u.confirmPlaylistDelete = false
			u.msg = ""
			g.Execute(op.InvalidateCmd{})
			return
		}
		if u.playlistPendingTrack != "" {
			u.addNativePlaylistTrack(pl.ID, u.playlistPendingTrack)
			u.playlistPendingTrack = ""
			u.msg = "Pista añadida a " + pl.Name
		} else {
			u.openPlaylist(pl.ID)
		}
	}
	deleteLabel := "Eliminar"
	deleteTone := line
	if deleting {
		deleteLabel = "Confirmar"
		deleteTone = coral
	}
	if u.button(g, "del:"+pl.ID, x+w-96, y+art+59, 86, 28, nil, deleteLabel, deleteTone) {
		if deleting {
			id := pl.ID
			u.changeLibrary(func(s *LibraryService) error { return s.DeletePlaylist(id) })
			u.confirmPlaylistDelete = false
		} else {
			u.playlistID = pl.ID
			u.confirmPlaylistDelete = true
			g.Execute(op.InvalidateCmd{})
			u.msg = "¿Eliminar " + pl.Name + "? Confirma o cancela; los archivos se conservan."
		}
	}
}
