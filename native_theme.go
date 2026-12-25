//go:build gio

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/nfnt/resize"
)

const (
	nativeThemeBackgroundSize = 1280
	nativeThemePreviewSize    = 384
	maxNativeThemeBytes       = 8 * 1024 * 1024
)

type nativeThemeUI struct {
	draft            Theme
	fields           [7]widget.Editor // name, five RGB colors, local image path
	list, editorList widget.List
	deleteID         string
	results          chan nativeThemeResult
	generation       uint64
	busy             bool
	preview          paint.ImageOp
	previewPath      string
}

type nativeThemeResult struct {
	gen     uint64
	kind    string
	theme   Theme
	preview paint.ImageOp
	path    string
	err     error
}

func (x *nativeThemeUI) init() {
	x.list.Axis = layout.Vertical
	x.editorList.Axis = layout.Vertical
	for i := range x.fields {
		x.fields[i].SingleLine = true
	}
	x.results = make(chan nativeThemeResult, 4)
}

func (x *nativeThemeUI) abandon() {
	x.generation++
	x.busy = false
	x.preview = paint.ImageOp{}
	x.previewPath = ""
}

func (x *nativeThemeUI) setDraft(t Theme) {
	x.abandon()
	x.draft = t
	for i, v := range []string{t.Name, t.Background, t.Accent, t.Surface, t.Text, t.Muted, ""} {
		x.fields[i].SetText(v)
	}
	x.editorList.ScrollTo(0)
}

func (x *nativeThemeUI) fieldTheme() Theme {
	t := x.draft
	t.Name = x.fields[0].Text()
	t.Background = x.fields[1].Text()
	t.Accent = x.fields[2].Text()
	t.Surface = x.fields[3].Text()
	t.Text = x.fields[4].Text()
	t.Muted = x.fields[5].Text()
	return t
}

func (x *nativeThemeUI) focused(g ctx) bool {
	for i := range x.fields {
		if g.Focused(&x.fields[i]) {
			return true
		}
	}
	return false
}

func newNativeThemeDraft() Theme {
	t := builtInThemes()[0]
	t.ID, t.Name, t.BackgroundImage, t.BuiltIn = "", "Mi tema", "", false
	return t
}

func duplicateNativeTheme(t Theme) Theme {
	t.ID, t.BuiltIn = "", false
	r := []rune(t.Name)
	if len(r) > 26 {
		r = r[:26]
	}
	t.Name = string(r) + " copia"
	return t
}

func validateNativeTheme(t Theme) (Theme, error) {
	if t.BuiltIn {
		return Theme{}, fmt.Errorf("los temas incluidos no se pueden sobrescribir")
	}
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" || utf8.RuneCountInString(t.Name) > 32 {
		return Theme{}, fmt.Errorf("escribe un nombre de 1 a 32 caracteres")
	}
	for _, c := range []*string{&t.Background, &t.Accent, &t.Surface, &t.Text, &t.Muted} {
		v := strings.ToLower(strings.TrimSpace(*c))
		if len(v) != 7 || v[0] != '#' {
			return Theme{}, fmt.Errorf("usa colores de seis dígitos, por ejemplo #121214")
		}
		if _, err := hex.DecodeString(v[1:]); err != nil {
			return Theme{}, fmt.Errorf("color no válido: %s", v)
		}
		*c = v
	}
	return t, nil
}

// Only decode user-selected local files; the same byte and pixel bounds apply
// regardless of their extension. The background worker stores the original
// validated data using the existing deduplicating artwork table.
func readNativeThemeImage(path string) ([]byte, string, image.Image, error) {
	path = strings.Trim(strings.TrimSpace(path), `"`)
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) {
		return nil, "", nil, fmt.Errorf("pega una ruta absoluta a una imagen local")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", nil, err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		return nil, "", nil, err
	}
	if !stat.Mode().IsRegular() || stat.Size() > maxNativeThemeBytes {
		return nil, "", nil, fmt.Errorf("la imagen debe ser un archivo de hasta 8 MB")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxNativeThemeBytes+1))
	if err != nil {
		return nil, "", nil, err
	}
	if len(data) > maxNativeThemeBytes {
		return nil, "", nil, fmt.Errorf("la imagen supera 8 MB")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") {
		return nil, "", nil, fmt.Errorf("elige una imagen JPG, PNG o WebP válida")
	}
	if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width) > maxArtworkThumbnailPixels/int64(cfg.Height) {
		return nil, "", nil, fmt.Errorf("la imagen supera 16 millones de píxeles")
	}
	// Fully decode before persistence, rejecting broken/truncated images.
	im, format2, err := image.Decode(bytes.NewReader(data))
	if err != nil || format2 != format {
		return nil, "", nil, fmt.Errorf("la imagen no se pudo decodificar")
	}
	return data, format, im, nil
}

func persistNativeTheme(s *LibraryService, t Theme, path string) (Theme, error) {
	t, err := validateNativeTheme(t)
	if err != nil {
		return Theme{}, err
	}
	if strings.TrimSpace(path) != "" {
		data, format, _, err := readNativeThemeImage(path)
		if err != nil {
			return Theme{}, err
		}
		t.BackgroundImage = "data:image/" + format + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	r, err := s.SaveTheme(t)
	return r.Theme, err
}

func nativeThemeImageID(url string) string {
	id, ok := strings.CutPrefix(url, artworkPathPrefix)
	if !ok || len(id) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(id); err != nil {
		return ""
	}
	return id
}

func (u *ui) activeNativeTheme() Theme {
	for _, t := range u.library.Themes {
		if t.ID == u.library.ActiveTheme {
			return t
		}
	}
	return builtInThemes()[0]
}

func blendTheme(a, b ink, weight int) ink {
	return ink{R: uint8((int(a.R)*(100-weight) + int(b.R)*weight) / 100),
		G: uint8((int(a.G)*(100-weight) + int(b.G)*weight) / 100),
		B: uint8((int(a.B)*(100-weight) + int(b.B)*weight) / 100), A: 255}
}

func nativeThemePalette(t Theme) (background, surface, text, subtle, accent ink) {
	def := builtInThemes()[0]
	return parseInk(t.Background, parseInk(def.Background, rgb(0x121214))),
		parseInk(t.Surface, parseInk(def.Surface, rgb(0x1d1d21))),
		parseInk(t.Text, parseInk(def.Text, rgb(0xf4f4f6))),
		parseInk(t.Muted, parseInk(def.Muted, rgb(0xa1a1aa))),
		parseInk(t.Accent, parseInk(def.Accent, rgb(0xff7a59)))
}

func (u *ui) refreshNativeThemePalette() {
	t := u.activeNativeTheme()
	bg, panel, fg, muted, coral = nativeThemePalette(t)
	line = blendTheme(panel, fg, 10)
	active = blendTheme(panel, coral, 30)
	if u.th != nil {
		u.th.Palette = material.Palette{Bg: bg, Fg: fg, ContrastBg: coral, ContrastFg: bg}
	}
	// Release old full-size backgrounds when a theme changes or is cleared.
	want := nativeThemeImageID(t.BackgroundImage)
	for i := len(u.fifo) - 1; i >= 0; i-- {
		k := u.fifo[i]
		if k.size == nativeThemeBackgroundSize && k.id != want {
			delete(u.cache, k)
			u.fifo = append(u.fifo[:i], u.fifo[i+1:]...)
		}
	}
}

func (u *ui) drawNativeThemeBackground(g ctx, x, y, w, h int) {
	id := nativeThemeImageID(u.activeNativeTheme().BackgroundImage)
	if u.drawThemeStoredImage(g, x, y, w, h, id, nativeThemeBackgroundSize) {
		// Keep text legible while leaving a visible backdrop on the center pane.
		shade := bg
		shade.A = 168
		box(g, x, y, w, h, 0, shade)
	}
}

func (u *ui) drawThemeStoredImage(g ctx, x, y, w, h int, id string, size int) bool {
	if id == "" {
		return false
	}
	k := coverKey{id, size}
	if im, ok := u.cache[k]; ok {
		if im.Size().X == 0 {
			return false
		}
		drawNativeThemeImage(g, x, y, w, h, im)
		return true
	}
	if !u.pending[k] {
		select {
		case u.images <- k:
			u.pending[k] = true
		default:
		}
	}
	return false
}

func drawNativeThemeImage(g ctx, x, y, w, h int, im paint.ImageOp) {
	area(g, x, y, w, h, func(g ctx) { widget.Image{Src: im, Fit: widget.Cover, Position: layout.Center}.Layout(g) })
}

func (u *ui) openNativeTheme(t Theme) {
	if t.BuiltIn {
		t = duplicateNativeTheme(t)
	}
	u.navigate("Editar tema")
	u.themeUI.setDraft(t)
}

func (u *ui) clearNativeThemeBackground() {
	u.themeUI.fields[6].SetText("")
	u.themeUI.draft.BackgroundImage = ""
	u.themeUI.preview = paint.ImageOp{}
	u.themeUI.previewPath = ""
	u.msg = "Fondo retirado del borrador. Guarda el tema para confirmar."
}

func (u *ui) sendThemeJob(kind string, task func(*LibraryService) nativeThemeResult) {
	x := &u.themeUI
	if x.busy {
		return
	}
	gen := x.generation
	results, stop := x.results, u.stop
	select {
	case u.jobs <- func(s *LibraryService) error {
		r := task(s)
		r.gen, r.kind = gen, kind
		select {
		case results <- r:
		case <-stop:
		}
		if r.err == nil && kind == "save" {
			u.reload()
		}
		return nil
	}:
		x.busy = true
	default:
		u.msg = "Espera un momento"
	}
}

func (u *ui) previewNativeThemeImage() {
	path := strings.TrimSpace(u.themeUI.fields[6].Text())
	if path == "" {
		u.msg = "Pega la ruta de una imagen local"
		return
	}
	u.sendThemeJob("preview", func(_ *LibraryService) nativeThemeResult {
		_, _, im, err := readNativeThemeImage(path)
		r := nativeThemeResult{path: path, err: err}
		if err == nil {
			im = resize.Thumbnail(nativeThemePreviewSize, nativeThemePreviewSize, im, resize.Bilinear)
			r.preview = paint.NewImageOp(im)
		}
		return r
	})
}

func (u *ui) saveNativeTheme() {
	t, err := validateNativeTheme(u.themeUI.fieldTheme())
	if err != nil {
		u.msg = err.Error()
		return
	}
	path := u.themeUI.fields[6].Text()
	u.sendThemeJob("save", func(s *LibraryService) nativeThemeResult {
		t, err := persistNativeTheme(s, t, path)
		return nativeThemeResult{theme: t, err: err}
	})
}

func (u *ui) acceptNativeThemeResult(r nativeThemeResult) {
	x := &u.themeUI
	if r.gen != x.generation {
		return
	}
	x.busy = false
	if u.page != "Editar tema" {
		return
	}
	if r.err != nil {
		u.msg = r.err.Error()
		return
	}
	if r.kind == "preview" {
		x.preview, x.previewPath = r.preview, r.path
		u.msg = "Imagen válida. Guarda el tema para conservarla."
	} else if r.kind == "save" {
		u.navigate("Temas")
		u.msg = "Tema guardado. Pulsa Usar para aplicarlo."
	}
}

func (u *ui) deleteNativeTheme(id string) {
	for _, t := range u.library.Themes {
		if t.ID != id {
			continue
		}
		if t.BuiltIn {
			u.msg = "Los temas incluidos no se pueden borrar"
			return
		}
		if u.themeUI.deleteID != id {
			u.themeUI.deleteID = id
			u.msg = "Pulsa Confirmar para eliminar " + t.Name + "."
			return
		}
		u.themeUI.deleteID = ""
		u.changeLibrary(func(s *LibraryService) error { _, err := s.DeleteTheme(id); return err })
		u.msg = "Eliminando tema..."
		return
	}
}

func (u *ui) applyNativeTheme(id string) {
	u.themeUI.deleteID = ""
	u.changeLibrary(func(s *LibraryService) error { return s.ApplyTheme(id) })
	u.msg = "Aplicando tema..."
}

func (u *ui) themeListPanel(g ctx, x, y, w, h int) {
	if u.button(g, "theme:settings", x, y, 110, 38, nil, "Ajustes", line) {
		u.navigate("Ajustes")
	}
	if u.button(g, "theme:new", x+w-153, y, 153, 38, nil, "Crear tema", coral) {
		u.openNativeTheme(newNativeThemeDraft())
	}
	area(g, x, y+50, w, h-50, func(g ctx) {
		material.List(u.th, &u.themeUI.list).Layout(g, len(u.library.Themes), func(g ctx, i int) dim {
			t := u.library.Themes[i]
			width := w - 14
			border := line
			if t.ID == u.library.ActiveTheme {
				border = accentBorder()
			}
			framedBox(g, 0, 2, width, 72, radiusMD, 1, panel, border)
			tbg, ts, tf, _, ta := nativeThemePalette(t)
			box(g, 9, 10, 74, 53, 6, tbg)
			if t.ID == u.library.ActiveTheme {
				_ = u.drawThemeStoredImage(g, 9, 10, 74, 53, nativeThemeImageID(t.BackgroundImage), nativeThemePreviewSize)
			}
			box(g, 14, 16, 25, 41, 4, ts)
			box(g, 43, 16, 35, 7, 3, ta)
			box(g, 43, 26, 29, 5, 2, tf)
			status := "Personalizado"
			if t.BuiltIn {
				status = "Incluido"
			}
			if t.ID == u.library.ActiveTheme {
				status += " · En uso"
			}
			actions := 2
			if !t.BuiltIn {
				actions = 4
			}
			buttonW := min(96, (width-175)/actions)
			nameW := width - 102 - actions*(buttonW+5) - 5
			u.text(g, 95, 7, nameW, 30, t.Name, nativeTextStyle{Size: typeBody, Color: fg, Bold: true})
			u.text(g, 95, 34, nameW, 25, status, nativeTextStyle{Size: typeCaption, Color: muted})
			bx := width - actions*(buttonW+5) - 4
			applyLabel := "Usar"
			fill := line
			if t.ID == u.library.ActiveTheme {
				applyLabel = "En uso"
				fill = active
			}
			if u.button(g, "theme:apply:"+t.ID, bx, 18, buttonW, 38, nil, applyLabel, fill) {
				u.applyNativeTheme(t.ID)
			}
			bx += buttonW + 5
			if u.button(g, "theme:dup:"+t.ID, bx, 18, buttonW, 38, nil, "Copiar", line) {
				u.openNativeTheme(duplicateNativeTheme(t))
			}
			bx += buttonW + 5
			if !t.BuiltIn {
				if u.button(g, "theme:edit:"+t.ID, bx, 18, buttonW, 38, nil, "Editar", line) {
					u.openNativeTheme(t)
				}
				bx += buttonW + 5
				l := "Borrar"
				if u.themeUI.deleteID == t.ID {
					l = "Confirmar"
				}
				if u.button(g, "theme:delete:"+t.ID, bx, 18, buttonW, 38, nil, l, line) {
					u.deleteNativeTheme(t.ID)
				}
			}
			return dim{Size: image.Pt(px(g, width), px(g, 78))}
		})
	})
}

func (u *ui) themeEditorPanel(g ctx, x, y, w, h int) {
	n := &u.themeUI
	if u.button(g, "theme:cancel", x, y, 105, 38, nil, "Volver", line) {
		u.navigate("Temas")
		return
	}
	s := "Guardar"
	if n.busy {
		s = "Espera..."
	}
	if u.button(g, "theme:save", x+w-145, y, 145, 38, nil, s, coral) && !n.busy {
		u.saveNativeTheme()
	}
	area(g, x, y+48, w, h-48, func(g ctx) {
		material.List(u.th, &n.editorList).Layout(g, 9, func(g ctx, i int) dim {
			width := w - 15
			if i == 0 {
				t := n.fieldTheme()
				tbg, ts, tf, tm, ta := nativeThemePalette(t)
				box(g, 0, 2, width, 96, 9, tbg)
				path := strings.TrimSpace(n.fields[6].Text())
				if path != "" && path == n.previewPath && n.preview.Size().X > 0 {
					drawNativeThemeImage(g, 0, 2, width, 96, n.preview)
					shade := tbg
					shade.A = 155
					box(g, 0, 2, width, 96, 0, shade)
				} else if path == "" {
					if u.drawThemeStoredImage(g, 0, 2, width, 96, nativeThemeImageID(t.BackgroundImage), nativeThemePreviewSize) {
						shade := tbg
						shade.A = 155
						box(g, 0, 2, width, 96, 0, shade)
					}
				}
				box(g, 12, 12, 54, 72, 6, ts)
				box(g, 22, 25, 34, 8, 4, ta)
				u.text(g, 82, 10, width-98, 32, "Vista previa · "+t.Name, nativeTextStyle{Size: typeSubheading, Color: tf, Bold: true})
				u.text(g, 82, 43, width-98, 28, "Tu música, a tu manera", nativeTextStyle{Size: typeUI, Color: tm})
				box(g, 82, 76, max(22, width-115), 5, 2, ta)
				return dim{Size: image.Pt(px(g, width), px(g, 104))}
			}
			if i <= 7 {
				f := i - 1
				label := []string{"Nombre", "Fondo", "Acento", "Superficie", "Texto", "Texto secundario", "Ruta imagen local"}[f]
				labelW := min(151, width/3)
				u.text(g, 2, 2, labelW-6, 44, label, nativeTextStyle{Size: typeUI, Color: fg, Bold: true})
				u.inputField(g, labelW, 6, width-labelW, 38, 9, &n.fields[f], "", typeUI)
				if f >= 1 && f <= 5 {
					box(g, width-24, 14, 14, 20, 3, parseInk(n.fields[f].Text(), panel))
				}
				return dim{Size: image.Pt(px(g, width), px(g, 50))}
			}
			if u.button(g, "theme:preview", 0, 4, width/2-5, 39, nil, "Previsualizar imagen", line) && !n.busy {
				u.previewNativeThemeImage()
			}
			if u.button(g, "theme:clear", width/2+5, 4, width/2-5, 39, nil, "Quitar fondo", line) && !n.busy {
				u.clearNativeThemeBackground()
			}
			u.text(g, 0, 47, width, 25, "Pega ruta completa (JPG, PNG, WebP · máx. 8 MB / 16 Mpx).", nativeTextStyle{Size: typeMicro, Color: muted})
			return dim{Size: image.Pt(px(g, width), px(g, 77))}
		})
	})
}

func (u *ui) nativeThemeByID(id string) (Theme, bool) {
	for _, t := range u.library.Themes {
		if t.ID == id {
			return t, true
		}
	}
	return Theme{}, false
}
