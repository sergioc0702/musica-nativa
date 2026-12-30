package window

import (
	"gioui.org/io/key"
	"gioui.org/layout"

	"musica-nativa/internal/frontend/commands"
	lyricsview "musica-nativa/internal/frontend/lyrics"
	"musica-nativa/internal/frontend/ui"
)

func keys(u *ui.State, g layout.Context) {
	if i := u.Shell.Top(); i >= 0 {
		if e, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
			if ev, yes := e.(key.Event); yes && ev.State == key.Press {
				u.Shell.Panels[i].Open = false
				g.Execute(key.FocusCmd{})
				return
			}
		}
	}
	if lyricsview.LyricsKeyboard(u, g) {
		return
	}
	if _, ok := g.Event(key.Filter{Name: "K", Required: key.ModCtrl}); ok {
		g.Execute(key.FocusCmd{Tag: &u.Search})
	}
	for {
		if (u.TerminalChrome && u.Page == "Escena" && g.Focused(&u.TerminalConsole.Input)) || g.Focused(&u.Playlists.Name) || g.Focused(&u.Lyrics.Editor) || (u.Page == "Editar tema" && u.ThemeUI.Focused(g)) {
			return
		}
		if g.Focused(&u.Search) {
			if _, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
				g.Execute(key.FocusCmd{})
				u.Search.SetText("")
				u.Filter()
			}
			return
		}
		if handleNativeExtraKeys(u, g) {
			continue
		}
		for _, b := range u.Buttons {
			if g.Focused(b) {
				if _, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
					g.Execute(key.FocusCmd{})
				}
				return
			}
		}
		ev, ok := g.Event(key.Filter{Name: key.NameEnd}, key.Filter{Name: key.NameHome}, key.Filter{Name: key.NameUpArrow}, key.Filter{Name: key.NameDownArrow}, key.Filter{Name: key.NameReturn}, key.Filter{Name: key.NameSpace}, key.Filter{Name: key.NameEscape}, key.Filter{Name: "K", Required: key.ModCtrl})
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		if e.Name == "K" {
			g.Execute(key.FocusCmd{Tag: &u.Search})
			continue
		}
		if e.Name == key.NameEscape {
			g.Execute(key.FocusCmd{})
			u.Search.SetText("")
			switch u.Page {
			case "Atajos", "Carpetas", "Ecualizador", "Actualizaciones":
				u.Navigate("Ajustes")
			case "Cola":
				u.Navigate("Canciones")
			default:
				u.Filter()
			}
			u.Message = ""
			continue
		}
		switch e.Name {
		case key.NameEnd:
			u.SelectRow(len(u.Rows) - 1)
		case key.NameHome:
			u.SelectRow(0)
		case key.NameUpArrow:
			u.SelectRow(u.Selected - 1)
		case key.NameDownArrow:
			u.SelectRow(u.Selected + 1)
		case key.NameReturn:
			commands.Play(u, u.Selected)
		case key.NameSpace:
			commands.Control(u, "toggle", 0)
		}
	}
}

func toggleNativeSpecial(u *ui.State, page string) {
	if u.Page == page {
		u.Navigate("Canciones")
	} else {
		u.Navigate(page)
	}
}

func shortcutLyrics(u *ui.State) {
	if u.Page == "Letras" {
		u.Navigate("Canciones")
		return
	}
	if !u.LibraryLoaded {
		return
	}
	path := u.PlaybackState().Path
	for _, t := range u.Library.Tracks {
		if t.Path == path {
			lyricsview.OpenLyrics(u, t.ID)
			return
		}
	}
	if u.Selected >= 0 && u.Selected < len(u.Rows) {
		lyricsview.OpenLyrics(u, u.Rows[u.Selected].ID)
	}
}

func handleNativeExtraKeys(u *ui.State, g ui.Context) bool {
	if !u.LibraryLoaded {
		return false
	}
	ev, ok := g.Event(
		key.Filter{Name: key.NameRightArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameLeftArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameUpArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameDownArrow, Required: key.ModCtrl},
		key.Filter{Name: key.NameRightArrow}, key.Filter{Name: key.NameLeftArrow},
		key.Filter{Name: "S"}, key.Filter{Name: "R"}, key.Filter{Name: "E"}, key.Filter{Name: "L"}, key.Filter{Name: "C"}, key.Filter{Name: "?", Optional: key.ModShift})
	if !ok {
		return false
	}
	e, ok := ev.(key.Event)
	if !ok || e.State != key.Press {
		return true
	}
	p := u.PlaybackState()
	switch e.Name {
	case key.NameRightArrow:
		if e.Modifiers.Contain(key.ModCtrl) {
			commands.Control(u, "next", 0)
		} else {
			commands.Control(u, "seek", int(min(p.DurationMs, p.PositionMs+5000)))
		}
	case key.NameLeftArrow:
		if e.Modifiers.Contain(key.ModCtrl) {
			commands.Control(u, "prev", 0)
		} else {
			commands.Control(u, "seek", int(max(0, p.PositionMs-5000)))
		}
	case key.NameUpArrow:
		commands.Control(u, "volume", min(100, p.Volume+5))
	case key.NameDownArrow:
		commands.Control(u, "volume", max(0, p.Volume-5))
	case "S":
		commands.Control(u, "shuffle", 0)
	case "R":
		commands.Control(u, "repeat", 0)
	case "E":
		toggleNativeSpecial(u, "Ecualizador")
	case "L":
		shortcutLyrics(u)
	case "C":
		toggleNativeSpecial(u, "Cola")
	case "?":
		toggleNativeSpecial(u, "Atajos")
	}
	return true
}
