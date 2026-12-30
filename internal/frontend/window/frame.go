package window

import (
	"fmt"
	"image"

	"gioui.org/op/paint"

	"musica-nativa/internal/frontend/appearance"
	geom "musica-nativa/internal/frontend/geometry"
	libraryview "musica-nativa/internal/frontend/library"
	lyricsview "musica-nativa/internal/frontend/lyrics"
	playerview "musica-nativa/internal/frontend/player"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/settings"
	mixtapegio "musica-nativa/internal/frontend/themes/mixtape"
	"musica-nativa/internal/frontend/ui"
)

func draw(u *ui.State, g ui.Context) ui.PlaybackState {
	W, H := int(g.Metric.PxToDp(g.Constraints.Max.X)), int(g.Metric.PxToDp(g.Constraints.Max.Y))
	if !u.LibraryLoaded {
		paint.Fill(g.Ops, ui.Background)
		scenes.DrawBackground(u, g, 0, 0, W, H)
		if u.Message == "" {
			u.SectionTitle(g, 32, 40, W-64, 50, "Abriendo biblioteca…")
		} else {
			u.SectionTitle(g, 32, 40, W-64, 50, "No se pudo abrir la biblioteca")
			u.Text(g, 32, 100, W-64, H-132, u.Message, ui.TextStyle{Size: ui.TypeBody, Color: ui.Foreground, Lines: 8, Top: true})
		}
		return ui.PlaybackState{}
	}
	if u.VaporwaveChrome {
		return drawVaporwaveShell(u, g, W, H)
	}
	if u.TerminalChrome {
		return drawTerminalFicha(u, g, W, H)
	}
	chrome := geom.ChromeGeometry(W, H, u.Shell.Collapsed, u.Shell.RightMode)
	if u.MixtapeChrome {
		chrome = mixtapegio.ChromeGeometry(W, H, u.Shell.Collapsed, u.Shell.RightMode)
	}
	paint.Fill(g.Ops, ui.Background)
	scenes.DrawBackground(u, g, chrome.LeftWidth, 0, W-chrome.LeftWidth-chrome.RightWidth, H)

	p, cur := nativePlaybackSnapshot(u)
	drawNativeSidebar(u, g, chrome.Sidebar, W)
	drawNativeHeader(u, g, chrome.Header, chrome.RightWidth > 0)
	drawMainPanels(u, g, chrome.Content, chrome.NowPlaying, p, cur)
	drawPlayerLayers(u, g, chrome.Player, p, cur)
	return p
}

// Content and details share the theme's clipping region. Floating panels and
// the bottom bar are drawn later in window coordinates.
func drawMainPanels(u *ui.State, g ui.Context, content, detail image.Rectangle, p ui.PlaybackState, cur ui.Song) {
	drawNativeContent(u, g, content.Min.X, content.Dx(), content.Max.Y, p, cur)
	if detail.Empty() {
		u.NowPlayingMenuTrack = ""
		return
	}
	playerview.DrawNowPlaying(u, g, detail, p, cur)
}

func drawPlayerLayers(u *ui.State, g ui.Context, player image.Rectangle, p ui.PlaybackState, cur ui.Song) {
	playerview.DrawFloating(u, g, player.Dx(), player.Min.Y, p, cur)
	playerview.DrawBar(u, g, player.Dx(), player.Min.Y, p, cur)
}

// Refresh only when queue/current-track state changes; components use the same snapshot.
func nativePlaybackSnapshot(u *ui.State) (ui.PlaybackState, ui.Song) {
	p := u.PlaybackState()
	changed := u.Changed.Swap(false)
	if u.QueueDirty || u.LastPath != p.Path || changed {
		if ids, rebuild := u.Service.QueueSnapshotChanged(u.QueueIDs, u.QueueDirty); rebuild {
			old := u.Queue
			u.QueueIDs = ids
			u.Queue = make([]ui.Song, 0, len(ids))
			for _, id := range ids {
				if t, ok := u.ByID[id]; ok {
					u.Queue = append(u.Queue, t)
				}
			}
			u.CurrentPath = "" // queued metadata may have changed
			u.CurrentTrack = ui.Song{}
			if u.Page == "Cola" && (u.QueueDirty || !sameOrder(old, u.Queue)) {
				selected := u.Selected
				u.All = u.Queue
				u.Filter()
				u.SelectRow(selected)
			}
		}
		u.LastPath = p.Path
		u.QueueDirty = false
	}
	if u.CurrentPath != p.Path {
		u.CurrentPath = p.Path
		u.CurrentTrack = ui.Song{}
		u.CurrentQueueIndex = -1
		if p.Path != "" {
			for i, t := range u.Queue {
				if t.Path == p.Path {
					u.CurrentTrack = t
					u.CurrentQueueIndex = i
					break
				}
			}
			if u.CurrentTrack.ID == "" {
				for _, t := range u.Library.Tracks {
					if t.Path == p.Path {
						u.CurrentTrack = t
						break
					}
				}
			}
		}
	}
	cur := u.CurrentTrack

	if cur.ID == "" && u.Page == "Letras" {
		cur = u.ByID[u.Lyrics.TrackID]
	}
	if cur.ID == "" && len(u.Rows) > 0 {
		cur = u.Rows[min(u.Selected, len(u.Rows)-1)]
	}
	return p, cur
}

func drawNativeContent(u *ui.State, g ui.Context, x, cw, bottom int, p ui.PlaybackState, cur ui.Song) {
	if u.VaporwaveChrome && u.Page == "Escena" {
		scenes.DrawVaporwaveScene(u, g, x, 66, cw, bottom-76, p, cur)
		return
	}
	if u.MixtapeChrome && u.Page == "Escena" {
		scenes.DrawMixtapeScene(u, g, x, 66, cw, bottom-76, p, cur)
		return
	}
	if u.TerminalChrome && u.Page == "Escena" {
		scenes.DrawTerminalScene(u, g, x, 66, cw, bottom-76, p, cur)
		return
	}
	if u.BrutalistaChrome && u.Page == "Escena" {
		libraryview.LibraryHeading(u, g, x, cw, "Modo escena", "Reproductor de gran formato · señal decorativa", nil)
		scenes.DrawBrutalistaScene(u, g, x, 143, cw, bottom-153, p, cur)
		return
	}
	if libraryview.DrawPage(u, g, x, cw, bottom, p, cur) {
		return
	}
	info := ""
	title := u.Page
	switch u.Page {
	case "Ajustes":
		info = "Biblioteca, audio y apariencia"
	case "Actualizaciones":
		info = "Actualiza Gio sin salir de la aplicación"
	case "Ecualizador":
		info = "Ajusta tu sonido · 10 bandas"
	case "Letras":
		info = "Letras locales y sincronización"
		switch {
		case u.Lyrics.Tools.Settings:
			title = "Ajustes de letras"
			info = "Preferencias y búsquedas por lotes"
		case u.Lyrics.Timing.Open:
			title = "Sincronizar letras"
			info = "Edición precisa de marcas de tiempo"
		case u.Lyrics.Editing:
			title = "Editor de letras"
			info = "Texto local y archivos LRC"
		}
	case "Diseños":
		title = "Tema"
		info = fmt.Sprintf("%d diseños disponibles · la paleta se elige por separado", len(appearance.DesignChoices(u.Library.Themes)))
	case "Temas":
		title = "Paleta de colores"
		id := u.ActiveTheme().Design
		info = fmt.Sprintf("%s · %d paletas disponibles", ui.DesignName(id), len(appearance.PalettesForDesign(u.Library.Themes, id)))
	case "Editar tema":
		title = "Editar paleta"
		info = "Personaliza los colores y el fondo del diseño"
	case "Carpetas":
		info = fmt.Sprintf("%d carpetas de música", len(u.Library.Folders))
	case "Diagnóstico":
		info = "Estado de la biblioteca y del audio"
	case "Atajos":
		info = "Controla Música Nativa desde el teclado"
	case "Cola":
		info = fmt.Sprintf("%d canciones", len(u.Rows))
	}
	libraryview.LibraryHeading(u, g, x, cw, title, info, nil)
	switch u.Page {
	case "Letras":
		lyricsview.LyricsPanel(u, g, x, 143, cw, bottom-143, p)
	case "Carpetas":
		settings.FolderPanel(u, g, x, 143, cw, bottom-143)
	case "Ecualizador":
		playerview.EqualizerPanel(u, g, x, 143, cw, bottom-143, p)
	case "Diagnóstico":
		settings.DiagnosticPanel(u, g, x, 143, cw, bottom-143, p)
	case "Atajos":
		settings.ShortcutsPanel(u, g, x, 143, cw, bottom-143)
	case "Cola":
		playerview.QueuePanel(u, g, x, 143, cw, bottom-143, p)
	case "Diseños":
		appearance.DesignPanel(u, g, x, 143, cw, bottom-143)
	case "Temas":
		appearance.ThemeListPanel(u, g, x, 143, cw, bottom-143)
	case "Editar tema":
		appearance.ThemeEditorPanel(u, g, x, 143, cw, bottom-143)
	case "Ajustes":
		settings.SettingsPanel(u, g, x, 143, cw, bottom-143, p)
	case "Actualizaciones":
		settings.UpdatePanel(u, g, x, 143, cw, bottom-143)
	}
}

func sameOrder(a, b []ui.Song) bool {
	if len(a) != len(b) {
		return false
	}
	for i, t := range a {
		if t.ID != b[i].ID {
			return false
		}
	}
	return true
}
