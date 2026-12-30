// Package architecture checks the boundaries of the native application.
package architecture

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

const module = "musica-nativa/internal/"

// Check source files rather than build output, including platform-specific files.
// Integration tests can wire both sides together, production code cannot.
func TestLayerBoundaries(t *testing.T) {
	for _, layer := range []string{"frontend", "backend", "contract", "domain"} {
		t.Run(layer, func(t *testing.T) {
			checkImports(t, filepath.Join("..", layer), func(_ string, imp string) bool { return !allowed(layer, imp) })
		})
	}
}

func checkImports(t *testing.T, root string, forbidden func(string, string) bool) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if forbidden(filepath.ToSlash(rel), imp) {
				t.Errorf("%s depends on %s", path, imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func allowed(layer, imp string) bool {
	if pkg, ok := strings.CutPrefix(imp, module); ok {
		dep, _, _ := strings.Cut(pkg, "/")
		return dep == layer || dep == "domain" || (layer != "domain" && dep == "contract") || (layer == "frontend" && dep == "branding")
	}
	if strings.HasPrefix(imp, "gioui.org/") || strings.HasPrefix(imp, "golang.org/x/exp/shiny") {
		return layer == "frontend"
	}
	if imp == "database/sql" || strings.HasPrefix(imp, "modernc.org/") || strings.HasPrefix(imp, "github.com/gen2brain/malgo") || strings.HasPrefix(imp, "github.com/gopxl/beep") {
		return layer == "backend"
	}
	if layer == "contract" || layer == "domain" {
		root, _, _ := strings.Cut(imp, "/")
		return !strings.Contains(root, ".") && imp != "os" && imp != "os/exec"
	}
	return true
}

func TestSingleNativeEntryPoint(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, old := range []string{"frontend", "main_gio.go", "internal/core", "internal/gioapp", "build/config.yml"} {
		if _, err := os.Stat(filepath.Join(root, old)); !os.IsNotExist(err) {
			t.Errorf("unexpected legacy path %s", old)
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "github.com/wailsapp/") {
		t.Error("legacy web module still required")
	}
}
