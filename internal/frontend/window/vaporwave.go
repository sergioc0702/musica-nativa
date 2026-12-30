package window

import (
	"image"

	"gioui.org/op/paint"
	"gioui.org/text"

	"musica-nativa/internal/frontend/commands"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	playerview "musica-nativa/internal/frontend/player"
	"musica-nativa/internal/frontend/scenes"
	vaporwavegio "musica-nativa/internal/frontend/themes/vaporwave"
	"musica-nativa/internal/frontend/ui"
)

func drawVaporwaveShell(u *ui.State, g ui.Context, w, h int) ui.PlaybackState {
	paint.Fill(g.Ops, ui.Background)
	scenes.DrawBackground(u, g, 0, 0, w, h)
	q := vaporwavegio.ShellGeometry(w, h, u.Shell.RightMode)
	p, cur := nativePlaybackSnapshot(u)
	drawVaporwaveHeader(u, g, q.Header, !q.Detail.Empty())
	drawVaporwaveNav(u, g, q.Nav)
	ui.Area(g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), func(g ui.Context) {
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

func drawVaporwaveHeader(u *ui.State, g ui.Context, r image.Rectangle, right bool) {
	ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, ui.Panel)
	w := r.Dx()
	brandW := 180
	if w < 850 {
		brandW = 48
	}
	scenes.DrawVaporwaveMark(u, g, 12, 12, 38)
	if brandW > 48 {
		u.Text(g, 57, 5, brandW-57, 29, "Música Nativa", ui.TextStyle{Size: 16, Bold: true})
		scenes.VaporwaveVHS(u, g, image.Rect(57, 31, brandW, 52), "VAPORWAVE", 20, ui.Coral, text.Start)
	}
	end := w - 12
	if w >= 920 {
		if u.Button(g, "now-playing-toggle", end-36, 11, 36, 40, icons.Disc3, "", ui.Line, "Mostrar u ocultar detalles") {
			if right {
				u.Shell.RightMode = -1
			} else {
				u.Shell.RightMode = 1
			}
		}
		end -= 42
	}
	pw := min(168, max(40, w/6))
	pl := ""
	if pw >= 165 {
		pl = ui.PaletteName(u.ActiveTheme())
	} else if pw >= 87 {
		pl = "Paleta"
	}
	if u.Button(g, "vapor:palette", end-pw, 11, pw, 40, icons.Palette, pl, ui.Line, "Paleta de Vaporwave · "+ui.PaletteName(u.ActiveTheme())) {
		u.Navigate("Temas")
	}
	end -= pw + 8
	aw := 40
	add := ""
	if w >= 800 {
		aw = 116
		add = "Añadir"
	}
	if u.Button(g, "add", end-aw, 11, aw, 40, icons.Plus, add, ui.Coral, "Añadir música") {
		commands.ChooseFolder(u)
	}
	end -= aw + 8
	sx := brandW + 10
	if sw := end - sx; sw >= 74 {
		u.InputField(g, sx, 11, sw, 40, 40, &u.Search, "Buscar en tu biblioteca", ui.TypeBody)
		ui.Icon(g, sx+12, 22, 18, icons.Search, ui.Muted)
		if u.Search.Text() != "" {
			if u.Button(g, "search-clear", end-33, 15, 29, 31, icons.X, "", ui.Ink{}, "Limpiar búsqueda") {
				u.Search.SetText("")
			}
		}
		if u.Search.Text() == "" && sw > 260 {
			u.Caption(g, end-62, 11, 57, 40, "Ctrl K", ui.Muted)
		}
	}
	if u.Search.Text() != u.Query {
		if u.Page == "Inicio" || u.Page == "Escena" {
			u.Navigate("Canciones")
		}
		u.Filter()
	}
	ui.Divider(g, 0, r.Max.Y-1, w)
}

func drawVaporwaveNav(u *ui.State, g ui.Context, r image.Rectangle) {
	ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, ui.Background)
	chosen := nativeSidebarPage(u.Page, u.GroupAlbum)
	total := min(r.Dx()-12, 1040)
	start := r.Min.X + (r.Dx()-total)/2
	for i := 0; i < 8; i++ {
		item := nativeNavItem{}
		if i < 6 {
			item = nativeNavItems[i]
		} else if i == 6 {
			item = nativeNavItem{"Escena", icons.ChartNoAxesColumnIncreasing}
		} else {
			item = nativeNavItem{"Ajustes", icons.Settings}
		}
		x, end := start+i*total/8, start+(i+1)*total/8
		width := end - x
		selected := item.page == chosen
		tone := ui.Muted
		if selected {
			tone = ui.Foreground
			ui.Box(g, x+2, r.Min.Y+3, width-4, r.Dy()-5, 5, palette.BlendTheme(ui.Background, ui.Coral, 13))
		}
		if u.Button(g, "vapor:nav:"+item.page, x, r.Min.Y, width, r.Dy()-2, nil, "", ui.Ink{}, item.page) {
			u.Navigate(item.page)
		}
		if width >= 124 {
			ui.Icon(g, x+10, r.Min.Y+13, 18, item.icon, tone)
			u.Text(g, x+34, r.Min.Y, width-37, r.Dy()-3, item.page, ui.TextStyle{Size: 14, Color: tone, Bold: selected})
		} else if width >= 76 {
			u.PlaybackAlignedText(g, x+2, r.Min.Y, width-4, r.Dy()-3, item.page, ui.TextStyle{Size: 12, Color: tone, Bold: selected, Align: text.Middle})
		} else {
			ui.Icon(g, x+(width-18)/2, r.Min.Y+13, 18, item.icon, tone)
		}
		if selected {
			ui.RawBox(g, x+4, r.Max.Y-3, width-8, 3, 1, ui.Coral)
		}
		if i == 7 {
			v := u.UpdateState.Snapshot()
			if !v.Busy && v.Version != "" {
				ui.RawBox(g, end-9, r.Min.Y+5, 6, 6, 3, ui.Coral)
			}
		}
	}
	scenes.VaporwaveRule(g, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), u.VaporwaveSkin)
}
