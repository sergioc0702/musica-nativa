package window

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"musica-nativa/internal/domain/lyrics"
	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/domain/themes/mixtape"
	"musica-nativa/internal/domain/themes/standard"
	"musica-nativa/internal/domain/themes/terminal"
	"musica-nativa/internal/domain/themes/vaporwave"
	"musica-nativa/internal/frontend/appearance"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	lyricsview "musica-nativa/internal/frontend/lyrics"
	"musica-nativa/internal/frontend/ui"
	"musica-nativa/internal/frontend/updates"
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
			var playback ui.PlaybackState
			var batch ui.LyricsBatchProgress
			now := time.Date(2026, time.December, 28, 20, 0, 0, 0, time.Local)
			u, svc := newVisualUI(now, &playback, &batch)
			render := func(name string) {
				var ops op.Ops
				var router input.Router
				clear(u.UsedButtons)
				draw(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(wh), Now: now})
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
				u.Navigate(page)
				if page == "Letras" {
					u.Lyrics.TrackID = "p0"
					u.Lyrics.Loaded = true
					u.Lyrics.Data = lyrics.From("manual", "[00:00.000]Texto de prueba para la vista de letras\n[01:10.000]<01:10.000>Brilla <01:12.000>la luz <01:15.000>de esta prueba\n[01:30.000]Segunda muestra de una línea sincronizada\n[01:40.000]Última línea de muestra", false)
					u.Lyrics.Editor.SetText(u.Lyrics.Data.Text)
				}
				render(page)
				switch page {
				case "Canciones":
					savedCollapsed, savedRight := u.Shell.Collapsed, u.Shell.RightMode
					u.Shell.Collapsed = true
					u.Shell.RightMode = 1
					u.List.ScrollTo(0)
					render("Canciones-panel-derecho")
					u.Shell.Collapsed = false
					u.Shell.RightMode = -1
					u.List.ScrollTo(0)
					render("Canciones-ancho")
					u.Shell.Collapsed, u.Shell.RightMode = savedCollapsed, savedRight
					for i, tr := range u.Rows {
						if tr.Path == playback.Path {
							u.SelectRow(i)
							render("Canciones-activa")
							break
						}
					}
					u.SelectRow(0)
				case "Actualizaciones":
					u.UpdateState.BeginCheck()
					u.UpdateState.FinishCheck(nil, nil, now)
					render("Actualizaciones-al-dia")
					offer := nativeTestOffer("synthetic", "manifest")
					offer.Exe.Size = 22 << 20
					u.UpdateState.BeginCheck()
					u.UpdateState.FinishCheck(&offer, nil, now)
					render("Actualizaciones-disponible")
					u.UpdateConfirmVersion = offer.Version
					render("Actualizaciones-confirmar")
					u.UpdateConfirmVersion = ""
					u.UpdateState = updates.Session{}
				case "Ajustes":
					bands := geom.SettingsBands(geom.ChromeGeometry(wh.X, wh.Y, u.Shell.Collapsed, u.Shell.RightMode).Content.Dx() - 14)
					libraryBand := 1
					if len(bands) == 6 {
						libraryBand = 2
					}
					u.SettingsList.ScrollTo(libraryBand)
					render("Ajustes-biblioteca")
					u.SettingsList.ScrollTo(len(bands) - 2)
					render("Ajustes-audio")
				case "Temas":
					u.ThemeUI.DeleteID = visualCustomThemeID
					u.ThemeUI.List.ScrollTo(1)
					render("Temas-confirmar")
					u.ThemeUI.DeleteID = ""
					u.ThemeUI.List.ScrollTo(0)
				case "Atajos":
					u.ExtraList.ScrollTo(8)
					render("Atajos-editor")
				case "Carpetas":
					u.FolderRemove = u.Library.Folders[0]
					u.Message = "Confirma retirar esta carpeta del catálogo."
					render("Carpetas-confirmar")
					u.FolderRemove = ""
					u.Message = ""
				}
				if page == "Letras" {
					u.Lyrics.Editing = true
					render("Letras-editor")
					u.Lyrics.Editing = false
					lyricsview.BeginTiming(u)
					render("Letras-sincronizar-linea")
					u.Lyrics.Timing.Word = true
					lyricsview.SelectTimingRow(u, 1)
					render("Letras-sincronizar-palabra")
					u.Lyrics.Timing.ExportOpen = true
					render("Letras-exportar")
					u.Lyrics.Timing.ExportOpen = false
					u.Lyrics.Timing.ShowText = true
					render("Letras-texto-base")
					u.Lyrics.Timing.ShowText = false
					u.Lyrics.Timing.Open = false
					u.Lyrics.Tools.Settings = true
					u.Lyrics.Tools.Loaded = true
					u.Lyrics.Tools.Online = true
					batch = ui.LyricsBatchProgress{Phase: "complete", Total: 32, Processed: 32, Synced: 18, Kept: 8, Pending: 5, Errors: 1}
					render("Letras-ajustes")
					u.Lyrics.Tools.Settings = false
				}
				if page == "Inicio" {
					// Regression: a long track title and long album metadata with both sidebar sizes.
					saved := u.Library.Tracks[0]
					longer := saved
					longer.Title = "UNA CANCIÓN CON UN TÍTULO MUY EXTENSO"
					longer.Album = "Álbum con un nombre especialmente largo"
					longer.DurationSeconds = 39000
					u.Library.Tracks[0] = longer
					u.ByID[longer.ID] = longer
					u.QueueDirty, u.Home.Dirty = true, true
					oldCollapsed, oldRight := u.Shell.Collapsed, u.Shell.RightMode
					u.Shell.RightMode = 1
					u.Shell.Collapsed = false
					u.Home.List.ScrollTo(0)
					render("Inicio-titulo-largo-expandido")
					u.Shell.Collapsed = true
					u.Home.List.ScrollTo(0)
					render("Inicio-titulo-largo-contraido")
					u.Shell.RightMode = -1
					u.Home.List.ScrollTo(0)
					render("Inicio-titulo-largo-sin-panel")
					u.Shell.Collapsed, u.Shell.RightMode = oldCollapsed, oldRight
					u.Library.Tracks[0] = saved
					u.ByID[saved.ID] = saved
					u.QueueDirty, u.Home.Dirty = true, true
					savedTop := u.Home.History.Top
					u.Home.History.Top = []ui.TrackPlays{{TrackID: "p0", Plays: 10}, {TrackID: "p1", Plays: 9}, {TrackID: "p2", Plays: 8}, {TrackID: "p3", Plays: 7}, {TrackID: "p4", Plays: 6}}
					u.Home.Dirty = true
					u.Home.List.ScrollTo(3)
					render("Inicio-ranking")
					u.Home.History.Top = savedTop
					u.Home.Dirty = true
					render("Inicio-estantes")
					u.Home.List.ScrollTo(4)
					render("Inicio-estantes-pulidos")
				}
				if page == "Álbumes" {
					commands.OpenGroup(u, u.Groups[0], true)
					render("Detalle-album")
				}
			}
			u.Navigate("Artistas")
			commands.OpenGroup(u, u.Groups[0], false)
			render("Detalle-artista")
			u.Playlists.ID = u.Library.Playlists[0].ID
			u.Playlists.Rows = append([]ui.Song(nil), u.Library.Tracks[:5]...)
			u.Navigate("Lista")
			render("Detalle-playlist")
			u.Navigate("Playlists")
			u.Playlists.PendingTrack = "p0"
			render("Playlist-anadir")
			u.Playlists.PendingTrack = ""
			u.Navigate("Inicio")
			for _, i := range []int{ui.FloatLyrics, ui.FloatQueue, ui.FloatEQ} {
				u.Shell.Toggle(i)
				if i == ui.FloatLyrics {
					f := &u.Shell.Panels[i]
					f.LyricID = "p0"
					f.LyricLoaded = true
					f.Lyrics = u.Lyrics.Data
				}
				render(fmt.Sprintf("flotante-%d", i))
				// Also render each window alone without another panel obscuring it.
				oldOpen := [3]bool{}
				for j := range u.Shell.Panels {
					oldOpen[j] = u.Shell.Panels[j].Open
					u.Shell.Panels[j].Open = (j == i)
				}
				if i == ui.FloatLyrics {
					f := &u.Shell.Panels[i]
					f.Lyrics = lyrics.From("manual", "[00:00.000]Una frase de prueba para la interfaz\n[01:10.000]Esta línea de prueba tiene muchas palabras y debe ajustarse a varias líneas sin perder el texto ni recortar el contenido visible.\n[01:30.000]Última línea sintética", false)
				}
				render(fmt.Sprintf("flotante-individual-%d", i))
				for j := range u.Shell.Panels {
					u.Shell.Panels[j].Open = oldOpen[j]
				}
			}
			u.Shell.Panels[ui.FloatEQ].Open = false
			u.Shell.Panels[ui.FloatQueue].Open = false
			u.Shell.Panels[ui.FloatLyrics].Open = false
			// Exercise adaptive rows at wide and compact window sizes.
			var savedRelated [4]ui.Song
			for i := range savedRelated {
				savedRelated[i] = u.Library.Tracks[3+i]
				u.Library.Tracks[3+i].Artist = u.Library.Tracks[0].Artist
				u.ByID[savedRelated[i].ID] = u.Library.Tracks[3+i]
			}
			u.Related = ui.RelatedCache{}
			u.QueueDirty = true
			u.Home.Dirty = true
			u.Shell.RightMode = 1
			u.Navigate("Inicio")
			render("Panel-relacionadas-adaptable")
			for i, tr := range savedRelated {
				u.Library.Tracks[3+i] = tr
				u.ByID[tr.ID] = tr
			}
			u.Related = ui.RelatedCache{}
			u.QueueDirty = true
			u.Home.Dirty = true

			u.Shell.Collapsed = true
			u.Shell.RightMode = -1
			render("compacto")
			u.Shell.Collapsed = false
			u.Shell.RightMode = 1
			u.Library.ActiveTheme = "aurora"
			u.RefreshThemePalette()
			playback.IsPlaying = false
			u.Search.SetText("Horizonte")
			u.Navigate("Canciones")
			render("bloque1-aurora-busqueda")
			u.Search.SetText("")
			playback.Path = ""
			u.Navigate("Inicio")
			render("bloque1-en-espera")
			oldIDs, oldAt := svc.QueueSnapshot()
			svc.SetQueue(nil, 0)
			u.QueueDirty = true
			playback.IsPlaying = false
			u.Library.ActiveTheme = ui.AuroraDesktopThemeID
			u.RefreshThemePalette()
			u.Navigate("Canciones")
			render("Panel-seleccionada-cola-vacia")
			svc.SetQueue(oldIDs, oldAt)
			u.QueueDirty = true
			u.Navigate("Inicio")
			playback.Path = u.Library.Tracks[0].Path
			playback.IsPlaying = true
			u.Library.ActiveTheme = ui.AuroraDesktopThemeID
			u.RefreshThemePalette()
			appearance.Open(u, appearance.Duplicate(standard.Default()))
			render("Editar-tema")
			u.ThemeUI.EditorList.ScrollTo(2)
			render("Editar-tema-colores")
			u.ThemeUI.EditorList.ScrollTo(3)
			render("Editar-tema-fondo")
			renderVisualFamilies(u, &playback, render)
			if os.Getenv("MN_GIO_RENDER_BRUTALISTA") == "1" {
				renderVisualBrutalista(u, &playback, render)
			}
			u.Library.Tracks = nil
			u.Library.Folders = nil
			u.ByID = map[string]ui.Song{}
			svc.SetQueue(nil, 0)
			u.QueueDirty = true
			u.Home.Dirty = true
			playback.Path = ""
			playback.IsPlaying = false
			u.Navigate("Canciones")
			render("Biblioteca-vacia")
			u.Navigate("Carpetas")
			render("Carpetas-vacias")
		})
	}
}

func renderVisualFamilies(u *ui.State, playback *ui.PlaybackState, render func(string)) {
	for _, family := range []struct {
		name, id string
		matches  func(ui.Theme) bool
	}{
		{"Vaporwave", vaporwave.DefaultID, ui.UsesVaporwave},
		{"Mixtape", mixtape.DefaultID, ui.UsesMixtape},
		{"Terminal", terminal.DefaultID, ui.UsesTerminal},
	} {
		if os.Getenv("MN_GIO_RENDER_"+strings.ToUpper(family.name)) != "1" {
			continue
		}
		u.Library.ActiveTheme = family.id
		u.RefreshThemePalette()
		u.Shell.RightMode = 0
		u.WindowActive = true
		playback.Path = u.Library.Tracks[0].Path
		playback.IsPlaying = true
		saved := u.Library.Tracks[0]
		longTitle := saved
		longTitle.Title = "$UELTA GATITA $UELTA"
		u.Library.Tracks[0] = longTitle
		u.ByID[saved.ID] = longTitle
		u.Home.Dirty = true
		u.QueueDirty = true
		for _, page := range []string{"Inicio", "Escena", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Ajustes", "Diseños", "Temas", "Cola", "Ecualizador"} {
			u.Navigate(page)
			render(family.name + "-" + page)
		}
		u.Navigate("Escena")
		playback.IsPlaying = false
		render(family.name + "-pausa")
		for _, th := range catalog.BuiltIn() {
			if family.matches(th) {
				u.Library.ActiveTheme = th.ID
				u.RefreshThemePalette()
				u.Navigate("Inicio")
				render(th.ID)
			}
		}
		u.Library.Tracks[0] = saved
		u.ByID[saved.ID] = saved
		u.Home.Dirty = true
		u.QueueDirty = true
		u.Library.ActiveTheme = ui.AuroraDesktopThemeID
		u.RefreshThemePalette()
		u.WindowActive = false
	}
}

func renderVisualBrutalista(u *ui.State, playback *ui.PlaybackState, render func(string)) {
	u.Library.ActiveTheme = brutalista.DefaultID
	u.RefreshThemePalette()
	u.Home.Dirty = true
	u.Shell.RightMode = 0
	u.WindowActive = true
	for _, page := range []string{"Inicio", "Escena", "Canciones", "Álbumes", "Artistas", "Favoritos", "Playlists", "Ajustes", "Diseños", "Temas", "Cola", "Ecualizador"} {
		u.Navigate(page)
		render("Brutalista-" + page)
	}
	u.Navigate("Escena")
	playback.IsPlaying = false
	render("Brutalista-escena-pausa")
	saved := u.Library.Tracks[0]
	longTitle := saved
	longTitle.Title = "$UELTA GATITA $UELTA"
	u.Library.Tracks[0] = longTitle
	u.ByID[longTitle.ID] = longTitle
	u.QueueDirty, u.Home.Dirty = true, true
	u.Shell.Collapsed = false
	u.Shell.RightMode = 1
	u.Navigate("Inicio")
	u.Home.List.ScrollTo(0)
	render("Brutalista-titulo-largo")
	u.Navigate("Escena")
	render("Brutalista-escena-titulo-largo")
	u.Library.Tracks[0] = saved
	u.ByID[saved.ID] = saved
	u.QueueDirty, u.Home.Dirty = true, true
	u.Shell.RightMode = 0
	playback.IsPlaying = true
	for _, th := range catalog.BuiltIn() {
		if ui.UsesBrutalista(th) && th.ID != brutalista.DefaultID {
			u.Library.ActiveTheme = th.ID
			u.RefreshThemePalette()
			u.Navigate("Inicio")
			render(th.ID)
		}
	}
	u.Library.ActiveTheme = ui.AuroraDesktopThemeID
	u.RefreshThemePalette()
	u.WindowActive = false
}
