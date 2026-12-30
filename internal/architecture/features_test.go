package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

// The composition roots wire features together. UI drawing and direct queries
// belong in the packages that own those operations.
func TestFeatureOwnership(t *testing.T) {
	for _, layer := range []string{"frontend", "backend"} {
		t.Run(layer, func(t *testing.T) {
			checkImports(t, filepath.Join("..", layer), func(path, imp string) bool {
				if strings.Contains(path, "/") {
					return false
				}
				switch layer {
				case "frontend":
					return strings.HasPrefix(imp, "gioui.org/") || strings.HasPrefix(imp, module+"domain/") || strings.HasPrefix(imp, module+"frontend/themes/")
				case "backend":
					return imp == "net/http" || imp == "database/sql" || strings.HasPrefix(imp, module+"backend/queue") || strings.HasPrefix(imp, module+"backend/scanner") || strings.Contains(imp, "smtc-suite-go")
				}
				return false
			})
		})
	}
}
