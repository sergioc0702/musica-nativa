package gioapp

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestNativeArchitectureBoundaries(t *testing.T) {
	const app = "musica-nativa/internal/gioapp"
	const core = "musica-nativa/internal/core"
	const themes = "musica-nativa/internal/themes"
	for _, area := range []struct {
		dir       string
		forbidden func(rel, imp string) bool
	}{
		{"geometry", func(_, p string) bool { return strings.Contains(strings.Split(p, "/")[0], ".") }},
		{"animation", func(_, p string) bool { return strings.Contains(strings.Split(p, "/")[0], ".") }},
		{"../themes", func(rel, p string) bool {
			if strings.HasPrefix(p, core) || strings.HasPrefix(p, "musica-nativa/internal/library") {
				return true
			}
			if strings.HasPrefix(p, app) && p != app+"/geometry" {
				return true
			}
			native := strings.Contains(rel, "/gio/") || strings.HasPrefix(rel, "identity/") || strings.HasPrefix(rel, "visual/")
			return !native && (strings.HasPrefix(p, "gioui.org/") || strings.HasPrefix(p, "golang.org/x/exp/shiny") || strings.HasPrefix(p, app))
		}},
		{"../core", func(rel, p string) bool {
			if strings.HasPrefix(p, app) || strings.HasPrefix(p, "gioui.org/") || strings.HasPrefix(p, themes+"/identity") || strings.Contains(p, themes+"/") && strings.HasSuffix(p, "/gio") {
				return true
			}
			return strings.Contains(rel, "/") && p == core
		}},
		{"../updater", func(_, p string) bool { return strings.HasPrefix(p, app) || strings.HasPrefix(p, "gioui.org/") }},
	} {
		err := filepath.WalkDir(area.dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, e := filepath.Rel(area.dir, path)
			if e != nil {
				return e
			}
			f, e := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if e != nil {
				return e
			}
			for _, spec := range f.Imports {
				p, e := strconv.Unquote(spec.Path.Value)
				if e != nil {
					return e
				}
				if area.forbidden(filepath.ToSlash(rel), p) {
					t.Errorf("%s cannot depend on %s", path, p)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestProjectHasOnlyNativeEdition(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, old := range []string{"frontend", "main_gio.go", "internal/core/host_wails.go", "internal/core/wails_entry.go", "build/config.yml"} {
		if _, err := os.Stat(filepath.Join(root, old)); !os.IsNotExist(err) {
			t.Errorf("legacy build path still present: %s (%v)", old, err)
		}
	}
	module, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(module), "github.com/wailsapp/") {
		t.Fatal("legacy web module still required")
	}
}
