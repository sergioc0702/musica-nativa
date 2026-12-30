package window

import (
	"errors"
	"image"
	"strings"
	"testing"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func TestStartupDisplaysLibraryError(t *testing.T) {
	b := session.New(nil)
	u := ui.New(b)
	b.Errors <- errors.New("perfil de prueba ilegible")
	Drain(u)
	var ops op.Ops
	var router input.Router
	draw(u, layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(960, 600))})
	router.Frame(&ops)
	var labels []string
	for _, node := range router.AppendSemantics(nil) {
		if strings.Contains(node.Desc.Label, "perfil de prueba ilegible") {
			return
		}
		labels = append(labels, node.Desc.Label)
	}
	t.Fatalf("startup error missing from view: %q", labels)
}
