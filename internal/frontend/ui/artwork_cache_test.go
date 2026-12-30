package ui

import (
	"fmt"
	"image"
	"testing"

	"gioui.org/op/paint"

	"musica-nativa/internal/frontend/session"
)

func TestRememberUpdatesExistingCoverWithoutMovingIt(t *testing.T) {
	u := State{Cache: make(map[session.CoverKey]paint.ImageOp)}
	first := session.CoverKey{ID: "first", Size: ThemePreviewSize}
	second := session.CoverKey{ID: "second", Size: ThemePreviewSize}
	u.Remember(session.Cover{Key: first})
	u.Remember(session.Cover{Key: second})
	tint := Ink{R: 120, A: 255}
	replacement := paint.NewImageOp(image.NewNRGBA(image.Rect(0, 0, 2, 3)))
	u.Remember(session.Cover{Key: first, Tint: tint, Image: replacement})
	if u.Cache[first].Size() != replacement.Size() || u.CoverTints[first] != tint {
		t.Fatal("repeated completion did not update image and tint")
	}
	if len(u.fifo) != 2 || u.fifo[0] != first || u.fifo[1] != second {
		t.Fatalf("repeated completion changed FIFO order: %v", u.fifo)
	}
	u.Remember(session.Cover{Key: session.CoverKey{ID: "third", Size: ThemePreviewSize}})
	if _, ok := u.Cache[first]; ok {
		t.Fatal("oldest preview was not evicted")
	}
	if _, ok := u.CoverTints[first]; ok {
		t.Fatal("oldest preview retained its tint")
	}
}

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
