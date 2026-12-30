package library

import (
	"image"
	"strings"

	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/session"
	vaporwavegio "musica-nativa/internal/frontend/themes/vaporwave"
	"musica-nativa/internal/frontend/ui"
)

func nativeLibraryTint(u *ui.State, t ui.Song) ui.Ink {
	c := u.CoverTints[session.CoverKey{ID: t.CoverID, Size: 96}]
	if c.A == 0 {
		c = ui.Coral
	}
	return palette.BlendTheme(ui.Panel, c, 27)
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

func drawNativeGroupTile(u *ui.State, g ui.Context, x, y, w int, group collection.Group, album bool, id string) {
	d := geom.LibraryTileGeometry(w)
	if u.VaporwaveChrome {
		d = vaporwavegio.TileGeometry(w)
	}
	drawNativeGroupTileLayout(u, g, x, y, w, group, album, id, d, false)
}

func drawNativeGroupTileLayout(u *ui.State, g ui.Context, x, y, w int, group collection.Group, album bool, id string, d geom.LibraryTileLayout, homeShelf bool) {
	cardRect := d.Card.Add(image.Pt(x, y))
	if u.VaporwaveChrome {
		scenes.DrawVaporwaveGroupTile(u, g, x, y, w, group, album, id, d, homeShelf, 0)
		return
	}
	if u.MixtapeChrome {
		scenes.DrawMixtapeGroupTile(u, g, x, y, w, group, album, id, d, homeShelf)
		return
	}
	if u.TerminalChrome {
		ui.Divider(g, cardRect.Min.X, cardRect.Max.Y-1, cardRect.Dx())
	} else {
		ui.Box(g, cardRect.Min.X, cardRect.Min.Y, cardRect.Dx(), cardRect.Dy(), ui.RadiusXL, ui.SurfaceRaised())
	}
	cover := ui.HomeCover(group)
	a := d.Art.Add(image.Pt(x, y))
	if !album && cover.CoverID == "" {
		ui.Box(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), ui.RadiusPill, palette.BlendTheme(ui.Panel, ui.Coral, 22))
		u.Text(g, a.Min.X, a.Min.Y, a.Dx(), a.Dy(), nativeGroupInitials(group.Name), ui.TextStyle{Size: ui.TypeDisplay, Bold: true, Align: text.Middle})
	} else {
		r := ui.RadiusLG
		if !album {
			r = ui.RadiusPill
		}
		u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), cover, 96, r)
		if u.TerminalChrome {
			scenes.TerminalRegistration(g, a)
		}
	}
	titleLines, subtitleLines := 1, 2
	if homeShelf {
		titleLines, subtitleLines = 2, 1
	}
	t := d.Title.Add(image.Pt(x, y))
	style := ui.TextStyle{Size: ui.TypeUI, Bold: true, Lines: titleLines, Top: homeShelf}
	if homeShelf {
		style.LineHeight = unit.Sp(17)
	}
	u.Text(g, t.Min.X, t.Min.Y, t.Dx(), t.Dy(), group.Name, style)
	s := d.Subtitle.Add(image.Pt(x, y))
	u.Text(g, s.Min.X, s.Min.Y, s.Dx(), s.Dy(), ui.GroupTileSubtitle(group, album, homeShelf), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Lines: subtitleLines})

	if u.Button(g, id, x, y, w, d.Card.Dy(), nil, "", ui.Ink{}, group.Name) {
		commands.OpenGroup(u, group, album)
	}
	p := d.Play.Add(image.Pt(x, y))
	fill := ui.Coral
	emphasized := false
	if homeShelf {
		emphasized = u.ShelfPlayEmphasized(g, id)
		if !emphasized {
			fill = ui.WithAlpha(ui.Background, 230)
		}
	}
	if u.Button(g, id+":play", p.Min.X, p.Min.Y, p.Dx(), p.Dy(), icons.PlayFilled, "", fill, "Reproducir "+group.Name) {
		commands.PlayMix(u, group.Tracks, false)
	}
	// The play control has its own hit area. It may receive the first hover
	// event after the containing card, so request one frame only on change.
	if homeShelf && emphasized != u.ShelfPlayEmphasized(g, id) {
		g.Execute(op.InvalidateCmd{})
	}
}
