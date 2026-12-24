//go:build gio

package main

import (
	"fmt"
	"gioui.org/op/paint"
	"musica-nativa/internal/library"
	"testing"
)

func TestNativeView(t *testing.T) {
	a := []library.Track{{Title: "Z", Artist: "Luna"}, {Title: "A", Artist: "Luna"}, {Title: "B"}}
	b := filterSongs(a, "LUNA", 0, false)
	if len(b) != 2 || b[0].Title != "A" || a[0].Title != "Z" {
		t.Fatal(b)
	}
}
func TestNativeQueue(t *testing.T) {
	s := NewLibraryService(nil, nil)
	s.SetQueue([]string{"a", "b", "c"}, 1)
	ids, i := s.queueSnapshot()
	ids[0] = "x"
	if i != 1 || s.queue.ids[0] != "a" {
		t.Fatal(ids, i)
	}
}

func TestCoverCachePreservesHome(t *testing.T) {
	u := ui{cache: map[coverKey]paint.ImageOp{}}
	for i := 0; i < 16; i++ {
		u.remember(cover{key: coverKey{fmt.Sprint(i), 256}})
	}
	for i := 0; i < 100; i++ {
		for _, size := range []int{96, 640} {
			u.remember(cover{key: coverKey{fmt.Sprint(i), size}})
		}
	}
	if len(u.cache) != 81 || len(u.fifo) != 81 {
		t.Fatal(len(u.cache))
	}
	for i := 0; i < 16; i++ {
		if _, ok := u.cache[coverKey{fmt.Sprint(i), 256}]; !ok {
			t.Fatal(i)
		}
	}
}
