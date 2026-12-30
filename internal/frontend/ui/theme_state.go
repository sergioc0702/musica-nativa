package ui

import (
	"encoding/hex"
	"strings"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/standard"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/session"
)

const (
	ThemeBackgroundSize = 1280
	ThemePreviewSize    = 384
)

type ThemeEditor struct {
	Draft            Theme
	Fields           [7]widget.Editor // name, five RGB colors, local image path
	List, EditorList widget.List
	DeleteID         string
	Results          chan ThemeResult
	Generation       uint64
	Busy             bool
	Preview          paint.ImageOp
	PreviewPath      string
}

type ThemeResult struct {
	Generation uint64
	Kind       string
	Theme      Theme
	Preview    paint.ImageOp
	Path       string
	Err        error
}

func (x *ThemeEditor) Init() {
	x.List.Axis = layout.Vertical
	x.EditorList.Axis = layout.Vertical
	for i := range x.Fields {
		x.Fields[i].SingleLine = true
	}
	x.Results = make(chan ThemeResult, 4)
}

func (x *ThemeEditor) abandon() {
	x.Generation++
	x.Busy = false
	x.Preview = paint.ImageOp{}
	x.PreviewPath = ""
}

func (x *ThemeEditor) SetDraft(t Theme) {
	x.abandon()
	x.Draft = t
	for i, v := range []string{t.Name, t.Background, t.Accent, t.Surface, t.Text, t.Muted, ""} {
		x.Fields[i].SetText(v)
	}
	x.EditorList.ScrollTo(0)
}

func (x *ThemeEditor) FieldTheme() Theme {
	t := x.Draft
	t.Name = x.Fields[0].Text()
	t.Background = x.Fields[1].Text()
	t.Accent = x.Fields[2].Text()
	t.Surface = x.Fields[3].Text()
	t.Text = x.Fields[4].Text()
	t.Muted = x.Fields[5].Text()
	return t
}

func (x *ThemeEditor) Focused(g Context) bool {
	for i := range x.Fields {
		if g.Focused(&x.Fields[i]) {
			return true
		}
	}
	return false
}

func ThemeImageID(url string) string {
	id, ok := strings.CutPrefix(url, artworkPathPrefix)
	if !ok || len(id) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(id); err != nil {
		return ""
	}
	return id
}

func (u *State) ActiveTheme() Theme {
	for _, t := range u.Library.Themes {
		if t.ID == u.Library.ActiveTheme {
			return t
		}
	}
	return standard.Nocturno()
}

func (u *State) RefreshThemePalette() {
	t := u.ActiveTheme()
	Background, Panel, Foreground, Muted, Coral = palette.ThemePalette(t)
	u.AuroraChrome = UsesAurora(t)
	u.BrutalistaChrome = UsesBrutalista(t)
	u.TerminalChrome = UsesTerminal(t)
	u.MixtapeChrome = UsesMixtape(t)
	u.VaporwaveChrome = UsesVaporwave(t)
	if u.VaporwaveChrome {
		u.VaporwaveSkin = palette.VaporwaveSkinForTheme(t)
	} else {
		u.VaporwaveBackdrop = VaporwaveBackdrop{}
	}
	if u.MixtapeChrome {
		u.MixtapeSkin = palette.MixtapeSkinForTheme(t)
	}
	if ActiveDesign != t.Design {
		u.ThemeUI.List.ScrollTo(0)
	}
	ActiveDesign = t.Design
	u.ApplyIdentity(t.Design)
	if !u.HasScene() && u.Page == "Escena" {
		u.Page = "Inicio"
	}
	u.WindowChrome.Sync(t)
	Line = palette.BlendTheme(Panel, Foreground, 10)
	if u.HasScene() {
		Line = palette.BlendTheme(Panel, Foreground, 21)
	}
	Active = palette.BlendTheme(Panel, Coral, 30)
	if u.Material != nil {
		u.Material.Palette = material.Palette{Bg: Background, Fg: Foreground, ContrastBg: Coral, ContrastFg: Background}
	}
	// Release old full-size backgrounds when a theme changes or is cleared.
	want := ThemeImageID(t.BackgroundImage)
	for i := len(u.fifo) - 1; i >= 0; i-- {
		k := u.fifo[i]
		if k.Size == ThemeBackgroundSize && k.ID != want {
			delete(u.Cache, k)
			u.fifo = append(u.fifo[:i], u.fifo[i+1:]...)
		}
	}
}

func (u *State) DrawThemeStoredImage(g Context, x, y, w, h int, id string, size int) bool {
	if id == "" {
		return false
	}
	k := session.CoverKey{ID: id, Size: size}
	if im, ok := u.Cache[k]; ok {
		if im.Size().X == 0 {
			return false
		}
		DrawThemeImage(g, x, y, w, h, im)
		return true
	}
	if !u.Pending[k] {
		select {
		case u.Images <- k:
			u.Pending[k] = true
		default:
		}
	}
	return false
}

func DrawThemeImage(g Context, x, y, w, h int, im paint.ImageOp) {
	Area(g, x, y, w, h, func(g Context) { widget.Image{Src: im, Fit: widget.Cover, Position: layout.Center}.Layout(g) })
}
