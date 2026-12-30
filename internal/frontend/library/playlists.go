package library

import (
	"fmt"
	"image"
	"strings"

	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/ui"
)

func drawNativePlaylistArt(u *ui.State, g ui.Context, x, y, n int, covers []string) {
	if n <= 0 {
		return
	}
	if len(covers) == 0 {
		ui.Box(g, x, y, n, n, ui.RadiusLG, palette.BlendTheme(ui.Panel, ui.Coral, 15))
		ui.Icon(g, x+(n-32)/2, y+(n-32)/2, 32, icons.ListMusic, ui.Coral)
		return
	}
	if len(covers) == 1 {
		u.ArtRounded(g, x, y, n, ui.Song{CoverID: covers[0]}, 96, ui.RadiusLG)
		return
	}
	ui.Area(g, x, y, n, n, func(g ui.Context) {
		defer clip.UniformRRect(image.Rectangle{Max: image.Pt(ui.Px(g, n), ui.Px(g, n))}, ui.Px(g, ui.CornerRadius(n, n, ui.RadiusLG))).Push(g.Ops).Pop()
		half := (n - 2) / 2
		ui.Box(g, 0, 0, n, n, 0, ui.SurfaceSunken())
		for j, id := range covers[:min(4, len(covers))] {
			u.ArtRounded(g, (j%2)*(half+2), (j/2)*(half+2), half, ui.Song{CoverID: id}, 96, ui.RadiusXS)
		}
	})
}

func playlistsPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	ui.Box(g, x, y, w, 82, ui.RadiusLG, ui.SurfaceRaised())
	u.CardTitle(g, x+12, y+2, w-24, 29, "Una lista para cada momento")
	u.InputField(g, x+12, y+34, w-146, 38, 12, &u.Playlists.Name, "Nombre de la nueva playlist", ui.TypeBody)
	if u.Button(g, "createpl", x+w-122, y+34, 110, 38, icons.Plus, "Crear", ui.Coral) {
		name := strings.TrimSpace(u.Playlists.Name.Text())
		if name == "" {
			u.Message = "Escribe un nombre"
		} else {
			commands.CreatePlaylist(u, name)
			u.Playlists.Name.SetText("")
		}
	}
	title := "Tu colección de playlists"
	if t, ok := u.ByID[u.Playlists.PendingTrack]; ok {
		title = "Añadir: " + t.Title
	}
	u.CardTitle(g, x, y+90, w-110, 32, title)
	if u.Playlists.PendingTrack != "" && u.Button(g, "canceladd", x+w-102, y+90, 102, 32, nil, "Cancelar", ui.Line) {
		u.Playlists.PendingTrack = ""
	}
	if len(u.Library.Playlists) == 0 {
		u.EmptyState(g, x, y+136, w, "Crea tu primera lista", "Agrupa canciones por género, estado de ánimo o cualquier idea.")
		return
	}
	cols, tw, rows := geom.CardGrid(max(1, w-16), len(u.Library.Playlists), 210)
	art := min(134, tw-20)
	height := art + 104
	ui.Area(g, x, y+128, w, h-128, func(g ui.Context) {
		material.List(u.Material, &u.Playlists.List).Layout(g, rows, func(g ui.Context, row int) ui.Dimensions {
			for i := row * cols; i < min(len(u.Library.Playlists), (row+1)*cols); i++ {
				pl := u.Library.Playlists[i]
				drawNativePlaylistTile(u, g, (i%cols)*(tw+ui.SpaceMD), 0, tw, art, pl)
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, w-14), ui.Px(g, height))}
		})
	})
}

func drawNativePlaylistTile(u *ui.State, g ui.Context, x, y, w, art int, pl ui.Playlist) {
	ui.Box(g, x, y, w, art+94, ui.RadiusXL, ui.SurfaceRaised())
	drawNativePlaylistArt(u, g, x+(w-art)/2, y+8, art, pl.Covers)
	u.CardTitle(g, x+12, y+art+10, w-24, 26, pl.Name)
	u.Caption(g, x+12, y+art+36, w-24, 21, fmt.Sprintf("%d canciones", pl.TrackCount), ui.Muted)
	deleting := u.Playlists.ConfirmDelete && u.Playlists.ID == pl.ID
	label := "Abrir"
	if u.Playlists.PendingTrack != "" {
		label = "Añadir"
	}
	if deleting {
		label = "Cancelar"
	}
	tone := ui.Coral
	if deleting {
		tone = ui.SurfaceRaised()
	}
	if u.Button(g, "pl:"+pl.ID, x+10, y+art+59, w-110, 28, icons.ChevronRight, label, tone) {
		if deleting {
			u.Playlists.ConfirmDelete = false
			u.Message = ""
			g.Execute(op.InvalidateCmd{})
			return
		}
		if u.Playlists.PendingTrack != "" {
			commands.AddPlaylistTrack(u, pl.ID, u.Playlists.PendingTrack)
			u.Playlists.PendingTrack = ""
			u.Message = "Pista añadida a " + pl.Name
		} else {
			commands.OpenPlaylist(u, pl.ID)
		}
	}
	deleteLabel := "Eliminar"
	deleteTone := ui.Line
	if deleting {
		deleteLabel = "Confirmar"
		deleteTone = ui.Coral
	}
	if u.Button(g, "del:"+pl.ID, x+w-96, y+art+59, 86, 28, nil, deleteLabel, deleteTone) {
		if deleting {
			id := pl.ID
			commands.ChangeLibrary(u, func(s ui.Service) error { return s.DeletePlaylist(id) })
			u.Playlists.ConfirmDelete = false
		} else {
			u.Playlists.ID = pl.ID
			u.Playlists.ConfirmDelete = true
			g.Execute(op.InvalidateCmd{})
			u.Message = "¿Eliminar " + pl.Name + "? Confirma o cancela; los archivos se conservan."
		}
	}
}
