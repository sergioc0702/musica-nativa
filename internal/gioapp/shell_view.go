//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/op/paint"
	geom "musica-nativa/internal/gioapp/geometry"
	mixtapegio "musica-nativa/internal/themes/mixtape/gio"
)

func (u *ui) draw(g ctx) PlaybackState {
	W, H := int(g.Metric.PxToDp(g.Constraints.Max.X)), int(g.Metric.PxToDp(g.Constraints.Max.Y))
	if u.vaporwaveChrome {
		return u.drawVaporwaveShell(g, W, H)
	}
	if u.terminalChrome {
		return u.drawTerminalFicha(g, W, H)
	}
	chrome := geom.ChromeGeometry(W, H, u.shell.collapsed, u.shell.rightMode)
	if u.mixtapeChrome {
		chrome = mixtapegio.ChromeGeometry(W, H, u.shell.collapsed, u.shell.rightMode)
	}
	paint.Fill(g.Ops, bg)
	u.drawNativeThemeBackground(g, chrome.LeftWidth, 0, W-chrome.LeftWidth-chrome.RightWidth, H)
	if !u.libraryLoaded {
		u.sectionTitle(g, chrome.Content.Min.X, 40, chrome.Content.Dx(), 50, "Abriendo biblioteca…")
		return PlaybackState{}
	}
	p, cur := u.nativePlaybackSnapshot()
	u.drawNativeSidebar(g, chrome.Sidebar, W)
	u.drawNativeHeader(g, chrome.Header, chrome.RightWidth > 0)
	u.drawNativeContent(g, chrome.Content.Min.X, chrome.Content.Dx(), chrome.Player.Min.Y, p, cur)
	if !chrome.NowPlaying.Empty() {
		u.drawNativeNowPlaying(g, chrome.NowPlaying, p, cur)
	} else {
		u.nowPlayingMenuTrack = ""
	}
	u.drawFloating(g, W, chrome.Player.Min.Y, p, cur)
	u.drawPlayerBar(g, W, chrome.Player.Min.Y, p, cur)
	return p
}

// Refresh only when queue/current-track state changes; components use the same snapshot.
func (u *ui) nativePlaybackSnapshot() (PlaybackState, song) {
	p := u.playbackState()
	changed := u.changed.Swap(false)
	if u.queueDirty || u.lastPath != p.Path || changed {
		if ids, rebuild := u.service.NativeQueueSnapshotChanged(u.queueIDs, u.queueDirty); rebuild {
			old := u.queue
			u.queueIDs = ids
			u.queue = make([]song, 0, len(ids))
			for _, id := range ids {
				if t, ok := u.byID[id]; ok {
					u.queue = append(u.queue, t)
				}
			}
			u.currentPath = "" // queued metadata may have changed
			u.currentTrack = song{}
			if u.page == "Cola" && (u.queueDirty || !sameOrder(old, u.queue)) {
				selected := u.selected
				u.all = u.queue
				u.filter()
				u.selectRow(selected)
			}
		}
		u.lastPath = p.Path
		u.queueDirty = false
	}
	if u.currentPath != p.Path {
		u.currentPath = p.Path
		u.currentTrack = song{}
		u.currentQueueIndex = -1
		if p.Path != "" {
			for i, t := range u.queue {
				if t.Path == p.Path {
					u.currentTrack = t
					u.currentQueueIndex = i
					break
				}
			}
			if u.currentTrack.ID == "" {
				for _, t := range u.library.Tracks {
					if t.Path == p.Path {
						u.currentTrack = t
						break
					}
				}
			}
		}
	}
	cur := u.currentTrack

	if cur.ID == "" && u.page == "Letras" {
		cur = u.byID[u.lyricTrackID]
	}
	if cur.ID == "" && len(u.rows) > 0 {
		cur = u.rows[min(u.selected, len(u.rows)-1)]
	}
	return p, cur
}

func (u *ui) drawNativeContent(g ctx, x, cw, bottom int, p PlaybackState, cur song) {
	if u.vaporwaveChrome && u.page == "Escena" {
		u.drawVaporwaveScene(g, x, 66, cw, bottom-76, p, cur)
		return
	}
	if u.mixtapeChrome && u.page == "Escena" {
		u.drawMixtapeScene(g, x, 66, cw, bottom-76, p, cur)
		return
	}
	if u.terminalChrome && u.page == "Escena" {
		u.drawTerminalScene(g, x, 66, cw, bottom-76, p, cur)
		return
	}
	if u.brutalistaChrome && u.page == "Escena" {
		u.libraryHeading(g, x, cw, "Modo escena", "Reproductor de gran formato · señal decorativa", nil)
		u.drawBrutalistaScene(g, x, 143, cw, bottom-153, p, cur)
		return
	}
	if u.drawNativeLibraryPage(g, x, cw, bottom, p, cur) {
		return
	}
	info := ""
	title := u.page
	switch u.page {
	case "Ajustes":
		info = "Biblioteca, audio y apariencia"
	case "Actualizaciones":
		info = "Actualiza Gio sin salir de la aplicación"
	case "Ecualizador":
		info = "Ajusta tu sonido · 10 bandas"
	case "Letras":
		info = "Letras locales y sincronización"
		switch {
		case u.lyricTools.settings:
			title = "Ajustes de letras"
			info = "Preferencias y búsquedas por lotes"
		case u.timing.open:
			title = "Sincronizar letras"
			info = "Edición precisa de marcas de tiempo"
		case u.lyricEditing:
			title = "Editor de letras"
			info = "Texto local y archivos LRC"
		}
	case "Diseños":
		title = "Tema"
		info = fmt.Sprintf("%d diseños disponibles · la paleta se elige por separado", len(nativeDesignChoices(u.library.Themes)))
	case "Temas":
		title = "Paleta de colores"
		id := u.activeNativeTheme().Design
		info = fmt.Sprintf("%s · %d paletas disponibles", nativeDesignName(id), len(nativePalettesForDesign(u.library.Themes, id)))
	case "Editar tema":
		title = "Editar paleta"
		info = "Personaliza los colores y el fondo del diseño"
	case "Carpetas":
		info = fmt.Sprintf("%d carpetas de música", len(u.library.Folders))
	case "Diagnóstico":
		info = "Estado de la biblioteca y del audio"
	case "Atajos":
		info = "Controla Música Nativa desde el teclado"
	case "Cola":
		info = fmt.Sprintf("%d canciones", len(u.rows))
	}
	u.libraryHeading(g, x, cw, title, info, nil)
	switch u.page {
	case "Letras":
		u.lyricsPanel(g, x, 143, cw, bottom-143, p)
	case "Carpetas":
		u.folderPanel(g, x, 143, cw, bottom-143)
	case "Ecualizador":
		u.equalizerPanel(g, x, 143, cw, bottom-143, p)
	case "Diagnóstico":
		u.diagnosticPanel(g, x, 143, cw, bottom-143, p)
	case "Atajos":
		u.shortcutsPanel(g, x, 143, cw, bottom-143)
	case "Cola":
		u.queuePanel(g, x, 143, cw, bottom-143, p)
	case "Diseños":
		u.nativeDesignPanel(g, x, 143, cw, bottom-143)
	case "Temas":
		u.themeListPanel(g, x, 143, cw, bottom-143)
	case "Editar tema":
		u.themeEditorPanel(g, x, 143, cw, bottom-143)
	case "Ajustes":
		u.settingsPanel(g, x, 143, cw, bottom-143, p)
	case "Actualizaciones":
		u.nativeUpdatePanel(g, x, 143, cw, bottom-143)
	}
}
func sameOrder(a, b []song) bool {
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
