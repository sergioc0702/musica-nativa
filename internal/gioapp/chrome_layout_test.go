//go:build !wails

package gioapp

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	"testing"
)

func TestNativeSidebarPageForChildViews(t *testing.T) {
	for _, c := range []struct {
		page  string
		album bool
		want  string
	}{
		{"Grupo", true, "Álbumes"}, {"Grupo", false, "Artistas"}, {"Lista", false, "Playlists"}, {"Editar tema", false, "Ajustes"}, {"Carpetas", false, "Ajustes"}, {"Canciones", false, "Canciones"},
	} {
		if got := nativeSidebarPage(c.page, c.album); got != c.want {
			t.Fatalf("%s => %s want %s", c.page, got, c.want)
		}
	}
}

func TestNativeHeaderClearResetsFilter(t *testing.T) {
	var router input.Router
	var ops op.Ops
	u := &ui{th: material.NewTheme(), page: "Canciones", all: []song{{ID: "a", Title: "Horizonte"}, {ID: "b", Title: "Costa"}}}
	u.search.SingleLine = true
	u.search.SetText("Horizonte")
	u.filter()
	if len(u.rows) != 1 {
		t.Fatal("filter setup")
	}
	r := image.Rect(0, 0, 700, 64)
	frame := func() {
		ops.Reset()
		u.drawNativeHeader(layout.Context{Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(700, 64))}, r, false)
		router.Frame(&ops)
	}
	frame()
	clear := geom.HeaderGeometry(r).Clear
	pos := f32.Pt(float32(clear.Min.X+25), float32(clear.Min.Y+15))
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	frame()
	if u.query != "" || u.search.Text() != "" || len(u.rows) != 2 {
		t.Fatalf("clear failed: query=%q rows=%d", u.query, len(u.rows))
	}
}

func TestNativeNowPlayingStatus(t *testing.T) {
	t1 := song{ID: "a", Path: "a.wav", Available: true}
	if got := nativeNowPlayingStatus(PlaybackState{}, t1); got != "Seleccionada" {
		t.Fatal(got)
	}
	if got := nativeNowPlayingStatus(PlaybackState{Path: "a.wav", IsPlaying: true}, t1); got != "Sonando" {
		t.Fatal(got)
	}
	if got := nativeNowPlayingStatus(PlaybackState{Path: "a.wav"}, t1); got != "En pausa" {
		t.Fatal(got)
	}
	if got := nativeNowPlayingStatus(PlaybackState{}, song{}); got != "En espera" {
		t.Fatal(got)
	}
}
