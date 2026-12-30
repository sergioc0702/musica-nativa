package architecture

import (
	"strings"
	"testing"
)

func TestNativeArchitectureBoundaries(t *testing.T) {
	const app = "musica-nativa/internal/frontend"
	const backend = "musica-nativa/internal/backend"

	standardOnly := func(_, path string) bool {
		root, _, _ := strings.Cut(path, "/")
		return root == "musica-nativa" || strings.Contains(root, ".")
	}
	for _, area := range []struct {
		dir       string
		forbidden func(rel, imp string) bool
	}{
		{"../domain/lyrics", standardOnly},
		{"../backend/queue", func(rel, p string) bool { return p != "musica-nativa/internal/domain/playback" && standardOnly(rel, p) }},
		{"../domain/collection", func(rel, p string) bool { return p != "musica-nativa/internal/domain/library" && standardOnly(rel, p) }},
		{"../frontend/geometry", standardOnly},
		{"../frontend/animation", standardOnly},
		{"../backend", func(rel, p string) bool {
			// A backend adapter must never depend on the application service.
			return strings.Contains(rel, "/") && p == backend
		}},
		{"../frontend/themes", func(rel, p string) bool {
			return p == app || strings.HasPrefix(p, module+"domain/library") || strings.HasPrefix(p, module+"contract")
		}},
	} {
		checkImports(t, area.dir, area.forbidden)
	}
}
