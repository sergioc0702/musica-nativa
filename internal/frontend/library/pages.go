// Package library draws the catalog, groups, track lists and playlists.
package library

import (
	"fmt"
	"image"
	"strings"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/ui"
)

// Library navigation owns its headers, layout and actions. The shell remains
// unaware of collection-specific presentation, and other blocks keep their views.
func DrawPage(u *ui.State, g ui.Context, x, w, bottom int, p ui.PlaybackState, cur ui.Song) bool {
	switch u.Page {
	case "Inicio":
		now := g.Now
		m := u.HomeModel(now)
		info := fmt.Sprintf("%d canciones · %d álbumes · %d artistas", m.SongCount, m.AlbumCount, m.ArtistCount)
		if u.TerminalChrome && u.Message == "" && (u.ScanProgress.Phase == "" || u.ScanProgress.Phase == "done") {
			u.Text(g, x, 66, min(125, w), 26, "01 / INICIO", ui.TextStyle{Size: 13, Color: ui.Coral, Bold: true})
			u.Text(g, x+130, 66, w-130, 26, info, ui.TextStyle{Size: 12, Color: ui.Muted})
			ui.Divider(g, x, 94, w)
			homeOverview(u, g, x, 100, w, bottom-100, p, cur, m)
			return true
		}
		if w < 776 {
			info += " · " + ui.LibraryDuration(m.Seconds)
		} else {
			info = "Tu música, a tu ritmo"
		}
		heading := nativeGreeting(now)
		if u.MixtapeChrome {
			heading = "Mis cintas"
			info = fmt.Sprintf("%d canciones · Biblioteca local", m.SongCount)
		}
		LibraryHeading(u, g, x, w, heading, info, nil)
		homeOverview(u, g, x, 143, w, bottom-143, p, cur, m)
	case "Canciones", "Favoritos":
		drawNativeSongCollection(u, g, x, w, bottom, p)
	case "Álbumes", "Artistas":
		info := fmt.Sprintf("%d %s · Explora tu colección", len(u.Groups), u.Page)
		LibraryHeading(u, g, x, w, u.Page, info, nil)
		groupPanel(u, g, x, 143, w, bottom-143)
	case "Playlists":
		LibraryHeading(u, g, x, w, "Tus playlists", fmt.Sprintf("%d listas de reproducción", len(u.Library.Playlists)), icons.ListMusic)
		playlistsPanel(u, g, x, 143, w, bottom-143)
	case "Grupo", "Lista":
		drawNativeCollectionDetail(u, g, x, w, bottom, p)
	default:
		return false
	}
	return true
}

func LibraryHeading(u *ui.State, g ui.Context, x, w int, title, info string, mark []byte) {
	if len(mark) > 0 {
		ui.Box(g, x, 72, 46, 46, ui.RadiusLG, palette.BlendTheme(ui.Panel, ui.Coral, 18))
		ui.Icon(g, x+11, 83, 24, mark, ui.Coral)
		x += 58
		w -= 58
	}
	u.PageTitle(g, x, 67, w, 43, title)
	if u.ScanProgress.Phase != "" && u.ScanProgress.Phase != "done" && u.Message == "" {
		info = fmt.Sprintf("Escaneando: %d pistas", u.ScanProgress.Discovered)
	}
	if u.Message != "" {
		ui.Box(g, x, 108, w, 26, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 8))
		u.Caption(g, x+8, 108, w-42, 26, u.Message, ui.Foreground)
		if u.Button(g, "notice-dismiss", x+w-28, 108, 26, 26, icons.X, "", ui.Ink{}, "Cerrar aviso") {
			u.Message = ""
		}
		return
	}
	u.Caption(g, x, 108, w, 24, info, ui.Muted)
}

func drawNativeSongCollection(u *ui.State, g ui.Context, x, w, bottom int, p ui.PlaybackState) {
	title, info := "Canciones", fmt.Sprintf("%d canciones · %s de música", len(u.Rows), ui.LibraryDuration(u.TrackSummary.Seconds))
	var mark []byte
	if u.Page == "Favoritos" {
		title = "Tus favoritas"
		info = fmt.Sprintf("%d canciones · %s de tus canciones favoritas", len(u.Rows), ui.LibraryDuration(u.TrackSummary.Seconds))
		mark = icons.HeartFilled
	}
	LibraryHeading(u, g, x, w, title, info, mark)
	if len(u.Rows) == 0 {
		heading, detail := nativeLibraryEmptyCopy(u.Page, u.Query, len(u.Library.Tracks))
		u.EmptyState(g, x, 156, w, heading, detail)
		if u.Page == "Canciones" && len(u.Library.Tracks) == 0 && strings.TrimSpace(u.Query) == "" {
			if u.Button(g, "empty-add", x, 250, min(w, 210), 40, icons.Plus, "Añadir música", ui.Coral) {
				commands.ChooseFolder(u)
			}
		}
		return
	}
	drawNativeLibraryToolbar(u, g, x, 143, w, false)
	Table(u, g, x, 197, w, bottom-197, p)
}

func drawNativeLibraryToolbar(u *ui.State, g ui.Context, x, y, w int, remove bool) {
	l := geom.LibraryToolbarGeometry(w, remove)
	r := l.Play.Add(image.Pt(x, y))
	playLabel := "Reproducir todo"
	if r.Dx() < 171 {
		playLabel = "Reproducir"
	}
	if u.Button(g, "playall", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.PlayFilled, playLabel, ui.Coral, "Reproducir todo") {
		commands.Play(u, 0)
	}
	r = l.Shuffle.Add(image.Pt(x, y))
	tone := ui.Line
	if u.Service.PlayMode().Shuffle {
		tone = ui.Active
	}
	label := "Aleatorio"
	if r.Dx() < 90 {
		label = ""
	}
	if u.Button(g, "mix", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.Shuffle, label, tone, "Aleatorio") {
		commands.Control(u, "shuffle", 0)
	}
	r = l.Sort.Add(image.Pt(x, y))
	sortLabel := []string{"Título", "Artista", "Álbum", "Duración"}[max(0, min(3, u.Column))]
	if u.UsesOriginalOrder() {
		sortLabel = "Original"
	}
	if u.Button(g, "order", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.ArrowDownUp, sortLabel, ui.Line, "Ordenar por "+sortLabel) {
		u.CycleTrackSort()
	}
	if remove {
		r = l.Remove.Add(image.Pt(x, y))
		label = "Quitar"
		if r.Dx() < 90 {
			label = ""
		}
		if u.Button(g, "removefromlist", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.Minus, label, ui.Line, "Quitar selección de la playlist") {
			commands.RemoveSelectedFromPlaylist(u)
		}
	}
}

func drawNativeCollectionDetail(u *ui.State, g ui.Context, x, w, bottom int, p ui.PlaybackState) {
	title, kind, subtitle := u.GroupName, "ÁLBUM", ""
	var cover ui.Song
	var covers []string
	playlist := u.Page == "Lista"
	if playlist {
		kind = "PLAYLIST"
		title = "Lista de reproducción"
		for _, pl := range u.Library.Playlists {
			if pl.ID == u.Playlists.ID {
				title = pl.Name
				covers = pl.Covers
				break
			}
		}
	} else {
		if !u.GroupAlbum {
			kind = "ARTISTA"
		}
		if len(u.All) > 0 {
			cover = u.GroupCover
			if u.GroupAlbum {
				subtitle = collection.TextOr(u.All[0].AlbumArtist, collection.TextOr(u.All[0].Artist, "Artista desconocido"))
			}
		}
	}
	geo := geom.LibraryDetailGeometry(w)
	y := 67
	hero := geo.Hero.Add(image.Pt(x, y))
	tint := nativeLibraryTint(u, cover)
	if playlist && len(covers) > 0 {
		tint = nativeLibraryTint(u, ui.Song{CoverID: covers[0]})
	}
	scenes.DrawThemeHero(u, g, hero, tint)
	a := geo.Art.Add(image.Pt(x, y))
	if playlist {
		drawNativePlaylistArt(u, g, a.Min.X, a.Min.Y, a.Dx(), covers)
	} else {
		rad := ui.RadiusXL
		if !u.GroupAlbum {
			rad = ui.RadiusPill
		}
		if !u.GroupAlbum && cover.CoverID == "" {
			ui.Box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), rad, palette.BlendTheme(ui.Panel, ui.Coral, 22))
			u.SectionTitle(g, a.Min.X+12, a.Min.Y, a.Dx()-24, a.Dy(), nativeGroupInitials(title))
		} else {
			u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), cover, 256, rad)
		}
	}
	m := geo.Copy.Add(image.Pt(x, y))
	u.Text(g, m.Min.X, m.Min.Y, m.Dx(), 25, kind, ui.TextStyle{Size: ui.TypeMicro, Bold: true, Color: ui.Coral})
	u.Text(g, m.Min.X, m.Min.Y+26, m.Dx(), 56, title, ui.TextStyle{Size: ui.TypePageTitle, Bold: true, Lines: 2})
	info := fmt.Sprintf("%d canciones", len(u.All))
	if u.Query != "" {
		info = fmt.Sprintf("%d de %d canciones", len(u.Rows), len(u.All))
	}
	if len(u.Rows) > 0 {
		info += " · " + ui.LibraryDuration(u.TrackSummary.Seconds)
	}
	if subtitle != "" {
		info = subtitle + " · " + info
	}
	if u.Message != "" {
		info = u.Message
	}
	u.Caption(g, m.Min.X, m.Min.Y+83, m.Dx(), 24, info, ui.Foreground)
	back := geo.Back.Add(image.Pt(x, y))
	if u.Button(g, "back-detail", back.Min.X, back.Min.Y, back.Dx(), back.Dy(), icons.ArrowLeft, "Volver", ui.Ink{}) {
		if playlist {
			u.Navigate("Playlists")
		} else if u.GroupAlbum {
			u.Navigate("Álbumes")
		} else {
			u.Navigate("Artistas")
		}
		return
	}
	nextY := hero.Max.Y + 12
	if len(u.Rows) == 0 {
		msg := "Esta colección no tiene canciones visibles."
		if playlist {
			msg = "Añade canciones a esta playlist desde tu biblioteca."
		}
		if u.Query != "" {
			msg = "Prueba con otra búsqueda."
		}
		u.EmptyState(g, x, nextY, w, "Sin canciones", msg)
		return
	}
	drawNativeLibraryToolbar(u, g, x, nextY, w, playlist)
	Table(u, g, x, nextY+54, w, bottom-(nextY+54), p)
}

func nativeLibraryEmptyCopy(page, query string, libraryCount int) (string, string) {
	if strings.TrimSpace(query) != "" {
		return "No encontramos canciones", "Prueba con otra búsqueda."
	}
	if page == "Favoritos" {
		return "Aquí viven tus favoritas", "Marca canciones con el corazón para encontrarlas aquí."
	}
	if libraryCount == 0 {
		return "Tu biblioteca está vacía", "Añade una carpeta local para comenzar."
	}
	return "No encontramos canciones", "Prueba con otra búsqueda."
}
