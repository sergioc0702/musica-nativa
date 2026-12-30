package window

import (
	"fmt"
	"image"

	"gioui.org/op/paint"
	"gioui.org/text"

	"musica-nativa/internal/frontend/commands"
	icons "musica-nativa/internal/frontend/lucideicons"
	playerview "musica-nativa/internal/frontend/player"
	"musica-nativa/internal/frontend/scenes"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
	"musica-nativa/internal/frontend/ui"
)

func drawTerminalFicha(u *ui.State, g ui.Context, w, h int) ui.PlaybackState {
	paint.Fill(g.Ops, ui.Background)
	scenes.DrawBackground(u, g, 0, 0, w, h)
	p, cur := nativePlaybackSnapshot(u)
	drawTerminalNav(u, g, w)
	q := terminalgio.ShellGeometry(w, h, u.Shell.RightMode, u.Page == "Escena")
	ui.Area(g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), func(g ui.Context) {
		drawTerminalHeader(u, g, q.Header, !q.Detail.Empty(), w >= 850 && u.Page != "Escena")
		drawNativeContent(u, g, q.Content.Min.X, q.Content.Dx(), q.Content.Max.Y, p, cur)
		if !q.Detail.Empty() {
			playerview.DrawNowPlaying(u, g, q.Detail, p, cur)
		} else {
			u.NowPlayingMenuTrack = ""
		}
	})
	playerview.DrawFloating(u, g, w, q.Player.Min.Y, p, cur)
	playerview.DrawBar(u, g, w, q.Player.Min.Y, p, cur)
	return p
}

func drawTerminalNav(u *ui.State, g ui.Context, w int) {
	ui.Box(g, 0, 0, w, terminalgio.NavHeight, 0, ui.Background)
	ui.Divider(g, 0, terminalgio.NavHeight-1, w)
	brand := 42
	if w >= 1050 {
		brand = 200
	}
	if brand > 42 {
		ui.Icon(g, 12, 12, 18, icons.Music2, ui.Coral)
		u.Text(g, 40, 0, brand-44, terminalgio.NavHeight-1, "música nativa", ui.TextStyle{Size: 14, Color: ui.Coral, Bold: true})
	} else {
		ui.Icon(g, 12, 12, 18, icons.Music2, ui.Coral)
	}
	chosen := nativeSidebarPage(u.Page, u.GroupAlbum)
	remaining := max(1, w-brand-6)
	for i := 0; i < 8; i++ {
		item := nativeNavItem{}
		switch i {
		case 6:
			item = nativeNavItem{"Escena", icons.ChartNoAxesColumnIncreasing}
		case 7:
			item = nativeNavItem{"Ajustes", icons.Settings}
		default:
			item = nativeNavItems[i]
		}
		x, end := brand+i*remaining/8, brand+(i+1)*remaining/8
		width := end - x
		selected := item.page == chosen
		tone := ui.Muted
		if selected {
			tone = ui.Coral
			ui.Box(g, x+3, terminalgio.NavHeight-2, width-6, 2, 0, ui.Coral)
		}
		if u.Button(g, "ficha-nav:"+item.page, x, 0, width, terminalgio.NavHeight-3, nil, "", ui.Ink{}, item.page) {
			u.Navigate(item.page)
		}
		if width >= 88 {
			label := fmt.Sprintf("%02d %s", i+1, item.page)
			size := 13
			if width < 115 {
				size = 12
			}
			u.PlaybackAlignedText(g, x+3, 0, width-6, terminalgio.NavHeight-3, label, ui.TextStyle{Size: size, Color: tone, Bold: selected, Align: text.Middle})
		} else if width >= 64 {
			u.PlaybackAlignedText(g, x+1, 0, width-2, terminalgio.NavHeight-3, item.page, ui.TextStyle{Size: 11, Color: tone, Bold: selected, Align: text.Middle})
		} else {
			ui.Icon(g, x+(width-18)/2, 11, 18, item.icon, tone)
		}
		if i == 7 {
			v := u.UpdateState.Snapshot()
			if !v.Busy && v.Version != "" {
				ui.Box(g, end-10, 5, 6, 6, 0, ui.Coral)
			}
		}
	}
}

func drawTerminalHeader(u *ui.State, g ui.Context, r image.Rectangle, rightVisible, canDetails bool) {
	end := r.Max.X
	y := 10
	if canDetails {
		if u.Button(g, "now-playing-toggle", end-38, y, 38, 40, icons.Disc3, "", ui.Ink{}, "Mostrar u ocultar detalles") {
			if rightVisible {
				u.Shell.RightMode = -1
			} else {
				u.Shell.RightMode = 1
			}
		}
		end -= 44
	}
	paletteW := min(170, max(40, r.Dx()/4))
	label := ""
	if paletteW >= 120 {
		label = ui.PaletteName(u.ActiveTheme())
	}
	if u.Button(g, "ficha-palette", end-paletteW, y, paletteW, 40, icons.Palette, label, ui.Line, "Paleta de colores de Terminal") {
		u.Navigate("Temas")
	}
	end -= paletteW + 8
	addW := 40
	addLabel := ""
	if r.Dx() >= 760 {
		addW = 116
		addLabel = "Añadir"
	}
	if u.Button(g, "add", end-addW, y, addW, 40, icons.Plus, addLabel, ui.Line, "Añadir música") {
		commands.ChooseFolder(u)
	}
	end -= addW + 8
	if sw := end - r.Min.X; sw >= 82 {
		u.InputField(g, r.Min.X, y, sw, 40, 38, &u.Search, "Buscar en tu biblioteca", ui.TypeUI)
		ui.Icon(g, r.Min.X+10, y+11, 18, icons.Search, ui.Muted)
		if u.Search.Text() != "" {
			if u.Button(g, "search-clear", end-32, y+4, 28, 32, icons.X, "", ui.Ink{}, "Limpiar búsqueda") {
				u.Search.SetText("")
			}
		} else if sw >= 250 {
			u.Text(g, end-60, y, 56, 40, "Ctrl K", ui.TextStyle{Size: 11, Color: ui.Muted, Align: text.Middle})
		}
	}
	if u.Search.Text() != u.Query {
		if u.Page == "Inicio" || u.Page == "Escena" {
			u.Navigate("Canciones")
		}
		u.Filter()
	}
	ui.Divider(g, r.Min.X, 57, r.Dx())
}
