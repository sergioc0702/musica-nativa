package lyrics

import (
	"reflect"
	"testing"
)

func lineTimes(lines []Line) []int64 {
	times := make([]int64, len(lines))
	for i, line := range lines {
		times[i] = line.TimeMs
	}
	return times
}

func lineTexts(lines []Line) []string {
	texts := make([]string, len(lines))
	for i, line := range lines {
		texts[i] = line.Text
	}
	return texts
}

func TestParseLyricsReadsTimedLines(t *testing.T) {
	lines, synced := Parse("[ar:Luna Verde]\n[00:12.50]Amanecer\r\n[00:05.00][01:02.3]Coro\n[00:20]   \n")

	if !synced {
		t.Fatal("LRC with timestamps was read as unsynced")
	}
	if want := []int64{5000, 12500, 20000, 62300}; !reflect.DeepEqual(lineTimes(lines), want) {
		t.Fatalf("times = %v; want %v", lineTimes(lines), want)
	}
	if want := []string{"Coro", "Amanecer", "", "Coro"}; !reflect.DeepEqual(lineTexts(lines), want) {
		t.Fatalf("texts = %q; want %q (a timed empty line marks a pause)", lineTexts(lines), want)
	}
}

func TestParseLyricsAppliesOffset(t *testing.T) {
	// A positive offset shows the lyrics sooner.
	lines, _ := Parse("[offset:+250]\n[00:10.00]Uno\n")

	if len(lines) != 1 || lines[0].TimeMs != 9750 {
		t.Fatalf("lines = %+v; want one line at 9750 ms", lines)
	}
}

func TestParseLyricsReadsWordTimings(t *testing.T) {
	lines, _ := Parse("[00:01.00]<00:01.00>Hola <00:01.80>mundo <00:02.40>azul\n")

	if len(lines) != 1 || lines[0].Text != "Hola mundo azul" {
		t.Fatalf("lines = %+v; want the words joined into one line", lines)
	}
	want := []Word{{TimeMs: 1000, Text: "Hola "}, {TimeMs: 1800, Text: "mundo "}, {TimeMs: 2400, Text: "azul"}}
	if !reflect.DeepEqual(lines[0].Words, want) {
		t.Fatalf("words = %+v; want %+v", lines[0].Words, want)
	}
}

func TestParseLyricsKeepsPlainTextAsIs(t *testing.T) {
	lines, synced := Parse("\n\nPrimera línea\nSegunda\n\nOtra estrofa\n\n")

	if synced {
		t.Fatal("plain lyrics were read as synced")
	}
	if want := []string{"Primera línea", "Segunda", "", "Otra estrofa"}; !reflect.DeepEqual(lineTexts(lines), want) {
		t.Fatalf("texts = %q; want %q", lineTexts(lines), want)
	}
}

func TestRepeatedLineAppliesWordOffsetOnlyOnce(t *testing.T) {
	lines, _ := Parse("[offset:+250]\n[00:02][00:04]<00:02>Test")
	if len(lines) != 2 {
		t.Fatal(lines)
	}
	for _, line := range lines {
		if len(line.Words) != 1 || line.Words[0].TimeMs != 1750 {
			t.Fatalf("incorrect offset: %+v", line)
		}
	}
}
