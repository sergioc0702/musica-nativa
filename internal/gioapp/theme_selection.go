//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/text"
	"gioui.org/widget/material"
	"image"
	"musica-nativa/internal/core"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	"sort"
	"strings"
)

type nativeDesignChoice struct {
	ID, Name string
	Count    int
	Preview  Theme
}

func nativeDesignName(id string) string {
	switch id {
	case "":
		return "Estándar"
	case core.NativeVaporwaveDesign:
		return "Vaporwave"
	case core.NativeMixtapeDesign:
		return "Mixtape"
	case core.NativeTerminalDesign:
		return "Terminal"
	case core.NativeBrutalistaDesign:
		return "Brutalista"
	default:
		return id
	}
}
func nativePaletteName(t Theme) string {
	if t.BuiltIn && t.Design != "" {
		return strings.TrimPrefix(t.Name, nativeDesignName(t.Design)+" · ")
	}
	return t.Name
}
func nativePalettesForDesign(themes []Theme, id string) []Theme {
	var out []Theme
	for _, t := range themes {
		if t.Design == id {
			out = append(out, t)
		}
	}
	return out
}
func nativeDesignChoices(themes []Theme) []nativeDesignChoice {
	var out []nativeDesignChoice
	byID := map[string]int{}
	for _, t := range themes {
		if !t.BuiltIn {
			continue
		}
		if _, ok := byID[t.Design]; !ok {
			byID[t.Design] = len(out)
			out = append(out, nativeDesignChoice{ID: t.Design, Name: nativeDesignName(t.Design), Preview: t})
		}
		i := byID[t.Design]
		if t.ID == core.NativeAuroraThemeID || t.ID == core.NativeBrutalistaDefaultID || t.ID == core.NativeTerminalDefaultID || t.ID == core.NativeMixtapeDefaultID || t.ID == core.NativeVaporwaveDefaultID {
			out[i].Preview = t
		}
	}
	for _, t := range themes {
		if i, ok := byID[t.Design]; ok {
			out[i].Count++
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (u *ui) newNativePaletteDraft() Theme {
	t := u.activeNativeTheme()
	t.ID, t.Name, t.BackgroundImage, t.BuiltIn = "", "Mi paleta", "", false
	return t
}
func (u *ui) applyNativeDesign(id string) {
	if u.activeNativeTheme().Design == id {
		return
	}
	u.themeUI.deleteID = ""
	u.changeLibrary(func(s *LibraryService) error { return s.NativeApplyDesign(id) })
	u.msg = "Aplicando diseño..."
}
func (u *ui) nativeDesignPanel(g ctx, x, y, w, h int) {
	if u.button(g, "design:settings", x, y, 112, 38, icons.ArrowLeft, "Ajustes", line) {
		u.navigate("Ajustes")
		return
	}
	if u.button(g, "design:palettes", x+w-164, y, 164, 38, icons.Palette, "Ver paletas", coral, "Paleta de colores") {
		u.navigate("Temas")
		return
	}
	active := u.activeNativeTheme()
	choices := nativeDesignChoices(u.library.Themes)
	u.caption(g, x, y+42, w, 26, "Elige la estructura visual. Cambia los colores por separado.", muted)
	area(g, x, y+76, w, max(1, h-76), func(g ctx) {
		width := max(1, w-14)
		cols, cw := geom.ThemeGridGeometry(width)
		rows := (len(choices) + cols - 1) / cols
		material.List(u.th, &u.themeUI.list).Layout(g, rows, func(g ctx, row int) dim {
			for i := row * cols; i < min(len(choices), (row+1)*cols); i++ {
				u.nativeDesignCard(g, (i%cols)*(cw+spaceMD), cw, choices[i], active)
			}
			return dim{Size: image.Pt(px(g, width), px(g, 240))}
		})
	})
}
func (u *ui) nativeDesignCard(g ctx, x, w int, d nativeDesignChoice, current Theme) {
	q := geom.ThemeCardGeometry(w, false)
	origin := image.Pt(x, 0)
	chosen := d.ID == current.Design
	preview := d.Preview
	fill, border := panel, lineStrong()
	if chosen {
		preview = current
		fill = blendTheme(panel, coral, 7)
		border = accentBorder()
	}
	framedBox(g, x, 0, w, q.Card.Dy(), radiusXL, 1, fill, border)
	u.drawNativeThemeSample(g, q.Preview.Add(origin), preview, nil)
	r := q.Copy.Add(origin)
	nameW := r.Dx()
	if chosen {
		nameW -= 88
	}
	u.cardTitle(g, r.Min.X, r.Min.Y, nameW, 28, d.Name)
	if chosen {
		box(g, r.Max.X-82, r.Min.Y+2, 82, 25, radiusPill, active)
		u.playbackAlignedText(g, r.Max.X-82, r.Min.Y+2, 82, 25, "ACTIVO", nativeTextStyle{Size: typeMicro, Color: coral, Align: text.Middle, Bold: true})
	}
	detail := fmt.Sprintf("%d paletas · Vista de referencia", d.Count)
	if chosen {
		detail = fmt.Sprintf("%d paletas · %s", d.Count, nativePaletteName(preview))
	}
	u.caption(g, r.Min.X, r.Min.Y+28, r.Dx(), 23, detail, muted)
	a := image.Rect(q.Actions[0].Min.X, q.Actions[0].Min.Y, q.Actions[len(q.Actions)-1].Max.X, q.Actions[0].Max.Y).Add(origin)
	label, actionIcon := "Seleccionar tema", icons.ChevronRight
	id := "design:use:" + d.ID
	if chosen {
		label, actionIcon = "Elegir paleta", icons.Palette
		id = "design:colors:" + d.ID
	}
	if u.playbackAction(g, id, a, actionIcon, label, coral) {
		if chosen {
			u.navigate("Temas")
		} else {
			u.applyNativeDesign(d.ID)
		}
	}
}
