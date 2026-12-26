//go:build !wails

package gioapp

import (
	"fmt"
	"reflect"
	"testing"
)

func TestNativeDailyMixStableAndOnlyAvailable(t *testing.T) {
	var rows []song
	for i := 0; i < 60; i++ {
		rows = append(rows, song{ID: fmt.Sprint(i), Available: i%3 != 0})
	}
	a := nativeDailyMix(rows, "2026-12-24")
	b := nativeDailyMix(rows, "2026-12-24")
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
