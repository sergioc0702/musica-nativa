package collection

import (
	"fmt"
	"reflect"
	"testing"

	"musica-nativa/internal/domain/library"
)

func TestNativeDailyMixStableAndOnlyAvailable(t *testing.T) {
	var rows []library.Track
	for i := 0; i < 60; i++ {
		rows = append(rows, library.Track{ID: fmt.Sprint(i), Available: i%3 != 0})
	}
	a := DailyMix(rows, "2026-12-24")
	b := DailyMix(rows, "2026-12-24")
	if len(a) != 20 || !reflect.DeepEqual(a, b) {
		t.Fatalf("unstable daily mix: %v %v", a, b)
	}
	ids := map[string]bool{}
	for _, s := range a {
		if !s.Available || ids[s.ID] {
			t.Fatal("invalid item in mix")
		}
		ids[s.ID] = true
	}
}
