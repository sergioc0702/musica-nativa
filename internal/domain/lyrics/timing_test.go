package lyrics

import (
	"strings"
	"testing"
)

func TestNativeTimingRoundTrip(t *testing.T) {
	d := NewDraft("Texto de prueba\nSegunda línea")
	if len(d) != 2 || d[0].TimeMs != -1 {
		t.Fatalf("draft=%+v", d)
	}
	if err := d.Mark(0, 0, true, 1000, 10000); err != nil {
		t.Fatal(err)
	}
	if err := d.Mark(0, 1, true, 1500, 10000); err != nil {
		t.Fatal(err)
	}
	if err := d.Mark(0, 2, true, 1900, 10000); err != nil {
		t.Fatal(err)
	}
	if err := d.Mark(1, 0, false, 2300, 10000); err != nil {
		t.Fatal(err)
	}
	text, err := d.Serialize(10000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "[00:01.000]<00:01.000>Texto <00:01.500>de <00:01.900>prueba") {
		t.Fatal(text)
	}
	lines, synced := Parse(text)
	if !synced || len(lines) != 2 || len(lines[0].Words) != 3 || lines[0].Text != "Texto de prueba" {
		t.Fatalf("roundtrip %+v", lines)
	}
	d.Shift(-5000, 10000)
	if d[0].TimeMs != 0 || d[0].Words[1].TimeMs != 500 || d[1].TimeMs != 1300 {
		t.Fatalf("shift %+v", d)
	}
}

func TestNativeTimingRejectsIncompleteDisorderedAndOutsideDuration(t *testing.T) {
	d := NewDraft("uno dos\ntres")
	if _, err := d.Serialize(5000); err == nil {
		t.Fatal("accepted incomplete")
	}
	_ = d.Mark(0, 0, true, 2000, 5000)
	_ = d.Mark(1, 0, false, 3000, 5000)
	if _, err := d.Serialize(5000); err == nil {
		t.Fatal("accepted partial words")
	}
	_ = d.Mark(0, 1, true, 4000, 5000)
	if _, err := d.Serialize(5000); err == nil {
		t.Fatal("accepted words past next line")
	}
	if err := d.Mark(1, 0, false, 6000, 5000); err == nil {
		t.Fatal("accepted time beyond duration")
	}
	_ = d.Mark(0, 1, true, 2500, 5000)
	_ = d.Mark(0, 0, false, 1000, 5000)
	if d[0].Words[0].TimeMs != 1000 || d[0].Words[1].TimeMs != 1500 {
		t.Fatal("line adjustment did not move words")
	}
	if _, err := d.Serialize(5000); err != nil {
		t.Fatal(err)
	}
}

func TestNativeTimingPasteRejectsPartialLRC(t *testing.T) {
	if ValidateInput("[00:01.00]Uno\nDos") == nil {
		t.Fatal("partial timed paste silently discarded text")
	}
	if err := ValidateInput("[ar:Test]\n[00:01.00]Uno\n"); err != nil {
		t.Fatal(err)
	}
}
