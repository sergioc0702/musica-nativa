package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func TestGenerateKeepsCatalogueInTestFile(t *testing.T) {
	// The output layout can be tested offline with a single stand-in glyph.
	dir := t.TempDir()
	font := filepath.Join(dir, "font.ttf")
	points := filepath.Join(dir, "points.json")
	out := filepath.Join(dir, "icons_gen.go")
	if err := os.WriteFile(font, goregular.TTF, 0o600); err != nil {
		t.Fatal(err)
	}
	codes := make(map[string]int)
	for _, glyph := range catalogue {
		codes[glyph.slug] = 'A'
	}
	data, err := json.Marshal(codes)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(points, data, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := generate(font, points, out); err != nil {
		t.Fatal(err)
	}
	production, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(production, []byte("var all =")) {
		t.Fatal("production icons include the test catalogue")
	}
	index, err := os.ReadFile(filepath.Join(dir, "icons_gen_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, glyph := range catalogue {
		if !bytes.Contains(production, []byte("var "+glyph.name+" = []byte{")) ||
			!bytes.Contains(index, []byte(`"`+glyph.name+`":`)) {
			t.Errorf("%s missing from generated icons or test catalogue", glyph.name)
		}
	}
}
