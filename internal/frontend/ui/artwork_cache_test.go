package ui

import (
	"fmt"
	"testing"

	"gioui.org/op/paint"

	"musica-nativa/internal/frontend/session"
)

func TestCoverCachePreservesHome(t *testing.T) {
	u := State{Cache: map[session.CoverKey]paint.ImageOp{}}
	for i := 0; i < 16; i++ {
		u.Remember(session.Cover{Key: session.CoverKey{ID: fmt.Sprint(i), Size: 256}})
	}
	for i := 0; i < 100; i++ {
		for _, size := range []int{96, 640} {
			u.Remember(session.Cover{Key: session.CoverKey{ID: fmt.Sprint(i), Size: size}})
		}
	}
	if len(u.Cache) != 81 || len(u.fifo) != 81 {
		t.Fatal(len(u.Cache))
	}
	for i := 0; i < 16; i++ {
		if _, ok := u.Cache[session.CoverKey{ID: fmt.Sprint(i), Size: 256}]; !ok {
			t.Fatal(i)
		}
	}
}
