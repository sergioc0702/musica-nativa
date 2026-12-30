package appearance

import (
	"image"
	"strings"

	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"

	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/ui"
)

// A small native preview of the real palette; no separate renderer or full
// background texture is kept for inactive themes.
func drawNativeThemeSample(u *ui.State, g ui.Context, r image.Rectangle, t ui.Theme, backdrop func(image.Rectangle) bool) {
	// Inactive theme previews use their own family, not the active theme's
	// corner policy.
	box := func(g ui.Context, x, y, w, h, radius int, c ui.Ink) {
		ui.RawBox(g, x, y, w, h, ui.DesignRadius(t.Design, radius), c)
	}
	b, s, f, m, a := palette.ThemePalette(t)
	if ui.UsesAurora(t) {
		scenes.DrawAuroraGradient(g, r, ui.RadiusMD, true, scenes.AuroraBackdrop)
	} else {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusMD, b)
	}
	if backdrop != nil && backdrop(r) {
		shade := b
		shade.A = 155
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusMD, shade)
	}
	if ui.UsesVaporwave(t) {
		scenes.DrawVaporwaveThemeSample(u, g, r, t)
		return
	}
	if ui.UsesMixtape(t) {
		scenes.DrawMixtapeThemeSample(u, g, r, t)
		return
	}
	if ui.UsesTerminal(t) {
		scenes.DrawFichaThemeSample(u, g, r, b, s, f, m, a)
		return
	}
	inset := 8
	left := min(124, max(42, r.Dx()/5))
	box(g, r.Min.X+inset, r.Min.Y+inset, left, r.Dy()-2*inset, ui.RadiusSM, s)
	box(g, r.Min.X+inset+8, r.Min.Y+inset+7, min(24, left-16), 8, ui.RadiusXS, a)
	for i := 0; i < 3; i++ {
		box(g, r.Min.X+inset+8, r.Min.Y+inset+24+i*15, left-16, 5, ui.RadiusXS, palette.BlendTheme(s, m, 35))
	}
	mainX := r.Min.X + left + 2*inset
	mainW := r.Max.X - mainX - inset
	right := 0
	if r.Dx() >= 520 {
		right = min(160, r.Dx()/5)
		mainW -= right + inset
		rx := mainX + mainW + inset
		box(g, rx, r.Min.Y+inset, right, r.Dy()-2*inset, ui.RadiusSM, s)
		cover := min(right-16, r.Dy()-54)
		box(g, rx+(right-cover)/2, r.Min.Y+inset+7, cover, cover, ui.RadiusSM, palette.BlendTheme(s, a, 40))
		box(g, rx+8, r.Max.Y-32, right-16, 6, ui.RadiusXS, f)
		box(g, rx+8, r.Max.Y-20, (right-16)*2/3, 4, ui.RadiusXS, m)
	}
	box(g, mainX, r.Min.Y+inset, mainW, 15, ui.RadiusXS, s)
	box(g, mainX+5, r.Min.Y+inset+5, mainW/2, 5, ui.RadiusXS, m)
	cardY := r.Min.Y + 28
	cardH := r.Max.Y - cardY - 26
	if ui.UsesAurora(t) {
		scenes.DrawAuroraGradient(g, image.Rect(mainX, cardY, mainX+mainW, cardY+cardH), ui.RadiusSM, true, scenes.AuroraHero)
	} else if ui.UsesBrutalista(t) {
		box(g, mainX, cardY, mainW, cardH, 0, s)
		box(g, mainX, cardY, mainW*58/100, cardH, 0, a)
	} else {
		box(g, mainX, cardY, mainW, cardH, ui.RadiusSM, s)
	}
	title, tone, titleW := "Tu música", f, max(1, mainW-16)
	if ui.UsesBrutalista(t) {
		title, tone, titleW = "TU MÚSICA", ui.OnAccent(a), max(1, mainW*58/100-16)
	}
	u.Text(g, mainX+8, cardY+3, titleW, 26, title, ui.TextStyle{Size: ui.TypeUI, Color: tone, Bold: true})
	buttonColor := a
	if ui.UsesBrutalista(t) {
		buttonColor = ui.OnAccent(a)
	}
	box(g, mainX+8, cardY+cardH-14, min(54, mainW-16), 8, ui.RadiusXS, buttonColor)
	art := min(cardH-16, mainW/4)
	if mainW > 160 && art >= 26 {
		ax := mainX + mainW - art - 8
		box(g, ax, cardY+8, art, art, ui.RadiusMD, palette.BlendTheme(s, a, 28))
		box(g, ax+art/5, cardY+8+art/3, art*3/5, art/8, ui.RadiusXS, a)
		box(g, ax+art/5, cardY+8+art/2, art*3/5, art/8, ui.RadiusXS, palette.BlendTheme(a, f, 20))
	}
	box(g, mainX, r.Max.Y-21, mainW, 13, ui.RadiusSM, s)
	box(g, mainX+6, r.Max.Y-16, max(1, (mainW-12)*2/3), 3, ui.RadiusPill, a)
}

func ThemeListPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	if u.Button(g, "theme:settings", x, y, 112, 38, icons.ArrowLeft, "Temas", ui.Line) {
		u.Navigate("Diseños")
		return
	}
	design := u.ActiveTheme().Design
	palettes := PalettesForDesign(u.Library.Themes, design)
	u.Caption(g, x+126, y, w-300, 38, "Solo paletas de "+ui.DesignName(design), ui.Muted)
	if u.Button(g, "theme:new", x+w-152, y, 152, 38, icons.Plus, "Crear paleta", ui.Coral) {
		Open(u, NewPaletteDraft(u))
		return
	}
	ui.Area(g, x, y+50, w, h-50, func(g ui.Context) {
		width := w - 14
		cols, cw := geom.ThemeGridGeometry(width)
		rows := (len(palettes) + cols - 1) / cols
		material.List(u.Material, &u.ThemeUI.List).Layout(g, rows, func(g ui.Context, row int) ui.Dimensions {
			for i := row * cols; i < min(len(palettes), (row+1)*cols); i++ {
				xx := (i % cols) * (cw + ui.SpaceMD)
				nativeThemeCard(u, g, xx, 0, cw, palettes[i])
			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 240))}
		})
	})
}

func nativeThemeCard(u *ui.State, g ui.Context, x, y, w int, t ui.Theme) {
	q := geom.ThemeCardGeometry(w, !t.BuiltIn)
	origin := image.Pt(x, y)
	chosen := t.ID == u.Library.ActiveTheme
	fill, border := ui.Panel, ui.Line
	if chosen {
		fill = palette.BlendTheme(ui.Panel, ui.Coral, 5)
		border = ui.AccentBorder()
	}
	ui.FramedBox(g, x, y, w, q.Card.Dy(), ui.RadiusXL, 1, fill, border)
	pr := q.Preview.Add(origin)
	drawNativeThemeSample(u, g, pr, t, func(r image.Rectangle) bool {
		if !chosen {
			return false
		}
		return u.DrawThemeStoredImage(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.ThemeImageID(t.BackgroundImage), ui.ThemePreviewSize)
	})
	r := q.Copy.Add(origin)
	nameW := r.Dx()
	if chosen {
		nameW -= 88
	}
	u.CardTitle(g, r.Min.X, r.Min.Y, nameW, 28, ui.PaletteName(t))
	if chosen {
		ui.Box(g, r.Max.X-82, r.Min.Y+2, 82, 25, ui.RadiusPill, ui.Active)
		u.PlaybackAlignedText(g, r.Max.X-82, r.Min.Y+2, 82, 25, "EN USO", ui.TextStyle{Size: ui.TypeMicro, Color: ui.Coral, Bold: true, Align: text.Middle})
	}
	status := "Paleta personalizada"
	if t.BuiltIn {
		status = "Paleta incluida"
	}
	if t.BackgroundImage != "" {
		status += " · Fondo local"
	}
	confirming := u.ThemeUI.DeleteID == t.ID && !t.BuiltIn
	if confirming {
		status = "¿Eliminar esta paleta? Confirma o cancela."
	}
	u.Caption(g, r.Min.X, r.Min.Y+28, r.Dx(), 23, status, ui.Muted)
	_, _, _, _, accent := palette.ThemePalette(t)
	if !confirming {
		ui.Box(g, r.Max.X-16, r.Min.Y+35, 14, 14, ui.RadiusSM, accent)
	}
	action := func(i int, id, label string, tone ui.Ink) bool {
		return u.PlaybackAction(g, id, q.Actions[i].Add(origin), nil, label, tone)
	}
	label, tone := "Usar", ui.SurfaceRaised()
	if chosen {
		label = "En uso"
		tone = ui.Active
	}
	if action(0, "theme:apply:"+t.ID, label, tone) {
		ApplyTheme(u, t.ID)
	}
	if confirming {
		if action(1, "theme:delete-cancel:"+t.ID, "Cancelar", ui.Line) {
			u.ThemeUI.DeleteID = ""
			u.Message = ""
			g.Execute(op.InvalidateCmd{})
		}
	} else if action(1, "theme:dup:"+t.ID, "Copiar", ui.SurfaceRaised()) {
		Open(u, Duplicate(t))
	}
	if !t.BuiltIn {
		if action(2, "theme:edit:"+t.ID, "Editar", ui.SurfaceRaised()) {
			Open(u, t)
		}
		label, tone := "Borrar", ui.Line
		if confirming {
			label = "Confirmar"
			tone = ui.Coral
		}
		if action(3, "theme:delete:"+t.ID, label, tone) {
			DeleteTheme(u, t.ID)
			g.Execute(op.InvalidateCmd{})
		}
	}
}

func nativeThemeField(u *ui.State, g ui.Context, x, y, w, f int, label string) {
	n := &u.ThemeUI
	u.Caption(g, x, y, w, 24, label, ui.Muted)
	inputW := w
	if f >= 1 && f <= 5 {
		inputW -= 42
	}
	u.InputField(g, x, y+26, inputW, 38, 10, &n.Fields[f], "", ui.TypeBody)
	if f >= 1 && f <= 5 {
		ui.FramedBox(g, x+w-34, y+28, 34, 34, ui.RadiusMD, 1, palette.ParseInk(n.Fields[f].Text(), ui.Panel), ui.LineStrong())
	}
}

func ThemeEditorPanel(u *ui.State, g ui.Context, x, y, w, h int) {
	n := &u.ThemeUI
	if u.Button(g, "theme:cancel", x, y, 110, 38, icons.ArrowLeft, "Volver", ui.Line) {
		u.Navigate("Temas")
		return
	}
	label := "Guardar paleta"
	if n.Busy {
		label = "Espera..."
	}
	if u.Button(g, "theme:save", x+w-158, y, 158, 38, icons.Save, label, ui.Coral) && !n.Busy {
		Save(u)
	}
	ui.Area(g, x, y+50, w, h-50, func(g ui.Context) {
		width := w - 14
		material.List(u.Material, &n.EditorList).Layout(g, 4, func(g ui.Context, i int) ui.Dimensions {
			switch i {
			case 0:
				t := n.FieldTheme()
				u.CardTitle(g, 0, 0, width, 30, "Vista previa en vivo")
				preview := image.Rect(0, 34, width, 190)
				drawNativeThemeSample(u, g, preview, t, func(r image.Rectangle) bool {
					path := strings.TrimSpace(n.Fields[6].Text())
					if path != "" && path == n.PreviewPath && n.Preview.Size().X > 0 {
						ui.DrawThemeImage(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), n.Preview)
						return true
					}
					if path == "" {
						return u.DrawThemeStoredImage(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.ThemeImageID(t.BackgroundImage), ui.ThemePreviewSize)
					}
					return false
				})
				return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 200))}
			case 1:
				nativeThemeField(u, g, 0, 0, width, 0, "Nombre del tema")
				return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 76))}
			case 2:
				u.CardTitle(g, 0, 0, width, 30, "Paleta de colores")
				cols := 2
				if width < 520 {
					cols = 1
				}
				labels := []string{"Fondo", "Acento", "Superficie", "Texto", "Texto secundario"}
				cellW := (width - ui.SpaceMD*(cols-1)) / cols
				for j, label := range labels {
					nativeThemeField(u, g, (j%cols)*(cellW+ui.SpaceMD), 34+(j/cols)*74, cellW, j+1, label)
				}
				return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 34+((len(labels)+cols-1)/cols)*74))}
			default:
				u.CardTitle(g, 0, 0, width, 30, "Imagen de fondo")
				nativeThemeField(u, g, 0, 33, width, 6, "Ruta de imagen local")
				cells := geom.ActionCells(image.Rect(0, 105, width, 143), 2, 8)
				if u.PlaybackAction(g, "theme:preview", cells[0], icons.Image, "Previsualizar imagen", ui.SurfaceRaised()) && !n.Busy {
					PreviewThemeImage(u)
				}
				if u.PlaybackAction(g, "theme:clear", cells[1], icons.Minus, "Quitar fondo", ui.Line) && !n.Busy {
					ClearThemeBackground(u)
				}
				u.Caption(g, 0, 146, width, 25, "JPG, PNG o WebP · hasta 8 MB y 16 Mpx.", ui.Muted)
				return ui.Dimensions{Size: image.Pt(ui.Px(g, width), ui.Px(g, 180))}
			}
		})
	})
}
