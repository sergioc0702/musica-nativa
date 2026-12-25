//go:build gio

package main

import (
	"fmt"
	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"image"
	icons "musica-nativa/internal/lucideicons"
	"strings"
)

// Single clipped gradient, using only the current theme and a cached cover tint.
func nativeLibraryGradient(g ctx, r image.Rectangle, a, b ink) {
	if r.Empty() {
		return
	}
	defer clip.UniformRRect(image.Rect(px(g, r.Min.X), px(g, r.Min.Y), px(g, r.Max.X), px(g, r.Max.Y)), px(g, nativeCornerRadius(r.Dx(), r.Dy(), radiusXL))).Push(g.Ops).Pop()
	paint.LinearGradientOp{Stop1: f32.Pt(float32(px(g, r.Min.X)), float32(px(g, r.Min.Y))), Stop2: f32.Pt(float32(px(g, r.Max.X)), float32(px(g, r.Max.Y))), Color1: a, Color2: b}.Add(g.Ops)
	paint.PaintOp{}.Add(g.Ops)
}
func (u *ui) nativeLibraryTint(t song) ink {
	c := u.coverTints[coverKey{t.CoverID, 96}]
	if c.A == 0 {
		c = coral
	}
	return blendTheme(panel, c, 27)
}
func nativeGroupInitials(name string) string {
	fields := strings.Fields(name)
	var b strings.Builder
	for _, word := range fields[:min(2, len(fields))] {
		for _, r := range word {
			b.WriteString(strings.ToUpper(string(r)))
			break
		}
	}
	return b.String()
}

func (u *ui) drawNativeGroupTile(g ctx, x, y, w int, group nativeGroup, album bool, id string) {
	u.drawNativeGroupTileLayout(g, x, y, w, group, album, id, nativeLibraryTileGeometry(w), 1, 2)
}
func (u *ui) drawNativeGroupTileLayout(g ctx, x, y, w int, group nativeGroup, album bool, id string, d nativeLibraryTileLayout, titleLines, subtitleLines int) {
	cardRect := d.Card.Add(image.Pt(x, y))
	box(g, cardRect.Min.X, cardRect.Min.Y, cardRect.Dx(), cardRect.Dy(), radiusXL, surfaceRaised())
	cover := nativeHomeCover(group)
	a := d.Art.Add(image.Pt(x, y))
	if !album && cover.CoverID == "" {
		box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), radiusPill, blendTheme(panel, coral, 22))
		u.text(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), nativeGroupInitials(group.name), nativeTextStyle{Size: typeDisplay, Bold: true, Align: text.Middle})
	} else {
		r := radiusLG
		if !album {
			r = radiusPill
		}
		u.artRounded(g, a.Min.X, a.Min.Y, a.Dx(), cover, 96, r)
	}
	t := d.Title.Add(image.Pt(x, y))
	u.text(g, t.Min.X, t.Min.Y, t.Dx(), t.Dy(), group.name, nativeTextStyle{Size: typeUI, Bold: true, Lines: titleLines})
	s := d.Subtitle.Add(image.Pt(x, y))
	sub := fmt.Sprintf("%d canciones", len(group.tracks))
	if len(group.tracks) == 1 {
		sub = "1 canción"
	}
	if album {
		sub = group.artist + " · " + sub
	}
	u.text(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), sub, nativeTextStyle{Size: typeCaption, Color: muted, Lines: subtitleLines})
	if u.button(g, id, x, y, w, d.Card.Dy(), nil, "", ink{}, group.name) {
		u.openNativeGroup(group, album)
	}
	p := d.Play.Add(image.Pt(x, y))
	if u.button(g, id+":play", p.Min.X, p.Min.Y, p.Dx(), p.Dy(), icons.PlayFilled, "", coral, "Reproducir "+group.name) {
		u.playNativeMix(group.tracks)
	}
}
