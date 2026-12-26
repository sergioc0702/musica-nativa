//go:build !wails

package gioapp

import (
	"fmt"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	"strings"
	"time"
)

// Library navigation owns its headers, layout and actions. The shell remains
// unaware of collection-specific presentation, and other blocks keep their views.
func (u *ui) drawNativeLibraryPage(g ctx, x, w, bottom int, p PlaybackState, cur song) bool {
	switch u.page {
	case "Inicio":
		now := time.Now()
		m := u.nativeHomeModel(now)
		info := fmt.Sprintf("%d canciones · %d álbumes · %d artistas", m.songCount, m.albumCount, m.artistCount)
		if u.terminalChrome && u.msg == "" && (u.scanProgress.Phase == "" || u.scanProgress.Phase == "done") {
			u.text(g, x, 66, min(125, w), 26, "01 / INICIO", nativeTextStyle{Size: 13, Color: coral, Bold: true})
			u.text(g, x+130, 66, w-130, 26, info, nativeTextStyle{Size: 12, Color: muted})
			divider(g, x, 94, w)
			u.homeOverview(g, x, 100, w, bottom-100, p, cur)
			return true
		}
		if w < 776 {
			info += " · " + nativeLibraryDuration(m.seconds)
		} else {
			info = "Tu música, a tu ritmo"
		}
		heading := nativeGreeting(now)
		if u.mixtapeChrome {
			heading = "Mis cintas"
			info = fmt.Sprintf("%d canciones · Biblioteca local", m.songCount)
		}
		u.libraryHeading(g, x, w, heading, info, nil)
		u.homeOverview(g, x, 143, w, bottom-143, p, cur)
	case "Canciones", "Favoritos":
		u.drawNativeSongCollection(g, x, w, bottom, p)
	case "Álbumes", "Artistas":
		info := fmt.Sprintf("%d %s · Explora tu colección", len(u.groups), u.page)
		u.libraryHeading(g, x, w, u.page, info, nil)
		u.groupPanel(g, x, 143, w, bottom-143)
	case "Playlists":
		u.libraryHeading(g, x, w, "Tus playlists", fmt.Sprintf("%d listas de reproducción", len(u.library.Playlists)), icons.ListMusic)
		u.playlistsPanel(g, x, 143, w, bottom-143)
	case "Grupo", "Lista":
		u.drawNativeCollectionDetail(g, x, w, bottom, p)
	default:
		return false
	}
	return true
}
func (u *ui) libraryHeading(g ctx, x, w int, title, info string, mark []byte) {
	if len(mark) > 0 {
		box(g, x, 72, 46, 46, radiusLG, blendTheme(panel, coral, 18))
		icon(g, x+11, 83, 24, mark, coral)
		x += 58
		w -= 58
	}
	u.pageTitle(g, x, 67, w, 43, title)
	if u.scanProgress.Phase != "" && u.scanProgress.Phase != "done" && u.msg == "" {
		info = fmt.Sprintf("Escaneando: %d pistas", u.scanProgress.Discovered)
	}
	if u.msg != "" {
		box(g, x, 108, w, 26, radiusMD, blendTheme(panel, coral, 8))
		u.caption(g, x+8, 108, w-42, 26, u.msg, fg)
		if u.button(g, "notice-dismiss", x+w-28, 108, 26, 26, icons.X, "", ink{}, "Cerrar aviso") {
			u.msg = ""
		}
		return
	}
	u.caption(g, x, 108, w, 24, info, muted)
}
func (u *ui) drawNativeSongCollection(g ctx, x, w, bottom int, p PlaybackState) {
	title, info := "Canciones", fmt.Sprintf("%d canciones · %s de música", len(u.rows), nativeLibraryDuration(u.trackSummary.Seconds))
	var mark []byte
	if u.page == "Favoritos" {
		title = "Tus favoritas"
		info = fmt.Sprintf("%d canciones · %s de tus canciones favoritas", len(u.rows), nativeLibraryDuration(u.trackSummary.Seconds))
		mark = icons.HeartFilled
	}
	u.libraryHeading(g, x, w, title, info, mark)
	if len(u.rows) == 0 {
		heading, detail := nativeLibraryEmptyCopy(u.page, u.query, len(u.library.Tracks))
		u.emptyState(g, x, 156, w, heading, detail)
		if u.page == "Canciones" && len(u.library.Tracks) == 0 && strings.TrimSpace(u.query) == "" {
			if u.button(g, "empty-add", x, 250, min(w, 210), 40, icons.Plus, "Añadir música", coral) {
				u.chooseFolder()
			}
		}
		return
	}
	u.drawNativeLibraryToolbar(g, x, 143, w, false)
	u.table(g, x, 197, w, bottom-197, p)
}

func (u *ui) drawNativeLibraryToolbar(g ctx, x, y, w int, remove bool) {
	l := geom.LibraryToolbarGeometry(w, remove)
	r := l.Play.Add(image.Pt(x, y))
	playLabel := "Reproducir todo"
	if r.Dx() < 171 {
		playLabel = "Reproducir"
	}
	if u.button(g, "playall", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.PlayFilled, playLabel, coral, "Reproducir todo") {
		u.play(0)
	}
	r = l.Shuffle.Add(image.Pt(x, y))
	tone := line
	if u.service.PlayMode().Shuffle {
		tone = active
	}
	label := "Aleatorio"
	if r.Dx() < 90 {
		label = ""
	}
	if u.button(g, "mix", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.Shuffle, label, tone, "Aleatorio") {
		u.control("shuffle", 0)
	}
	r = l.Sort.Add(image.Pt(x, y))
	sortLabel := []string{"Título", "Artista", "Álbum", "Duración"}[max(0, min(3, u.col))]
	if u.usesOriginalOrder() {
		sortLabel = "Original"
	}
	if u.button(g, "order", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.ArrowDownUp, sortLabel, line, "Ordenar por "+sortLabel) {
		u.cycleNativeTrackSort()
	}
	if remove {
		r = l.Remove.Add(image.Pt(x, y))
		label = "Quitar"
		if r.Dx() < 90 {
			label = ""
		}
		if u.button(g, "removefromlist", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), icons.Minus, label, line, "Quitar selección de la playlist") {
			u.removeSelectedFromPlaylist()
		}
	}
}

func (u *ui) drawNativeCollectionDetail(g ctx, x, w, bottom int, p PlaybackState) {
	title, kind, subtitle := u.groupName, "ÁLBUM", ""
	var cover song
	var covers []string
	playlist := u.page == "Lista"
	if playlist {
		kind = "PLAYLIST"
		title = "Lista de reproducción"
		for _, pl := range u.library.Playlists {
			if pl.ID == u.playlistID {
				title = pl.Name
				covers = pl.Covers
				break
			}
		}
	} else {
		if !u.groupAlbum {
			kind = "ARTISTA"
		}
		if len(u.all) > 0 {
			cover = u.groupCover
			if u.groupAlbum {
				subtitle = groupText(u.all[0].AlbumArtist, groupText(u.all[0].Artist, "Artista desconocido"))
			}
		}
	}
	geo := geom.LibraryDetailGeometry(w)
	y := 67
	hero := geo.Hero.Add(image.Pt(x, y))
	tint := u.nativeLibraryTint(cover)
	if playlist && len(covers) > 0 {
		tint = u.nativeLibraryTint(song{CoverID: covers[0]})
	}
	u.drawThemeHero(g, hero, tint)
	a := geo.Art.Add(image.Pt(x, y))
	if playlist {
		u.drawNativePlaylistArt(g, a.Min.X, a.Min.Y, a.Dx(), covers)
	} else {
		rad := radiusXL
		if !u.groupAlbum {
			rad = radiusPill
		}
		if !u.groupAlbum && cover.CoverID == "" {
			box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), rad, blendTheme(panel, coral, 22))
			u.sectionTitle(g, a.Min.X+12, a.Min.Y, a.Dx()-24, a.Dy(), nativeGroupInitials(title))
		} else {
			u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), cover, 256, rad)
		}
	}
	m := geo.Copy.Add(image.Pt(x, y))
	u.text(g, m.Min.X, m.Min.Y, m.Dx(), 25, kind, nativeTextStyle{Size: typeMicro, Bold: true, Color: coral})
	u.text(g, m.Min.X, m.Min.Y+26, m.Dx(), 56, title, nativeTextStyle{Size: typePageTitle, Bold: true, Lines: 2})
	info := fmt.Sprintf("%d canciones", len(u.all))
	if u.query != "" {
		info = fmt.Sprintf("%d de %d canciones", len(u.rows), len(u.all))
	}
	if len(u.rows) > 0 {
		info += " · " + nativeLibraryDuration(u.trackSummary.Seconds)
	}
	if subtitle != "" {
		info = subtitle + " · " + info
	}
	if u.msg != "" {
		info = u.msg
	}
	u.caption(g, m.Min.X, m.Min.Y+83, m.Dx(), 24, info, fg)
	back := geo.Back.Add(image.Pt(x, y))
	if u.button(g, "back-detail", back.Min.X, back.Min.Y, back.Dx(), back.Dy(), icons.ArrowLeft, "Volver", ink{}) {
		if playlist {
			u.navigate("Playlists")
		} else if u.groupAlbum {
			u.navigate("Álbumes")
		} else {
			u.navigate("Artistas")
		}
		return
	}
	nextY := hero.Max.Y + 12
	if len(u.rows) == 0 {
		msg := "Esta colección no tiene canciones visibles."
		if playlist {
			msg = "Añade canciones a esta playlist desde tu biblioteca."
		}
		if u.query != "" {
			msg = "Prueba con otra búsqueda."
		}
		u.emptyState(g, x, nextY, w, "Sin canciones", msg)
		return
	}
	u.drawNativeLibraryToolbar(g, x, nextY, w, playlist)
	u.table(g, x, nextY+54, w, bottom-(nextY+54), p)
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
