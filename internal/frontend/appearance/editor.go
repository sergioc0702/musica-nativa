// Package appearance manages theme selection, editing and previews.
package appearance

import (
	"strings"

	"gioui.org/op/paint"
	"github.com/nfnt/resize"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/standard"
	"musica-nativa/internal/frontend/commands"
	"musica-nativa/internal/frontend/ui"
)

func NewDraft() ui.Theme {
	t := standard.Nocturno()
	t.ID, t.Name, t.BackgroundImage, t.BuiltIn = "", "Mi tema", "", false
	return t
}

func Duplicate(t ui.Theme) ui.Theme {
	name := ui.PaletteName(t)
	t.ID, t.BuiltIn = "", false
	r := []rune(name)
	if len(r) > 26 {
		r = r[:26]
	}
	t.Name = string(r) + " copia"
	return t
}

func Open(u *ui.State, t ui.Theme) {
	if t.BuiltIn {
		t = Duplicate(t)
	}
	u.Navigate("Editar tema")
	u.ThemeUI.SetDraft(t)
}

func ClearThemeBackground(u *ui.State) {
	u.ThemeUI.Fields[6].SetText("")
	u.ThemeUI.Draft.BackgroundImage = ""
	u.ThemeUI.Preview = paint.ImageOp{}
	u.ThemeUI.PreviewPath = ""
	u.Message = "Fondo retirado del borrador. Guarda el tema para confirmar."
}

func sendThemeJob(u *ui.State, kind string, task func(ui.Service) ui.ThemeResult) {
	x := &u.ThemeUI
	if x.Busy {
		return
	}
	gen := x.Generation
	results, stop := x.Results, u.Stop
	select {
	case u.Jobs <- func(s ui.Service) error {
		r := task(s)
		r.Generation, r.Kind = gen, kind
		select {
		case results <- r:
		case <-stop:
		}
		if r.Err == nil && kind == "save" {
			u.Reload()
		}
		return nil
	}:
		x.Busy = true
	default:
		u.Message = "Espera un momento"
	}
}

func PreviewThemeImage(u *ui.State) {
	path := strings.TrimSpace(u.ThemeUI.Fields[6].Text())
	if path == "" {
		u.Message = "Pega la ruta de una imagen local"
		return
	}
	sendThemeJob(u, "preview", func(s ui.Service) ui.ThemeResult {
		im, err := s.PreviewBackground(path)
		r := ui.ThemeResult{Path: path, Err: err}
		if err == nil {
			im = resize.Thumbnail(ui.ThemePreviewSize, ui.ThemePreviewSize, im, resize.Bilinear)
			r.Preview = paint.NewImageOp(im)
		}
		return r
	})
}

func Save(u *ui.State) {
	t, err := themes.ValidateDraft(u.ThemeUI.FieldTheme())
	if err != nil {
		u.Message = err.Error()
		return
	}
	path := u.ThemeUI.Fields[6].Text()
	sendThemeJob(u, "save", func(s ui.Service) ui.ThemeResult {
		t, err := s.SaveThemeDraft(t, path)
		return ui.ThemeResult{Theme: t, Err: err}
	})
}

func AcceptResult(u *ui.State, r ui.ThemeResult) {
	x := &u.ThemeUI
	if r.Generation != x.Generation {
		return
	}
	x.Busy = false
	if u.Page != "Editar tema" {
		return
	}
	if r.Err != nil {
		u.Message = r.Err.Error()
		return
	}
	if r.Kind == "preview" {
		x.Preview, x.PreviewPath = r.Preview, r.Path
		u.Message = "Imagen válida. Guarda el tema para conservarla."
	} else if r.Kind == "save" {
		u.Navigate("Temas")
		u.Message = "Paleta guardada. Pulsa Usar para aplicarla."
	}
}

func DeleteTheme(u *ui.State, id string) {
	for _, t := range u.Library.Themes {
		if t.ID != id {
			continue
		}
		if t.BuiltIn {
			u.Message = "Los temas incluidos no se pueden borrar"
			return
		}
		if u.ThemeUI.DeleteID != id {
			u.ThemeUI.DeleteID = id
			u.Message = "Pulsa Confirmar para eliminar " + t.Name + "."
			return
		}
		u.ThemeUI.DeleteID = ""
		commands.ChangeLibrary(u, func(s ui.Service) error { _, err := s.DeleteTheme(id); return err })
		u.Message = "Eliminando tema..."
		return
	}
}

func ApplyTheme(u *ui.State, id string) {
	u.ThemeUI.DeleteID = ""
	commands.ChangeLibrary(u, func(s ui.Service) error { return s.ApplyTheme(id) })
	u.Message = "Aplicando paleta..."
}

func ThemeByID(u *ui.State, id string) (ui.Theme, bool) {
	for _, t := range u.Library.Themes {
		if t.ID == id {
			return t, true
		}
	}
	return ui.Theme{}, false
}
