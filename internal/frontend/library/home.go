package library

import (
	"fmt"
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/scenes"
	vaporwavegio "musica-nativa/internal/frontend/themes/vaporwave"
	"musica-nativa/internal/frontend/ui"
)

func nativeGreeting(t time.Time) string {
	switch h := t.Hour(); {
	case h >= 6 && h < 12:
		return "Buenos días"
	case h >= 12 && h < 20:
		return "Buenas tardes"
	default:
		return "Buenas noches"
	}
}

func homeOverview(u *ui.State, g ui.Context, x, y, w, h int, p ui.PlaybackState, cur ui.Song, m *collection.Overview) {
	if w <= 0 || h <= 0 {
		return
	}
	if m.SongCount == 0 {
		ui.Card(g, x, y, w, 164, ui.RadiusXL, ui.SurfaceRaised())
		u.EmptyState(g, x+ui.SpaceXL, y+14, w-2*ui.SpaceXL, "Tu música empieza aquí", "Añade las carpetas de tu biblioteca local.")
		if u.Button(g, "empty-add", x+ui.SpaceXL, y+106, min(w-40, 200), 38, icons.Plus, "Añadir música", ui.Coral) {
			commands.ChooseFolder(u)
		}
		return
	}
	u.Home.List.Axis = layout.Vertical
	_, right := geom.ShellGeometry(int(g.Metric.PxToDp(g.Constraints.Max.X)), u.Shell.Collapsed, u.Shell.RightMode)
	duplicateCover := right > 0 && p.Path != "" && cur.ID != ""
	sections := []string{"hero", "mix"}
	if u.TerminalChrome {
		sections = []string{"hero", "ficha-records", "mix"}
	}
	if u.VaporwaveChrome && len(m.Newest) > 0 {
		sections = []string{"hero", "new", "mix"}
	}
	if u.MixtapeChrome && len(m.Newest) > 0 {
		sections = []string{"hero", "mixtape-rack", "mix"}
	}
	if u.BrutalistaChrome && w-16 >= 760 && len(m.Recent) > 0 && len(m.Top) > 0 {
		sections = append(sections, "editorial")
	} else {
		if len(m.Recent) > 0 {
			sections = append(sections, "recent")
		}
		if len(m.Top) > 0 {
			sections = append(sections, "top")
		}
	}
	if u.HasScene() {
		sections = append(sections, "stats")
	}
	if len(m.Newest) > 0 && !u.MixtapeChrome && !u.VaporwaveChrome {
		sections = append(sections, "new")
	}
	if len(m.Artists) > 0 {
		sections = append(sections, "artists")
	}
	if len(m.Forgotten) > 0 {
		sections = append(sections, "forgotten")
	}
	ui.Area(g, x, y, w, h, func(g ui.Context) {
		material.List(u.Material, &u.Home.List).Layout(g, len(sections), func(g ui.Context, i int) ui.Dimensions {
			ww := max(1, w-16)
			height := 0
			switch sections[i] {
			case "hero":
				if u.VaporwaveChrome && ww >= 280 {
					height = scenes.DrawVaporwaveHomeHero(u, g, ww, p, cur, m)
				} else if u.MixtapeChrome && ww >= 300 {
					height = scenes.DrawMixtapeHomeHero(u, g, ww, p, cur, m)
				} else if u.TerminalChrome && ww >= 320 {
					height = scenes.DrawTerminalHomeHero(u, g, ww, p, cur, m)
				} else if u.BrutalistaChrome && ww >= 320 {
					height = scenes.DrawBrutalistaHomeHero(u, g, ww, p, cur, m)
				} else {
					height = drawNativeHomeFeature(u, g, ww, p, cur, m, duplicateCover)
				}
			case "mixtape-rack":
				height = scenes.DrawMixtapeRack(u, g, ww, "La estantería", m.Newest)
			case "mix":
				height = homeMixes(u, g, ww, m)
			case "ficha-records":
				height = scenes.DrawTerminalHomeRecords(u, g, ww, p, m)
			case "editorial":
				left := ww * 57 / 100
				ui.Area(g, 0, 0, left, 360, func(g ui.Context) {
					height = max(height, homeShelf(u, g, left, "recent", "Escuchado recientemente", m.Recent, false, false))
				})
				ui.Area(g, left+12, 0, ww-left-12, 360, func(g ui.Context) {
					height = max(height, homeTopRanking(u, g, ww-left-12, p, m.Top))
				})
			case "stats":
				if u.TerminalChrome {
					height = scenes.DrawTerminalCollectionStats(u, g, ww, m)
				} else {
					height = scenes.BrutalistaCollectionStats(u, g, ww, m)
				}
			case "recent":
				height = homeShelf(u, g, ww, "recent", "Escuchado recientemente", m.Recent, false, false)
			case "new":
				height = homeShelf(u, g, ww, "new", "Álbumes recientes", m.Newest, false, false)
			case "artists":
				height = homeShelf(u, g, ww, "artists", "Tus artistas", m.Artists, true, false)
			case "forgotten":
				height = homeShelf(u, g, ww, "forgotten", "Redescubre", m.Forgotten, false, true)
			case "top":
				height = homeTopRanking(u, g, ww, p, m.Top)

			}
			return ui.Dimensions{Size: image.Pt(ui.Px(g, ww), ui.Px(g, height))}
		})
	})
}

// One surface rather than a border around every track. Each row retains a
// stable clickable ID and the ranked listening order.
func homeTopRanking(u *ui.State, g ui.Context, w int, p ui.PlaybackState, tracks []ui.Song) int {
	n := min(5, len(tracks))
	const top, pad = 38, 6
	height := 2*pad + n*geom.HomeRankRowHeight
	u.SectionTitle(g, 0, 0, w, 34, "Lo que más escuchas")
	if !u.TerminalChrome {
		ui.FramedBox(g, 0, top, w, height, ui.RadiusXL, 1, ui.Panel, ui.Line)
	}
	ui.Area(g, pad, top+pad, w-2*pad, n*geom.HomeRankRowHeight, func(g ui.Context) {
		q := geom.HomeRankRowGeometry(w - 2*pad)
		for i, t := range tracks[:n] {
			y := i * geom.HomeRankRowHeight
			ui.Area(g, 0, y, q.Row.Dx(), q.Row.Dy(), func(g ui.Context) {
				selected := p.Path != "" && p.Path == t.Path
				if selected {
					ui.Box(g, 0, 2, q.Row.Dx(), q.Row.Dy()-4, ui.RadiusMD, palette.BlendTheme(ui.Panel, ui.Coral, 8))
				}
				hit := u.Button(g, "top:"+t.ID, 0, 0, q.Row.Dx(), q.Row.Dy(), nil, "", ui.Ink{}, "Reproducir "+t.Title)
				tone := ui.Muted
				titleTone := ui.Foreground
				if selected {
					tone = ui.Coral
					titleTone = ui.Coral
				}
				u.PlaybackAlignedText(g, q.Rank.Min.X, q.Rank.Min.Y, q.Rank.Dx(), q.Rank.Dy(), fmt.Sprintf("%02d", i+1), ui.TextStyle{Size: ui.TypeUI, Color: tone, Align: text.Middle})
				u.ArtRounded(g, q.Art.Min.X, q.Art.Min.Y, q.Art.Dx(), t, 96, ui.RadiusSM)
				u.Text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), t.Title, ui.TextStyle{Size: ui.TypeBody, Bold: true, Color: titleTone})
				u.Caption(g, q.Artist.Min.X, q.Artist.Min.Y, q.Artist.Dx(), q.Artist.Dy(), t.Artist, ui.Muted)
				u.PlaybackAlignedText(g, q.Duration.Min.X, q.Duration.Min.Y, q.Duration.Dx(), q.Duration.Dy(), ui.Clock(t.DurationSeconds), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.End})
				if hit {
					commands.PlayMix(u, append(append([]ui.Song(nil), tracks[i:]...), tracks[:i]...))
				}
			})
			if i+1 < n {
				ui.Divider(g, q.Title.Min.X, y+q.Row.Dy()-1, q.Row.Dx()-q.Title.Min.X-8)
			}
		}
	})
	return top + height + ui.SpaceMD
}

func drawNativeHomeFeature(u *ui.State, g ui.Context, w int, p ui.PlaybackState, cur ui.Song, m *collection.Overview, duplicateCover bool) int {
	geo := geom.HomeHeroGeometry(w)
	homeHero(u, g, geo.Feature, p, cur, m, duplicateCover)
	if !geo.Stats.Empty() {
		drawNativeHomeStats(u, g, geo.Stats, m)
	}
	return geo.Feature.Dy() + ui.SpaceLG
}

func homeHero(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState, cur ui.Song, m *collection.Overview, duplicateCover bool) {
	track, title, detail, eyebrow := u.HomeHeroCopy(p, cur, m)
	scenes.DrawThemeHero(u, g, r, nativeLibraryTint(u, track))
	c := geom.HomeHeroContentGeometry(r, duplicateCover)
	if !c.Art.Empty() {
		u.ArtRounded(g, c.Art.Min.X, c.Art.Min.Y, c.Art.Dx(), track, 256, ui.RadiusXL)
	}
	u.Text(g, c.Eyebrow.Min.X, c.Eyebrow.Min.Y, c.Eyebrow.Dx(), c.Eyebrow.Dy(), eyebrow, ui.TextStyle{Size: ui.TypeMicro, Color: ui.Coral, Bold: true})
	u.DrawFittedTitle(g, c.Title, title, c.TitleSize, ui.Foreground)
	u.Text(g, c.Detail.Min.X, c.Detail.Min.Y, c.Detail.Dx(), c.Detail.Dy(), detail, ui.TextStyle{Size: ui.TypeUI, Color: ui.Foreground})

	label, ic := "Continuar", icons.PlayFilled
	if p.IsPlaying {
		label = "Pausar"
		ic = icons.PauseFilled
	}
	if u.Button(g, "resume", c.Action.Min.X, c.Action.Min.Y, c.Action.Dx(), c.Action.Dy(), ic, label, ui.Coral) {
		commands.HomeHeroAction(u, p, m)
	}
}

func drawNativeHomeStats(u *ui.State, g ui.Context, r image.Rectangle, m *collection.Overview) {
	ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusXL, ui.Panel)
	u.CardTitle(g, r.Min.X+14, r.Min.Y+6, r.Dx()-28, 30, "Tu colección")
	values := [4]struct {
		label, value string
		icon         []byte
	}{
		{"Canciones", fmt.Sprint(m.SongCount), icons.Music2},
		{"Álbumes", fmt.Sprint(m.AlbumCount), icons.Disc3},
		{"Artistas", fmt.Sprint(m.ArtistCount), icons.Mic},
		{"Duración", fmt.Sprintf("%d h %02d min", m.Seconds/3600, m.Seconds%3600/60), icons.History},
	}
	for i, v := range values {
		c := geom.HomeStatsRowGeometry(r, i)
		ui.Icon(g, c.Icon.Min.X, c.Icon.Min.Y, c.Icon.Dx(), v.icon, ui.Coral)
		u.Caption(g, c.Label.Min.X, c.Label.Min.Y, c.Label.Dx(), c.Label.Dy(), v.label, ui.Muted)
		u.PlaybackAlignedText(g, c.Value.Min.X, c.Value.Min.Y, c.Value.Dx(), c.Value.Dy(), v.value, ui.TextStyle{Size: ui.TypeUI, Bold: true, Align: text.End})
	}

}

func homeMixes(u *ui.State, g ui.Context, w int, m *collection.Overview) int {
	entries := []struct {
		id, title, sub string
		ic             []byte
		tracks         []ui.Song
	}{
		{"allmix", "Toda tu música", "Aleatorio", icons.Shuffle, m.All},
		{"favmix", "Tus favoritas", fmt.Sprintf("%d canciones", len(m.Favorites)), icons.HeartFilled, m.Favorites},
		{"dailymix", "Mezcla del día", "Una selección para ti", icons.PlayFilled, m.Daily},
	}
	geo := geom.HomeMixGeometry(w)
	u.SectionTitle(g, 0, 0, w, 30, "Elige tu momento")
	for i, e := range entries {
		r := geo.Cards[i]
		c := geom.HomeMixCardGeometry(r, len(e.tracks) > 0)
		fill := palette.BlendTheme(ui.Panel, ui.Coral, 8+i*4)
		if u.TerminalChrome {
			ui.Divider(g, r.Min.X, r.Min.Y, r.Dx())
			ui.Divider(g, r.Min.X, r.Max.Y-1, r.Dx())
		} else if u.BrutalistaChrome {
			ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, ui.Panel, ui.LineStrong())
			ui.Box(g, r.Min.X, r.Min.Y, 3, r.Dy(), 0, ui.Coral)
		} else {
			ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusLG, fill)
		}
		if !c.Icon.Empty() {
			ui.Box(g, c.Icon.Min.X, c.Icon.Min.Y, c.Icon.Dx(), c.Icon.Dy(), ui.RadiusMD, palette.BlendTheme(fill, ui.Coral, 12))
			ui.Icon(g, c.Icon.Min.X+5, c.Icon.Min.Y+5, 22, e.ic, ui.Coral)
		}
		if !c.Art.Empty() {
			u.ArtRounded(g, c.Art.Min.X, c.Art.Min.Y, c.Art.Dx(), e.tracks[0], 96, ui.RadiusMD)
		}
		u.Text(g, c.Title.Min.X, c.Title.Min.Y, c.Title.Dx(), c.Title.Dy(), e.title, ui.TextStyle{Size: ui.TypeTitle, Bold: true})
		u.Caption(g, c.Subtitle.Min.X, c.Subtitle.Min.Y, c.Subtitle.Dx(), c.Subtitle.Dy(), e.sub, ui.Muted)
		if u.Button(g, e.id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ui.Ink{}, e.title) {
			if e.id == "allmix" {
				commands.ShuffleLibrary(u, e.tracks)
			} else {
				commands.PlayMix(u, e.tracks)
			}
		}
	}
	return geo.Height
}

func homeShelf(u *ui.State, g ui.Context, w int, id, title string, items []collection.Group, artist, refresh bool) int {
	cols, n := geom.HomeGrid(w, len(items))
	if u.VaporwaveChrome && cols > 6 {
		cols = 6
		n = max(1, (w-(cols-1)*ui.SpaceMD)/cols)
	}
	u.SectionTitle(g, 0, 0, max(1, w-108), 36, title)
	action := "Ver todos"
	if refresh {
		action = "Otros"
	}
	if u.Button(g, "home-action-"+id, w-100, 4, 100, 28, nil, action, ui.Ink{}) {
		if refresh {
			u.Home.Seed++
			u.Home.Dirty = true
		} else if artist {
			u.Navigate("Artistas")
		} else {
			u.Navigate("Álbumes")
		}
	}
	n = min(n, 200)
	d := geom.HomeShelfTileGeometry(n)
	if u.VaporwaveChrome {
		d = vaporwavegio.TileGeometry(n)
	}
	height := 44 + d.Card.Dy() + 12
	for i, a := range items[:min(cols, len(items))] {
		xx := i * (n + ui.SpaceMD)
		if u.VaporwaveChrome {
			scenes.DrawVaporwaveGroupTile(u, g, xx, 42, n, a, !artist, "home:"+id+":"+a.Key, d, true, i+1)
		} else {
			drawNativeGroupTileLayout(u, g, xx, 42, n, a, !artist, "home:"+id+":"+a.Key, d, true)
		}
	}
	return height
}
