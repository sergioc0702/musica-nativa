package window

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/backend"
	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/frontend/appearance"
	"musica-nativa/internal/frontend/commands"
	playerview "musica-nativa/internal/frontend/player"
	"musica-nativa/internal/frontend/session"
	visualid "musica-nativa/internal/frontend/themes/identity"
	"musica-nativa/internal/frontend/ui"
)

const visualCustomThemeID = "preview-aurora-violeta"

// Keep the visual catalog independent of the local profile, fonts and devices.
func newVisualUI(now time.Time, playback *ui.PlaybackState, batch *ui.LyricsBatchProgress) (*ui.State, *backend.LibraryService) {
	b := session.New(nil)
	svc := backend.NewLibraryService(nil, nil)
	b.Service = &fixtureService{Service: svc, playback: playback, batch: batch}

	u := &ui.State{
		Bridge: b, Material: material.NewTheme(), LibraryLoaded: true,
		ByID: map[string]ui.Song{}, Buttons: map[string]*widget.Clickable{},
		Cache: map[session.CoverKey]paint.ImageOp{}, Pending: map[session.CoverKey]bool{},
		CoverTints: map[session.CoverKey]ui.Ink{},
	}
	u.Material.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(visualid.StandardFaces()))
	u.Library.Themes = catalog.BuiltIn()
	custom := appearance.Duplicate(u.Library.Themes[0])
	custom.ID = visualCustomThemeID
	custom.Name = "Violeta de prueba"
	custom.Accent = "#b89cff"
	custom.Background = "#14111c"
	custom.Surface = "#251e32"
	u.Library.Themes = append(u.Library.Themes, custom)
	u.Library.OutputDevices = []ui.AudioDevice{{ID: "synthetic", Name: "Altavoces de prueba", Default: true}}
	u.ScanProgress = ui.ScanProgress{Phase: "done", Discovered: 32, Total: 32, Message: "Escaneo sintético finalizado", Issues: []string{"Aviso de ejemplo: archivo de prueba no disponible."}}
	u.Library.ActiveTheme = ui.AuroraDesktopThemeID
	u.RefreshThemePalette()
	u.ThemeUI.Init()
	u.Search.SingleLine = true
	u.Playlists.Name.SingleLine = true
	for _, l := range []*widget.List{&u.List, &u.Home.List, &u.GroupList, &u.Playlists.List, &u.SettingsList, &u.ExtraList, &u.Lyrics.List} {
		l.Axis = layout.Vertical
	}
	populateVisualCatalog(u, now)
	playback.Path = u.Library.Tracks[0].Path
	playback.IsPlaying = true
	playback.DurationMs = 210000
	playback.PositionMs = 74000
	playback.EqualizerOn = true
	playback.Equalizer = playerview.EQPreset("rock")
	playback.Volume = 72
	playback.OutputReady = true
	svc.SetQueue(commands.TrackIDs(u.Library.Tracks), 0)
	u.QueueDirty = true
	return u, svc
}

func populateVisualCatalog(u *ui.State, now time.Time) {
	names := []string{"Horizonte", "Luz nocturna", "Lluvia digital", "Ruta al sur", "Órbita", "Ecos de invierno", "Atardecer", "Ciudad abierta"}
	artists := []string{"Colectivo Azul", "Nora Sol", "Proyecto Cobre", "Niebla", "Estudio Norte", "Aural", "Atlas", "Estación Sur"}
	for i := 0; i < 32; i++ {
		id := fmt.Sprintf("p%d", i)
		cover := fmt.Sprintf("art%d", i/3)
		s := ui.Song{
			ID: id, Title: fmt.Sprintf("%s %02d", names[i%8], i+1),
			Artist: artists[(i/3)%8], Album: names[(i/3)%8],
			CoverID: cover, DurationSeconds: 210 + i*3, Available: true,
			Format: "WAV", Year: 2026, SizeBytes: 12 << 20, Favorite: i%4 == 0,
			ModifiedUnix: int64(i) * 10000, Path: "synthetic:" + id,
		}
		u.Library.Tracks = append(u.Library.Tracks, s)
		u.ByID[id] = s
		if i%3 == 0 {
			addVisualCovers(u, cover, i)
		}
	}
	for i, name := range []string{"Favoritas del día", "Estudio y concentración", "Paisajes", "Viaje nocturno"} {
		u.Library.Playlists = append(u.Library.Playlists, ui.Playlist{ID: fmt.Sprint(i), Name: name, TrackCount: 12 + i, Covers: []string{"art0", "art1", "art2", "art3"}})
	}
	u.Library.Folders = []string{"C:/Biblioteca de prueba", "D:/Colección local"}
	u.Home.History = ui.ListeningHistory{
		Recent:     []string{"p0", "p3", "p6", "p9"},
		Top:        []ui.TrackPlays{{TrackID: "p0", Plays: 12}, {TrackID: "p3", Plays: 7}, {TrackID: "p6", Plays: 5}},
		LastPlayed: map[string]int64{"p0": now.Unix()},
	}
}

func addVisualCovers(u *ui.State, cover string, i int) {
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
		k := session.CoverKey{ID: cover, Size: size}
		u.Cache[k] = paint.NewImageOp(im)
		if size == 64 {
			pixel := u.Cache[k]
			pixel.Filter = paint.FilterNearest
			u.Cache[k] = pixel
		}
		if size == 96 {
			u.CoverTints[k] = session.CoverTint(im)
		}
	}
}

// Test-only data sources use the same interface as an ordinary session.
type fixtureService struct {
	ui.Service
	playback *ui.PlaybackState
	batch    *ui.LyricsBatchProgress
}

func (s *fixtureService) Playback() ui.PlaybackState { return *s.playback }

func (s *fixtureService) LyricsBatchStatus() ui.LyricsBatchProgress { return *s.batch }
