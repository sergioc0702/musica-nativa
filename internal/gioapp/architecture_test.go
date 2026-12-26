//go:build gio

package gioapp

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Keep layout calculations independent of the renderer and audio engine.
// Keep typography/semantic icons independent of the renderer's UI state.
func TestNativeArchitectureBoundaries(t *testing.T) {
	for _, area := range []struct {
		dir       string
		forbidden func(string) bool
	}{
		{"geometry", func(p string) bool { return strings.Contains(strings.Split(p, "/")[0], ".") }},
		{"identity", func(p string) bool {
			return strings.HasPrefix(p, "musica-nativa/internal/core") || strings.HasPrefix(p, "musica-nativa/internal/library") || strings.HasPrefix(p, "musica-nativa/internal/gioapp")
		}},
		{"../core", func(p string) bool { return strings.HasPrefix(p, "musica-nativa/internal/gioapp") }},
	} {
		entries, err := os.ReadDir(area.dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(area.dir, e.Name()), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range f.Imports {
				p, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if area.forbidden(p) {
					t.Errorf("%s/%s cannot depend on %s", area.dir, e.Name(), p)
				}
			}
		}
	}
}
