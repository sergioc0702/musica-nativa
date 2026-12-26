//go:build !wails

package gioapp

import (
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	"strings"
)

// A small native preview of the real palette; no separate renderer or full
// background texture is kept for inactive themes.
func (u *ui) drawNativeThemeSample(g ctx, r image.Rectangle, t Theme, backdrop func(image.Rectangle) bool) {
	// Inactive theme previews use their own family, not the active theme's
	// corner policy.
	box := func(g ctx, x, y, w, h, radius int, c ink) {
		rawBox(g, x, y, w, h, nativeDesignRadius(t.Design, radius), c)
	}
	b, s, f, m, a := nativeThemePalette(t)
	if nativeUsesAurora(t) {
		nativeDrawAuroraGradient(g, r, radiusMD, true, nativeAuroraBackdrop)
	} else {
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusMD, b)
	}
	if backdrop != nil && backdrop(r) {
		shade := b
		shade.A = 155
		box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusMD, shade)
	}
	if nativeUsesVaporwave(t) {
		u.drawVaporwaveThemeSample(g, r, t)
		return
	}
	if nativeUsesMixtape(t) {
		u.drawMixtapeThemeSample(g, r, t)
		return
	}
	if nativeUsesTerminal(t) {
		u.drawFichaThemeSample(g, r, b, s, f, m, a)
		return
	}
	inset := 8
	left := min(124, max(42, r.Dx()/5))
	box(g, r.Min.X+inset, r.Min.Y+inset, left, r.Dy()-2*inset, radiusSM, s)
	box(g, r.Min.X+inset+8, r.Min.Y+inset+7, min(24, left-16), 8, radiusXS, a)
	for i := 0; i < 3; i++ {
		box(g, r.Min.X+inset+8, r.Min.Y+inset+24+i*15, left-16, 5, radiusXS, blendTheme(s, m, 35))
	}
	mainX := r.Min.X + left + 2*inset
	mainW := r.Max.X - mainX - inset
	right := 0
	if r.Dx() >= 520 {
		right = min(160, r.Dx()/5)
		mainW -= right + inset
		rx := mainX + mainW + inset
		box(g, rx, r.Min.Y+inset, right, r.Dy()-2*inset, radiusSM, s)
		cover := min(right-16, r.Dy()-54)
		box(g, rx+(right-cover)/2, r.Min.Y+inset+7, cover, cover, radiusSM, blendTheme(s, a, 40))
		box(g, rx+8, r.Max.Y-32, right-16, 6, radiusXS, f)
		box(g, rx+8, r.Max.Y-20, (right-16)*2/3, 4, radiusXS, m)
	}
	box(g, mainX, r.Min.Y+inset, mainW, 15, radiusXS, s)
	box(g, mainX+5, r.Min.Y+inset+5, mainW/2, 5, radiusXS, m)
	cardY := r.Min.Y + 28
	cardH := r.Max.Y - cardY - 26
	if nativeUsesAurora(t) {
		nativeDrawAuroraGradient(g, image.Rect(mainX, cardY, mainX+mainW, cardY+cardH), radiusSM, true, nativeAuroraHero)
	} else if nativeUsesBrutalista(t) {
		box(g, mainX, cardY, mainW, cardH, 0, s)
		box(g, mainX, cardY, mainW*58/100, cardH, 0, a)
	} else {
		box(g, mainX, cardY, mainW, cardH, radiusSM, s)
	}
	title, tone, titleW := "Tu música", f, max(1, mainW-16)
	if nativeUsesBrutalista(t) {
		title, tone, titleW = "TU MÚSICA", onAccent(a), max(1, mainW*58/100-16)
	}
	u.text(g, mainX+8, cardY+3, titleW, 26, title, nativeTextStyle{Size: typeUI, Color: tone, Bold: true})
	buttonColor := a
	if nativeUsesBrutalista(t) {
		buttonColor = onAccent(a)
	}
	box(g, mainX+8, cardY+cardH-14, min(54, mainW-16), 8, radiusXS, buttonColor)
	art := min(cardH-16, mainW/4)
	if mainW > 160 && art >= 26 {
		ax := mainX + mainW - art - 8
		box(g, ax, cardY+8, art, art, radiusMD, blendTheme(s, a, 28))
		box(g, ax+art/5, cardY+8+art/3, art*3/5, art/8, radiusXS, a)
		box(g, ax+art/5, cardY+8+art/2, art*3/5, art/8, radiusXS, blendTheme(a, f, 20))
	}
	box(g, mainX, r.Max.Y-21, mainW, 13, radiusSM, s)
	box(g, mainX+6, r.Max.Y-16, max(1, (mainW-12)*2/3), 3, radiusPill, a)
}
func (u *ui) themeListPanel(g ctx, x, y, w, h int) {
	if u.button(g, "theme:settings", x, y, 112, 38, icons.ArrowLeft, "Temas", line) {
		u.navigate("Diseños")
		return
	}
	design := u.activeNativeTheme().Design
	palettes := nativePalettesForDesign(u.library.Themes, design)
	u.caption(g, x+126, y, w-300, 38, "Solo paletas de "+nativeDesignName(design), muted)
	if u.button(g, "theme:new", x+w-152, y, 152, 38, icons.Plus, "Crear paleta", coral) {
		u.openNativeTheme(u.newNativePaletteDraft())
		return
	}
	area(g, x, y+50, w, h-50, func(g ctx) {
		width := w - 14
		cols, cw := geom.ThemeGridGeometry(width)
		rows := (len(palettes) + cols - 1) / cols
		material.List(u.th, &u.themeUI.list).Layout(g, rows, func(g ctx, row int) dim {
			for i := row * cols; i < min(len(palettes), (row+1)*cols); i++ {
				xx := (i % cols) * (cw + spaceMD)
				u.nativeThemeCard(g, xx, 0, cw, palettes[i])
			}
			return dim{Size: image.Pt(px(g, width), px(g, 240))}
		})
	})
}
func (u *ui) nativeThemeCard(g ctx, x, y, w int, t Theme) {
	q := geom.ThemeCardGeometry(w, !t.BuiltIn)
	origin := image.Pt(x, y)
	chosen := t.ID == u.library.ActiveTheme
	fill, border := panel, line
	if chosen {
		fill = blendTheme(panel, coral, 5)
		border = accentBorder()
	}
	framedBox(g, x, y, w, q.Card.Dy(), radiusXL, 1, fill, border)
	pr := q.Preview.Add(origin)
	u.drawNativeThemeSample(g, pr, t, func(r image.Rectangle) bool {
		if !chosen {
			return false
		}
		return u.drawThemeStoredImage(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nativeThemeImageID(t.BackgroundImage), nativeThemePreviewSize)
	})
	r := q.Copy.Add(origin)
	nameW := r.Dx()
	if chosen {
		nameW -= 88
	}
	u.cardTitle(g, r.Min.X, r.Min.Y, nameW, 28, nativePaletteName(t))
	if chosen {
		box(g, r.Max.X-82, r.Min.Y+2, 82, 25, radiusPill, active)
		u.playbackAlignedText(g, r.Max.X-82, r.Min.Y+2, 82, 25, "EN USO", nativeTextStyle{Size: typeMicro, Color: coral, Bold: true, Align: text.Middle})
	}
	status := "Paleta personalizada"
	if t.BuiltIn {
		status = "Paleta incluida"
	}
	if t.BackgroundImage != "" {
		status += " · Fondo local"
	}
	confirming := u.themeUI.deleteID == t.ID && !t.BuiltIn
	if confirming {
		status = "¿Eliminar esta paleta? Confirma o cancela."
	}
	u.caption(g, r.Min.X, r.Min.Y+28, r.Dx(), 23, status, muted)
	_, _, _, _, accent := nativeThemePalette(t)
	if !confirming {
		box(g, r.Max.X-16, r.Min.Y+35, 14, 14, radiusSM, accent)
	}
	action := func(i int, id, label string, tone ink) bool {
		return u.playbackAction(g, id, q.Actions[i].Add(origin), nil, label, tone)
	}
	label, tone := "Usar", surfaceRaised()
	if chosen {
		label = "En uso"
		tone = active
	}
	if action(0, "theme:apply:"+t.ID, label, tone) {
		u.applyNativeTheme(t.ID)
	}
	if confirming {
		if action(1, "theme:delete-cancel:"+t.ID, "Cancelar", line) {
			u.themeUI.deleteID = ""
			u.msg = ""
			g.Execute(op.InvalidateCmd{})
		}
	} else if action(1, "theme:dup:"+t.ID, "Copiar", surfaceRaised()) {
		u.openNativeTheme(duplicateNativeTheme(t))
	}
	if !t.BuiltIn {
		if action(2, "theme:edit:"+t.ID, "Editar", surfaceRaised()) {
			u.openNativeTheme(t)
		}
		label, tone := "Borrar", line
		if confirming {
			label = "Confirmar"
			tone = coral
		}
		if action(3, "theme:delete:"+t.ID, label, tone) {
			u.deleteNativeTheme(t.ID)
			g.Execute(op.InvalidateCmd{})
		}
	}
}
func (u *ui) nativeThemeField(g ctx, x, y, w, f int, label string) {
	n := &u.themeUI
	u.caption(g, x, y, w, 24, label, muted)
	inputW := w
	if f >= 1 && f <= 5 {
		inputW -= 42
	}
	u.inputField(g, x, y+26, inputW, 38, 10, &n.fields[f], "", typeBody)
	if f >= 1 && f <= 5 {
		framedBox(g, x+w-34, y+28, 34, 34, radiusMD, 1, parseInk(n.fields[f].Text(), panel), lineStrong())
	}
}
func (u *ui) themeEditorPanel(g ctx, x, y, w, h int) {
	n := &u.themeUI
	if u.button(g, "theme:cancel", x, y, 110, 38, icons.ArrowLeft, "Volver", line) {
		u.navigate("Temas")
		return
	}
	label := "Guardar paleta"
	if n.busy {
		label = "Espera..."
	}
	if u.button(g, "theme:save", x+w-158, y, 158, 38, icons.Save, label, coral) && !n.busy {
		u.saveNativeTheme()
	}
	area(g, x, y+50, w, h-50, func(g ctx) {
		width := w - 14
		material.List(u.th, &n.editorList).Layout(g, 4, func(g ctx, i int) dim {
			switch i {
			case 0:
				t := n.fieldTheme()
				u.cardTitle(g, 0, 0, width, 30, "Vista previa en vivo")
				preview := image.Rect(0, 34, width, 190)
				u.drawNativeThemeSample(g, preview, t, func(r image.Rectangle) bool {
					path := strings.TrimSpace(n.fields[6].Text())
					if path != "" && path == n.previewPath && n.preview.Size().X > 0 {
						drawNativeThemeImage(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), n.preview)
						return true
					}
					if path == "" {
						return u.drawThemeStoredImage(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nativeThemeImageID(t.BackgroundImage), nativeThemePreviewSize)
					}
					return false
				})
				return dim{Size: image.Pt(px(g, width), px(g, 200))}
			case 1:
				u.nativeThemeField(g, 0, 0, width, 0, "Nombre del tema")
				return dim{Size: image.Pt(px(g, width), px(g, 76))}
			case 2:
				u.cardTitle(g, 0, 0, width, 30, "Paleta de colores")
				cols := 2
				if width < 520 {
					cols = 1
				}
				labels := []string{"Fondo", "Acento", "Superficie", "Texto", "Texto secundario"}
				cellW := (width - spaceMD*(cols-1)) / cols
				for j, label := range labels {
					u.nativeThemeField(g, (j%cols)*(cellW+spaceMD), 34+(j/cols)*74, cellW, j+1, label)
				}
				return dim{Size: image.Pt(px(g, width), px(g, 34+((len(labels)+cols-1)/cols)*74))}
			default:
				u.cardTitle(g, 0, 0, width, 30, "Imagen de fondo")
				u.nativeThemeField(g, 0, 33, width, 6, "Ruta de imagen local")
				cells := geom.ActionCells(image.Rect(0, 105, width, 143), 2, 8)
				if u.playbackAction(g, "theme:preview", cells[0], icons.Image, "Previsualizar imagen", surfaceRaised()) && !n.busy {
					u.previewNativeThemeImage()
				}
				if u.playbackAction(g, "theme:clear", cells[1], icons.Minus, "Quitar fondo", line) && !n.busy {
					u.clearNativeThemeBackground()
				}
				u.caption(g, 0, 146, width, 25, "JPG, PNG o WebP · hasta 8 MB y 16 Mpx.", muted)
				return dim{Size: image.Pt(px(g, width), px(g, 180))}
			}
		})
	})
}
