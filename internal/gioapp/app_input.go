//go:build !wails

package gioapp

import (
	"gioui.org/io/key"
	"gioui.org/layout"
)

func (u *ui) keys(g layout.Context) {
	if i := u.shell.top(); i >= 0 {
		if e, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
			if ev, yes := e.(key.Event); yes && ev.State == key.Press {
				u.shell.panels[i].open = false
				g.Execute(key.FocusCmd{})
				return
			}
		}
	}
	if u.nativeLyricsKeyboard(g) {
		return
	}
	if _, ok := g.Event(key.Filter{Name: "K", Required: key.ModCtrl}); ok {
		g.Execute(key.FocusCmd{Tag: &u.search})
	}
	for {
		if (u.terminalChrome && u.page == "Escena" && g.Focused(&u.terminalConsole.input)) || g.Focused(&u.playlistName) || g.Focused(&u.lyricEditor) || (u.page == "Editar tema" && u.themeUI.focused(g)) {
			return
		}
		if g.Focused(&u.search) {
			if _, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
				g.Execute(key.FocusCmd{})
				u.search.SetText("")
				u.filter()
			}
			return
		}
		if u.handleNativeExtraKeys(g) {
			continue
		}
		for _, b := range u.buttons {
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
			g.Execute(key.FocusCmd{Tag: &u.search})
			continue
		}
		if e.Name == key.NameEscape {
			g.Execute(key.FocusCmd{})
			u.search.SetText("")
			switch u.page {
			case "Atajos", "Carpetas", "Ecualizador", "Actualizaciones":
				u.navigate("Ajustes")
			case "Cola":
				u.navigate("Canciones")
			default:
				u.filter()
			}
			u.msg = ""
			continue
		}
		switch e.Name {
		case key.NameEnd:
			u.selectRow(len(u.rows) - 1)
		case key.NameHome:
			u.selectRow(0)
		case key.NameUpArrow:
			u.selectRow(u.selected - 1)
		case key.NameDownArrow:
			u.selectRow(u.selected + 1)
		case key.NameReturn:
			u.play(u.selected)
		case key.NameSpace:
			u.control("toggle", 0)
		}
	}
}
