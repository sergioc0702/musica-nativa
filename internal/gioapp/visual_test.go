//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"image/color"
	"image/png"
	"musica-nativa/internal/core"
	geom "musica-nativa/internal/gioapp/geometry"
	visualid "musica-nativa/internal/themes/identity"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeVisualFixture(t *testing.T) {
	dir := os.Getenv("MN_GIO_RENDER_DIR")
	if dir == "" {
		t.Skip("set MN_GIO_RENDER_DIR to render the synthetic visual fixture")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, wh := range []image.Point{image.Pt(1600, 900), image.Pt(900, 560)} {
		t.Run(fmt.Sprintf("%dx%d", wh.X, wh.Y), func(t *testing.T) {
			w, err := headless.NewWindow(wh.X, wh.Y)
			if err != nil {
				t.Fatal(err)
			}
			defer w.Release()
			var playback PlaybackState
			var batch LyricsBatchProgress
			svc := core.NewLibraryService(nil, nil)
			u := &ui{bridge: &bridge{service: svc, playbackSource: func() PlaybackState { return playback }, batchSource: func() LyricsBatchProgress { return batch }, jobs: make(chan command, 64), images: make(chan coverKey, 32), stop: make(chan struct{})}, th: material.NewTheme(), libraryLoaded: true, byID: map[string]song{}, buttons: map[string]*widget.Clickable{}, cache: map[coverKey]paint.ImageOp{}, pending: map[coverKey]bool{}, coverTints: map[coverKey]ink{}}
			u.th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(visualid.StandardFaces()))
			u.library.Themes = core.NativeBuiltInThemes()
			custom := duplicateNativeTheme(u.library.Themes[0])
			custom.ID = "preview-aurora-violeta"
			custom.Name = "Violeta de prueba"
			custom.Accent = "#b89cff"
			custom.Background = "#14111c"
			custom.Surface = "#251e32"
			u.library.Themes = append(u.library.Themes, custom)
			u.library.OutputDevices = []AudioDevice{{ID: "synthetic", Name: "Altavoces de prueba", Default: true}}
			u.scanProgress = ScanProgress{Phase: "done", Discovered: 32, Total: 32, Message: "Escaneo sintético finalizado", Issues: []string{"Aviso de ejemplo: archivo de prueba no disponible."}}
			u.library.ActiveTheme = auroraDesktopThemeID
			u.refreshNativeThemePalette()
			u.themeUI.init()
			u.search.SingleLine = true
			u.playlistName.SingleLine = true
			for _, l := range []*widget.List{&u.list, &u.homeList, &u.groupList, &u.playlistList, &u.settingsList, &u.extraList, &u.lyricList} {
				l.Axis = layout.Vertical
			}
			names := []string{"Horizonte", "Luz nocturna", "Lluvia digital", "Ruta al sur", "Órbita", "Ecos de invierno", "Atardecer", "Ciudad abierta"}
			artists := []string{"Colectivo Azul", "Nora Sol", "Proyecto Cobre", "Niebla", "Estudio Norte", "Aural", "Atlas", "Estación Sur"}
			for i := 0; i < 32; i++ {
				id := fmt.Sprintf("p%d", i)
				cover := fmt.Sprintf("art%d", i/3)
				s := song{ID: id, Title: fmt.Sprintf("%s %02d", names[i%8], i+1), Artist: artists[(i/3)%8], Album: names[(i/3)%8], CoverID: cover, DurationSeconds: 210 + i*3, Available: true, Format: "WAV", Year: 2026, SizeBytes: 12 << 20, Favorite: i%4 == 0, ModifiedUnix: int64(i) * 10000, Path: "synthetic:" + id}
				u.library.Tracks = append(u.library.Tracks, s)
				u.byID[id] = s
				if i%3 == 0 {
					for _, size := range []int{64, 96, 256, 320, 640} {
						im := image.NewNRGBA(image.Rect(0, 0, size, size))
						for y := 0; y < size; y++ {
							for x := 0; x < size; x++ {
								c := color.NRGBA{R: uint8((x*170/size + i*29) % 256), G: uint8((y*180/size + i*11) % 256), B: uint8((x*y*100/(size*size) + i*19) % 256), A: 255}
								if (x+y+i*7)%(max(3, size/3)) < size/10 {
									c.R = uint8((int(c.R) + 80) % 256)
								}
								im.SetNRGBA(x, y, c)
							}
						}
						k := coverKey{cover, size}
						u.cache[k] = paint.NewImageOp(im)
						if size == 64 {
							pixel := u.cache[k]
							pixel.Filter = paint.FilterNearest
							u.cache[k] = pixel
						}
						if size == 96 {
							u.coverTints[k] = nativeCoverTint(im)
						}
					}
				}
			}
			for i, name := range []string{"Favoritas del día", "Estudio y concentración", "Paisajes", "Viaje nocturno"} {
				u.library.Playlists = append(u.library.Playlists, Playlist{ID: fmt.Sprint(i), Name: name, TrackCount: 12 + i, Covers: []string{"art0", "art1", "art2", "art3"}})
			}
			u.library.Folders = []string{"C:/Biblioteca de prueba", "D:/Colección local"}
			u.history = ListeningHistory{Recent: []string{"p0", "p3", "p6", "p9"}, Top: []TrackPlays{{TrackID: "p0", Plays: 12}, {TrackID: "p3", Plays: 7}, {TrackID: "p6", Plays: 5}}, LastPlayed: map[string]int64{"p0": time.Now().Unix()}}
			playback.Path = u.library.Tracks[0].Path
			playback.IsPlaying = true
			playback.DurationMs = 210000
			playback.PositionMs = 74000
			playback.EqualizerOn = true
			playback.Equalizer = nativeEQPreset("rock")
			playback.Volume = 72
			playback.OutputReady = true
			svc.SetQueue(nativeTrackIDs(u.library.Tracks), 0)
			u.queueDirty = true
			render := func(name string) {
				var ops op.Ops
				var router input.Router
				clear(u.usedButtons)
				u.draw(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(wh), Now: time.Now()})
				router.Frame(&ops)
				if err := w.Frame(&ops); err != nil {
					t.Fatal(name, err)
				}
				img := image.NewRGBA(image.Rectangle{Max: wh})
				if err := w.Screenshot(img); err != nil {
					t.Fatal(err)
				}
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%dx%d-%s.png", wh.X, wh.Y, name)))
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if err = png.Encode(f, img); err != nil {
					t.Fatal(err)
				}
			}
			for _, page := range []string{"Inicio", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Cola", "Ecualizador", "Ajustes", "Diseños", "Temas", "Carpetas", "Diagnóstico", "Atajos", "Actualizaciones", "Letras"} {
				u.navigate(page)
				if page == "Letras" {
					u.lyricTrackID = "p0"
					u.lyricLoaded = true
					u.lyricData = core.NativeLyricsFrom("manual", "[00:00.000]Texto de prueba para la vista de letras\n[01:10.000]<01:10.000>Brilla <01:12.000>la luz <01:15.000>de esta prueba\n[01:30.000]Segunda muestra de una línea sincronizada\n[01:40.000]Última línea de muestra", false)
					u.lyricEditor.SetText(u.lyricData.Text)
				}
				render(page)
				switch page {
				case "Canciones":
					savedCollapsed, savedRight := u.shell.collapsed, u.shell.rightMode
					u.shell.collapsed = true
					u.shell.rightMode = 1
					u.list.ScrollTo(0)
					render("Canciones-panel-derecho")
					u.shell.collapsed = false
					u.shell.rightMode = -1
					u.list.ScrollTo(0)
					render("Canciones-ancho")
					u.shell.collapsed, u.shell.rightMode = savedCollapsed, savedRight
					for i, tr := range u.rows {
						if tr.Path == playback.Path {
							u.selectRow(i)
							render("Canciones-activa")
							break
						}
					}
					u.selectRow(0)
				case "Actualizaciones":
					nativeUpdateUI.beginCheck()
					nativeUpdateUI.finishCheck(nil, nil)
					render("Actualizaciones-al-dia")
					nativeUpdateUI.beginCheck()
					offer := nativeTestOffer("synthetic", "manifest")
					offer.Exe.Size = 22 << 20
					nativeUpdateUI.finishCheck(&offer, nil)
					render("Actualizaciones-disponible")
					u.updateConfirmVersion = offer.Version
					render("Actualizaciones-confirmar")
					u.updateConfirmVersion = ""
					nativeUpdateUI.Lock()
					nativeUpdateUI.offer = nil
					nativeUpdateUI.phase = ""
					nativeUpdateUI.status = ""
					nativeUpdateUI.busy = false
					nativeUpdateUI.checked = time.Time{}
					nativeUpdateUI.Unlock()
				case "Ajustes":
					bands := geom.SettingsBands(geom.ChromeGeometry(wh.X, wh.Y, u.shell.collapsed, u.shell.rightMode).Content.Dx() - 14)
					libraryBand := 1
					if len(bands) == 6 {
						libraryBand = 2
					}
					u.settingsList.ScrollTo(libraryBand)
					render("Ajustes-biblioteca")
					u.settingsList.ScrollTo(len(bands) - 2)
					render("Ajustes-audio")
				case "Temas":
					u.themeUI.deleteID = custom.ID
					u.themeUI.list.ScrollTo(1)
					render("Temas-confirmar")
					u.themeUI.deleteID = ""
					u.themeUI.list.ScrollTo(0)
				case "Atajos":
					u.extraList.ScrollTo(8)
					render("Atajos-editor")
				case "Carpetas":
					u.folderRemove = u.library.Folders[0]
					u.msg = "Confirma retirar esta carpeta del catálogo."
					render("Carpetas-confirmar")
					u.folderRemove = ""
					u.msg = ""
				}
				if page == "Letras" {
					u.lyricEditing = true
					render("Letras-editor")
					u.lyricEditing = false
					u.beginNativeTiming()
					render("Letras-sincronizar-linea")
					u.timing.word = true
					u.selectNativeTimingRow(1)
					render("Letras-sincronizar-palabra")
					u.timing.exportOpen = true
					render("Letras-exportar")
					u.timing.exportOpen = false
					u.timing.showText = true
					render("Letras-texto-base")
					u.timing.showText = false
					u.timing.open = false
					u.lyricTools.settings = true
					u.lyricTools.loaded = true
					u.lyricTools.online = true
					batch = LyricsBatchProgress{Phase: "complete", Total: 32, Processed: 32, Synced: 18, Kept: 8, Pending: 5, Errors: 1}
					render("Letras-ajustes")
					u.lyricTools.settings = false
				}
				if page == "Inicio" {
					// Regression: a long track title and long album metadata with both sidebar sizes.
					saved := u.library.Tracks[0]
					longer := saved
					longer.Title = "UNA CANCIÓN CON UN TÍTULO MUY EXTENSO"
					longer.Album = "Álbum con un nombre especialmente largo"
					longer.DurationSeconds = 39000
					u.library.Tracks[0] = longer
					u.byID[longer.ID] = longer
					u.queueDirty, u.homeDirty = true, true
					oldCollapsed, oldRight := u.shell.collapsed, u.shell.rightMode
					u.shell.rightMode = 1
					u.shell.collapsed = false
					u.homeList.ScrollTo(0)
					render("Inicio-titulo-largo-expandido")
					u.shell.collapsed = true
					u.homeList.ScrollTo(0)
					render("Inicio-titulo-largo-contraido")
					u.shell.rightMode = -1
					u.homeList.ScrollTo(0)
					render("Inicio-titulo-largo-sin-panel")
					u.shell.collapsed, u.shell.rightMode = oldCollapsed, oldRight
					u.library.Tracks[0] = saved
					u.byID[saved.ID] = saved
					u.queueDirty, u.homeDirty = true, true
					savedTop := u.history.Top
					u.history.Top = []TrackPlays{{TrackID: "p0", Plays: 10}, {TrackID: "p1", Plays: 9}, {TrackID: "p2", Plays: 8}, {TrackID: "p3", Plays: 7}, {TrackID: "p4", Plays: 6}}
					u.homeDirty = true
					u.homeList.ScrollTo(3)
					render("Inicio-ranking")
					u.history.Top = savedTop
					u.homeDirty = true
					render("Inicio-estantes")
					u.homeList.ScrollTo(4)
					render("Inicio-estantes-pulidos")
				}
				if page == "Álbumes" {
					u.openNativeGroup(u.groups[0], true)
					render("Detalle-album")
				}
			}
			u.navigate("Artistas")
			u.openNativeGroup(u.groups[0], false)
			render("Detalle-artista")
			u.playlistID = u.library.Playlists[0].ID
			u.playlistRows = append([]song(nil), u.library.Tracks[:5]...)
			u.navigate("Lista")
			render("Detalle-playlist")
			u.navigate("Playlists")
			u.playlistPendingTrack = "p0"
			render("Playlist-anadir")
			u.playlistPendingTrack = ""
			u.navigate("Inicio")
			for _, i := range []int{floatLyrics, floatQueue, floatEQ} {
				u.shell.toggle(i)
				if i == floatLyrics {
					f := &u.shell.panels[i]
					f.lyricID = "p0"
					f.lyricLoaded = true
					f.lyrics = u.lyricData
				}
				render(fmt.Sprintf("flotante-%d", i))
				// Also render each window alone without another panel obscuring it.
				oldOpen := [3]bool{}
				for j := range u.shell.panels {
					oldOpen[j] = u.shell.panels[j].open
					u.shell.panels[j].open = (j == i)
				}
				if i == floatLyrics {
					f := &u.shell.panels[i]
					f.lyrics = core.NativeLyricsFrom("manual", "[00:00.000]Una frase de prueba para la interfaz\n[01:10.000]Esta línea de prueba tiene muchas palabras y debe ajustarse a varias líneas sin perder el texto ni recortar el contenido visible.\n[01:30.000]Última línea sintética", false)
				}
				render(fmt.Sprintf("flotante-individual-%d", i))
				for j := range u.shell.panels {
					u.shell.panels[j].open = oldOpen[j]
				}
			}
			u.shell.panels[floatEQ].open = false
			u.shell.panels[floatQueue].open = false
			u.shell.panels[floatLyrics].open = false
			// Exercise adaptive rows at wide and compact window sizes.
			var savedRelated [4]song
			for i := range savedRelated {
				savedRelated[i] = u.library.Tracks[3+i]
				u.library.Tracks[3+i].Artist = u.library.Tracks[0].Artist
				u.byID[savedRelated[i].ID] = u.library.Tracks[3+i]
			}
			u.related = nativeRelatedCache{}
			u.queueDirty = true
			u.homeDirty = true
			u.shell.rightMode = 1
			u.navigate("Inicio")
			render("Panel-relacionadas-adaptable")
			for i, tr := range savedRelated {
				u.library.Tracks[3+i] = tr
				u.byID[tr.ID] = tr
			}
			u.related = nativeRelatedCache{}
			u.queueDirty = true
			u.homeDirty = true

			u.shell.collapsed = true
			u.shell.rightMode = -1
			render("compacto")
			u.shell.collapsed = false
			u.shell.rightMode = 1
			u.library.ActiveTheme = "aurora"
			u.refreshNativeThemePalette()
			playback.IsPlaying = false
			u.search.SetText("Horizonte")
			u.navigate("Canciones")
			render("bloque1-aurora-busqueda")
			u.search.SetText("")
			playback.Path = ""
			u.navigate("Inicio")
			render("bloque1-en-espera")
			oldIDs, oldAt := svc.NativeQueueSnapshot()
			svc.SetQueue(nil, 0)
			u.queueDirty = true
			playback.IsPlaying = false
			u.library.ActiveTheme = auroraDesktopThemeID
			u.refreshNativeThemePalette()
			u.navigate("Canciones")
			render("Panel-seleccionada-cola-vacia")
			svc.SetQueue(oldIDs, oldAt)
			u.queueDirty = true
			u.navigate("Inicio")
			playback.Path = u.library.Tracks[0].Path
			playback.IsPlaying = true
			u.library.ActiveTheme = auroraDesktopThemeID
			u.refreshNativeThemePalette()
			u.openNativeTheme(duplicateNativeTheme(core.NativeAuroraTheme()))
			render("Editar-tema")
			u.themeUI.editorList.ScrollTo(2)
			render("Editar-tema-colores")
			u.themeUI.editorList.ScrollTo(3)
			render("Editar-tema-fondo")
			if os.Getenv("MN_GIO_RENDER_VAPORWAVE") == "1" {
				u.library.ActiveTheme = core.NativeVaporwaveDefaultID
				u.refreshNativeThemePalette()
				u.shell.rightMode = 0
				u.windowActive = true
				playback.Path = u.library.Tracks[0].Path
				playback.IsPlaying = true
				saved := u.library.Tracks[0]
				longTitle := saved
				longTitle.Title = "$UELTA GATITA $UELTA"
				u.library.Tracks[0] = longTitle
				u.byID[saved.ID] = longTitle
				u.homeDirty = true
				u.queueDirty = true
				for _, page := range []string{"Inicio", "Escena", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Ajustes", "Diseños", "Temas", "Cola", "Ecualizador"} {
					u.navigate(page)
					render("Vaporwave-" + page)
				}
				u.navigate("Escena")
				playback.IsPlaying = false
				render("Vaporwave-pausa")
				for _, th := range core.NativeBuiltInThemes() {
					if nativeUsesVaporwave(th) {
						u.library.ActiveTheme = th.ID
						u.refreshNativeThemePalette()
						u.navigate("Inicio")
						render(th.ID)
					}
				}
				u.library.Tracks[0] = saved
				u.byID[saved.ID] = saved
				u.homeDirty = true
				u.queueDirty = true
				u.library.ActiveTheme = auroraDesktopThemeID
				u.refreshNativeThemePalette()
				u.windowActive = false
			}
			if os.Getenv("MN_GIO_RENDER_MIXTAPE") == "1" {
				u.library.ActiveTheme = core.NativeMixtapeDefaultID
				u.refreshNativeThemePalette()
				u.shell.rightMode = 0
				u.windowActive = true
				playback.Path = u.library.Tracks[0].Path
				playback.IsPlaying = true
				saved := u.library.Tracks[0]
				longTitle := saved
				longTitle.Title = "$UELTA GATITA $UELTA"
				u.library.Tracks[0] = longTitle
				u.byID[saved.ID] = longTitle
				u.homeDirty = true
				u.queueDirty = true
				for _, page := range []string{"Inicio", "Escena", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Ajustes", "Diseños", "Temas", "Cola", "Ecualizador"} {
					u.navigate(page)
					render("Mixtape-" + page)
				}
				u.navigate("Escena")
				playback.IsPlaying = false
				render("Mixtape-pausa")
				for _, th := range core.NativeBuiltInThemes() {
					if nativeUsesMixtape(th) {
						u.library.ActiveTheme = th.ID
						u.refreshNativeThemePalette()
						u.navigate("Inicio")
						render(th.ID)
					}
				}
				u.library.Tracks[0] = saved
				u.byID[saved.ID] = saved
				u.homeDirty = true
				u.queueDirty = true
				u.library.ActiveTheme = auroraDesktopThemeID
				u.refreshNativeThemePalette()
				u.windowActive = false
			}
			if os.Getenv("MN_GIO_RENDER_TERMINAL") == "1" {
				u.library.ActiveTheme = core.NativeTerminalDefaultID
				u.refreshNativeThemePalette()
				u.shell.rightMode = 0
				u.windowActive = true
				playback.Path = u.library.Tracks[0].Path
				playback.IsPlaying = true
				saved := u.library.Tracks[0]
				longTitle := saved
				longTitle.Title = "$UELTA GATITA $UELTA"
				u.library.Tracks[0] = longTitle
				u.byID[saved.ID] = longTitle
				u.homeDirty = true
				u.queueDirty = true
				for _, page := range []string{"Inicio", "Escena", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Ajustes", "Diseños", "Temas", "Cola", "Ecualizador"} {
					u.navigate(page)
					render("Terminal-" + page)
				}
				u.navigate("Escena")
				playback.IsPlaying = false
				render("Terminal-pausa")
				for _, th := range core.NativeBuiltInThemes() {
					if nativeUsesTerminal(th) {
						u.library.ActiveTheme = th.ID
						u.refreshNativeThemePalette()
						u.navigate("Inicio")
						render(th.ID)
					}
				}
				u.library.Tracks[0] = saved
				u.byID[saved.ID] = saved
				u.homeDirty = true
				u.queueDirty = true
				u.library.ActiveTheme = auroraDesktopThemeID
				u.refreshNativeThemePalette()
				u.windowActive = false
			}
			if os.Getenv("MN_GIO_RENDER_BRUTALISTA") == "1" {
				u.library.ActiveTheme = core.NativeBrutalistaDefaultID
				u.refreshNativeThemePalette()
				u.homeDirty = true
				u.shell.rightMode = 0
				u.windowActive = true
				for _, page := range []string{"Inicio", "Escena", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Ajustes", "Diseños", "Temas", "Cola", "Ecualizador"} {
					u.navigate(page)
					render("Brutalista-" + page)
				}
				u.navigate("Escena")
				playback.IsPlaying = false
				render("Brutalista-escena-pausa")
				saved := u.library.Tracks[0]
				longTitle := saved
				longTitle.Title = "$UELTA GATITA $UELTA"
				u.library.Tracks[0] = longTitle
				u.byID[longTitle.ID] = longTitle
				u.queueDirty, u.homeDirty = true, true
				u.shell.collapsed = false
				u.shell.rightMode = 1
				u.navigate("Inicio")
				u.homeList.ScrollTo(0)
				render("Brutalista-titulo-largo")
				u.navigate("Escena")
				render("Brutalista-escena-titulo-largo")
				u.library.Tracks[0] = saved
				u.byID[saved.ID] = saved
				u.queueDirty, u.homeDirty = true, true
				u.shell.rightMode = 0
				playback.IsPlaying = true
				for _, th := range core.NativeBuiltInThemes() {
					if nativeUsesBrutalista(th) && th.ID != core.NativeBrutalistaDefaultID {
						u.library.ActiveTheme = th.ID
						u.refreshNativeThemePalette()
						u.navigate("Inicio")
						render(th.ID)
					}
				}
				u.library.ActiveTheme = auroraDesktopThemeID
				u.refreshNativeThemePalette()
				u.windowActive = false
			}
			u.library.Tracks = nil
			u.library.Folders = nil
			u.byID = map[string]song{}
			svc.SetQueue(nil, 0)
			u.queueDirty = true
			u.homeDirty = true
			playback.Path = ""
			playback.IsPlaying = false
			u.navigate("Canciones")
			render("Biblioteca-vacia")
			u.navigate("Carpetas")
			render("Carpetas-vacias")
		})
	}
}
