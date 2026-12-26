//go:build !wails

package gioapp

import (
	"musica-nativa/internal/core"
	"strings"
	"testing"
)

func TestNativeTimingRoundTrip(t *testing.T) {
	d := draftNativeTiming("Texto de prueba\nSegunda línea")
	if len(d) != 2 || d[0].at != -1 {
		t.Fatalf("draft=%+v", d)
	}
	if err := d.mark(0, 0, true, 1000, 10000); err != nil {
		t.Fatal(err)
	}
	if err := d.mark(0, 1, true, 1500, 10000); err != nil {
		t.Fatal(err)
	}
	if err := d.mark(0, 2, true, 1900, 10000); err != nil {
		t.Fatal(err)
	}
	if err := d.mark(1, 0, false, 2300, 10000); err != nil {
		t.Fatal(err)
	}
	text, err := d.serialize(10000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "[00:01.000]<00:01.000>Texto <00:01.500>de <00:01.900>prueba") {
		t.Fatal(text)
	}
	lines, synced := core.NativeParseLyrics(text)
	if !synced || len(lines) != 2 || len(lines[0].Words) != 3 || lines[0].Text != "Texto de prueba" {
		t.Fatalf("roundtrip %+v", lines)
	}
	d.shift(-5000, 10000)
	if d[0].at != 0 || d[0].words[1].at != 500 || d[1].at != 1300 {
		t.Fatalf("shift %+v", d)
	}
}
func TestNativeTimingRejectsIncompleteDisorderedAndOutsideDuration(t *testing.T) {
	d := draftNativeTiming("uno dos\ntres")
	if _, err := d.serialize(5000); err == nil {
		t.Fatal("accepted incomplete")
	}
	_ = d.mark(0, 0, true, 2000, 5000)
	_ = d.mark(1, 0, false, 3000, 5000)
	if _, err := d.serialize(5000); err == nil {
		t.Fatal("accepted partial words")
	}
	_ = d.mark(0, 1, true, 4000, 5000)
	if _, err := d.serialize(5000); err == nil {
		t.Fatal("accepted words past next line")
	}
	if err := d.mark(1, 0, false, 6000, 5000); err == nil {
		t.Fatal("accepted time beyond duration")
	}
	_ = d.mark(0, 1, true, 2500, 5000)
	_ = d.mark(0, 0, false, 1000, 5000)
	if d[0].words[0].at != 1000 || d[0].words[1].at != 1500 {
		t.Fatal("line adjustment did not move words")
	}
	if _, err := d.serialize(5000); err != nil {
		t.Fatal(err)
	}
}
