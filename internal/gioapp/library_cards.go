//go:build !wails

package gioapp

import (
	"fmt"
	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"
	icons "musica-nativa/internal/lucideicons"
	vaporwavegio "musica-nativa/internal/themes/vaporwave/gio"
	"strings"
)

// Single clipped gradient, using only the current theme and a cached cover tint.
func nativeLibraryGradient(g ctx, r image.Rectangle, a, b ink) {
	if r.Empty() {
		return
	}
	if nativeActiveDesign == "terminal" {
		divider(g, r.Min.X, r.Max.Y-1, r.Dx())
		return
	}
	if nativeActiveDesign == "brutalista" {
		framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, b, lineStrong())
		box(g, r.Min.X, r.Min.Y, 4, r.Dy(), 0, coral)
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
	d := geom.LibraryTileGeometry(w)
	if u.vaporwaveChrome {
		d = vaporwavegio.TileGeometry(w)
	}
	u.drawNativeGroupTileLayout(g, x, y, w, group, album, id, d, false)
}
func (u *ui) drawNativeGroupTileLayout(g ctx, x, y, w int, group nativeGroup, album bool, id string, d geom.LibraryTileLayout, homeShelf bool) {
	cardRect := d.Card.Add(image.Pt(x, y))
	if u.vaporwaveChrome {
		u.drawVaporwaveGroupTile(g, x, y, w, group, album, id, d, homeShelf, 0)
		return
	}
	if u.mixtapeChrome {
		u.drawMixtapeGroupTile(g, x, y, w, group, album, id, d, homeShelf)
		return
	}
	if u.terminalChrome {
		divider(g, cardRect.Min.X, cardRect.Max.Y-1, cardRect.Dx())
	} else {
		box(g, cardRect.Min.X, cardRect.Min.Y, cardRect.Dx(), cardRect.Dy(), radiusXL, surfaceRaised())
	}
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
		if u.terminalChrome {
			terminalRegistration(g, a)
		}
	}
	titleLines, subtitleLines := 1, 2
	if homeShelf {
		titleLines, subtitleLines = 2, 1
	}
	t := d.Title.Add(image.Pt(x, y))
	style := nativeTextStyle{Size: typeUI, Bold: true, Lines: titleLines, Top: homeShelf}
	if homeShelf {
		style.LineHeight = unit.Sp(17)
	}
	u.text(g, t.Min.X, t.Min.Y, t.Dx(), t.Dy(), group.name, style)
	s := d.Subtitle.Add(image.Pt(x, y))
	u.text(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), nativeGroupTileSubtitle(group, album, homeShelf), nativeTextStyle{Size: typeCaption, Color: muted, Lines: subtitleLines})

	if u.button(g, id, x, y, w, d.Card.Dy(), nil, "", ink{}, group.name) {
		u.openNativeGroup(group, album)
	}
	p := d.Play.Add(image.Pt(x, y))
	fill := coral
	emphasized := false
	if homeShelf {
		emphasized = u.nativeShelfPlayEmphasized(g, id)
		if !emphasized {
			fill = withAlpha(bg, 230)
		}
	}
	if u.button(g, id+":play", p.Min.X, p.Min.Y, p.Dx(), p.Dy(), icons.PlayFilled, "", fill, "Reproducir "+group.name) {
		u.playNativeMix(group.tracks)
	}
	// The play control has its own hit area. It may receive the first hover
	// event after the containing card, so request one frame only on change.
	if homeShelf && emphasized != u.nativeShelfPlayEmphasized(g, id) {
		g.Execute(op.InvalidateCmd{})
	}
}

func nativeGroupTileSubtitle(group nativeGroup, album, homeShelf bool) string {
	count := fmt.Sprintf("%d canciones", len(group.tracks))
	if len(group.tracks) == 1 {
		count = "1 canción"
	}
	if !album {
		return count
	}
	artist := strings.TrimSpace(group.artist)
	if artist == "" {
		artist = "Artista desconocido"
	}
	if homeShelf {
		return artist
	}
	return artist + " · " + count
}

func (u *ui) nativeShelfPlayEmphasized(g ctx, id string) bool {
	for _, key := range []string{id, id + ":play"} {
		if b := u.buttons[key]; b != nil && (b.Hovered() || b.Pressed() || g.Focused(b)) {
			return true
		}
	}
	return false
}
