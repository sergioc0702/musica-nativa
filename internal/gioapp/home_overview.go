//go:build gio

package gioapp

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"image"
	"math/rand/v2"
	"sort"

	"time"

	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget/material"
	icons "musica-nativa/internal/lucideicons"
)

// Keep only visible shelves in the cached presentation model. Library data is
// owned by AppState; this snapshot is rebuilt on library/history/date changes.
type nativeHomeOverview struct {
	songCount, albumCount, artistCount, seconds int
	newest, recent, artists, forgotten          []nativeGroup
	top, favorites, daily                       []song
	all                                         []song
}

func buildNativeHomeOverview(songs []song, hist ListeningHistory, now time.Time, seed int) nativeHomeOverview {
	albums := nativeGroups(songs, true)
	artists := nativeGroups(songs, false)
	m := nativeHomeOverview{songCount: len(songs), albumCount: len(albums), artistCount: len(artists), daily: nativeDailyMix(songs, now.Format("2006-01-02")), all: songs}
	byID := make(map[string]song, len(songs))
	albumOf := make(map[string]int, len(songs))
	plays := map[string]int{}
	for _, p := range hist.Top {
		plays[p.TrackID] = p.Plays
	}
	for _, t := range songs {
		m.seconds += max(0, t.DurationSeconds)
		byID[t.ID] = t
		if t.Available && t.Favorite {
			m.favorites = append(m.favorites, t)
		}
	}
	for i, a := range albums {
		for _, t := range a.tracks {
			albumOf[t.ID] = i
		}
	}
	seen := map[int]bool{}
	for _, id := range hist.Recent {
		if i, ok := albumOf[id]; ok && !seen[i] {
			seen[i] = true
			m.recent = append(m.recent, albums[i])
			if len(m.recent) == 12 {
				break
			}
		}
	}
	// The catalog stores file modification time, not import time.
	modified := func(a nativeGroup) int64 {
		var d int64
		for _, t := range a.tracks {
			d = max(d, t.ModifiedUnix)
		}
		return d
	}
	sort.SliceStable(albums, func(i, j int) bool { return modified(albums[i]) > modified(albums[j]) })
	m.newest = append([]nativeGroup(nil), albums[:min(12, len(albums))]...)
	for _, p := range hist.Top {
		if t, ok := byID[p.TrackID]; ok && t.Available {
			m.top = append(m.top, t)
			if len(m.top) == 8 {
				break
			}
		}
	}
	count := func(a nativeGroup) int {
		n := 0
		for _, t := range a.tracks {
			n += plays[t.ID]
		}
		return n
	}
	sort.SliceStable(artists, func(i, j int) bool {
		a, b := count(artists[i]), count(artists[j])
		if a != b {
			return a > b
		}
		return len(artists[i].tracks) > len(artists[j].tracks)
	})
	m.artists = append([]nativeGroup(nil), artists[:min(12, len(artists))]...)
	for _, a := range albums {
		last := int64(0)
		available := false
		for _, t := range a.tracks {
			last = max(last, hist.LastPlayed[t.ID])
			available = available || t.Available
		}
		if available && now.Unix()-last > 30*86400 {
			m.forgotten = append(m.forgotten, a)
		}
	}
	sort.SliceStable(m.forgotten, func(i, j int) bool {
		a := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", seed, m.forgotten[i].key)))
		b := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", seed, m.forgotten[j].key)))
		return bytes.Compare(a[:], b[:]) < 0
	})
	m.forgotten = append([]nativeGroup(nil), m.forgotten[:min(12, len(m.forgotten))]...)
	return m
}

func nativeHomeGrid(w, count int) (int, int) {
	w = max(1, w)
	cols := max(1, min(max(1, count), min(7, (w+spaceMD)/(132+spaceMD))))
	return cols, max(1, (w-(cols-1)*spaceMD)/cols)
}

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

func (u *ui) nativeHomeModel(now time.Time) *nativeHomeOverview {
	day := now.Format("2006-01-02")
	if u.homeDirty || u.homeDay != day || u.homeData == nil {
		m := buildNativeHomeOverview(u.library.Tracks, u.history, now, u.homeSeed)
		u.homeData = &m
		u.homeDirty = false
		u.homeDay = day
	}
	return u.homeData
}

func nativeHomeCover(a nativeGroup) song {
	for _, t := range a.tracks {
		if t.CoverID != "" {
			return t
		}
	}
	if len(a.tracks) > 0 {
		return a.tracks[0]
	}
	return song{}
}

func (u *ui) homeOverview(g ctx, x, y, w, h int, p PlaybackState, cur song) {
	if w <= 0 || h <= 0 {
		return
	}
	now := time.Now()
	m := u.nativeHomeModel(now)
	if m.songCount == 0 {
		card(g, x, y, w, 164, radiusXL, surfaceRaised())
		u.emptyState(g, x+spaceXL, y+14, w-2*spaceXL, "Tu música empieza aquí", "Añade las carpetas de tu biblioteca local.")
		if u.button(g, "empty-add", x+spaceXL, y+106, min(w-40, 200), 38, icons.Plus, "Añadir música", coral) {
			u.chooseFolder()
		}
		return
	}
	u.homeList.Axis = layout.Vertical
	_, right := nativeShellGeometry(int(g.Metric.PxToDp(g.Constraints.Max.X)), u.shell.collapsed, u.shell.rightMode)
	duplicateCover := right > 0 && p.Path != "" && cur.ID != ""
	sections := []string{"hero", "mix"}
	if u.terminalChrome {
		sections = []string{"hero", "ficha-records", "mix"}
	}
	if u.vaporwaveChrome && len(m.newest) > 0 {
		sections = []string{"hero", "new", "mix"}
	}
	if u.mixtapeChrome && len(m.newest) > 0 {
		sections = []string{"hero", "mixtape-rack", "mix"}
	}
	if u.brutalistaChrome && w-16 >= 760 && len(m.recent) > 0 && len(m.top) > 0 {
		sections = append(sections, "editorial")
	} else {
		if len(m.recent) > 0 {
			sections = append(sections, "recent")
		}
		if len(m.top) > 0 {
			sections = append(sections, "top")
		}
	}
	if u.hasNativeScene() {
		sections = append(sections, "stats")
	}
	if len(m.newest) > 0 && !u.mixtapeChrome && !u.vaporwaveChrome {
		sections = append(sections, "new")
	}
	if len(m.artists) > 0 {
		sections = append(sections, "artists")
	}
	if len(m.forgotten) > 0 {
		sections = append(sections, "forgotten")
	}
	area(g, x, y, w, h, func(g ctx) {
		material.List(u.th, &u.homeList).Layout(g, len(sections), func(g ctx, i int) dim {
			ww := max(1, w-16)
			height := 0
			switch sections[i] {
			case "hero":
				if u.vaporwaveChrome && ww >= 280 {
					height = u.drawVaporwaveHomeHero(g, ww, p, cur, m)
				} else if u.mixtapeChrome && ww >= 300 {
					height = u.drawMixtapeHomeHero(g, ww, p, cur, m)
				} else if u.terminalChrome && ww >= 320 {
					height = u.drawTerminalHomeHero(g, ww, p, cur, m)
				} else if u.brutalistaChrome && ww >= 320 {
					height = u.drawBrutalistaHomeHero(g, ww, p, cur, m)
				} else {
					height = u.drawNativeHomeFeature(g, ww, p, cur, m, duplicateCover)
				}
			case "mixtape-rack":
				height = u.drawMixtapeRack(g, ww, "La estantería", m.newest)
			case "mix":
				height = u.homeMixes(g, ww, m)
			case "ficha-records":
				height = u.drawTerminalHomeRecords(g, ww, p, m)
			case "editorial":
				left := ww * 57 / 100
				area(g, 0, 0, left, 360, func(g ctx) {
					height = max(height, u.homeShelf(g, left, "recent", "Escuchado recientemente", m.recent, false, false))
				})
				area(g, left+12, 0, ww-left-12, 360, func(g ctx) {
					height = max(height, u.homeTopRanking(g, ww-left-12, p, m.top))
				})
			case "stats":
				if u.terminalChrome {
					height = u.drawTerminalCollectionStats(g, ww, m)
				} else {
					height = u.brutalistaCollectionStats(g, ww, m)
				}
			case "recent":
				height = u.homeShelf(g, ww, "recent", "Escuchado recientemente", m.recent, false, false)
			case "new":
				height = u.homeShelf(g, ww, "new", "Álbumes recientes", m.newest, false, false)
			case "artists":
				height = u.homeShelf(g, ww, "artists", "Tus artistas", m.artists, true, false)
			case "forgotten":
				height = u.homeShelf(g, ww, "forgotten", "Redescubre", m.forgotten, false, true)
			case "top":
				height = u.homeTopRanking(g, ww, p, m.top)

			}
			return dim{Size: image.Pt(px(g, ww), px(g, height))}
		})
	})
}

// One surface rather than a border around every track. Each row retains a
// stable clickable ID and the ranked listening order.
func (u *ui) homeTopRanking(g ctx, w int, p PlaybackState, tracks []song) int {
	n := min(5, len(tracks))
	const top, pad = 38, 6
	height := 2*pad + n*nativeHomeRankRowHeight
	u.sectionTitle(g, 0, 0, w, 34, "Lo que más escuchas")
	if !u.terminalChrome {
		framedBox(g, 0, top, w, height, radiusXL, 1, panel, line)
	}
	area(g, pad, top+pad, w-2*pad, n*nativeHomeRankRowHeight, func(g ctx) {
		q := nativeHomeRankRowGeometry(w - 2*pad)
		for i, t := range tracks[:n] {
			y := i * nativeHomeRankRowHeight
			area(g, 0, y, q.Row.Dx(), q.Row.Dy(), func(g ctx) {
				selected := p.Path != "" && p.Path == t.Path
				if selected {
					box(g, 0, 2, q.Row.Dx(), q.Row.Dy()-4, radiusMD, blendTheme(panel, coral, 8))
				}
				hit := u.button(g, "top:"+t.ID, 0, 0, q.Row.Dx(), q.Row.Dy(), nil, "", ink{}, "Reproducir "+t.Title)
				tone := muted
				titleTone := fg
				if selected {
					tone = coral
					titleTone = coral
				}
				u.playbackAlignedText(g, q.Rank.Min.X, q.Rank.Min.Y, q.Rank.Dx(), q.Rank.Dy(), fmt.Sprintf("%02d", i+1), nativeTextStyle{Size: typeUI, Color: tone, Align: text.Middle})
				u.artRounded(g, q.Art.Min.X, q.Art.Min.Y, q.Art.Dx(), t, 96, radiusSM)
				u.text(g, q.Title.Min.X, q.Title.Min.Y, q.Title.Dx(), q.Title.Dy(), t.Title, nativeTextStyle{Size: typeBody, Bold: true, Color: titleTone})
				u.caption(g, q.Artist.Min.X, q.Artist.Min.Y, q.Artist.Dx(), q.Artist.Dy(), t.Artist, muted)
				u.playbackAlignedText(g, q.Duration.Min.X, q.Duration.Min.Y, q.Duration.Dx(), q.Duration.Dy(), clock(t.DurationSeconds), nativeTextStyle{Size: typeCaption, Color: muted, Align: text.End})
				if hit {
					u.playNativeMix(append(append([]song(nil), tracks[i:]...), tracks[:i]...))
				}
			})
			if i+1 < n {
				divider(g, q.Title.Min.X, y+q.Row.Dy()-1, q.Row.Dx()-q.Title.Min.X-8)
			}
		}
	})
	return top + height + spaceMD
}

func (u *ui) drawNativeHomeFeature(g ctx, w int, p PlaybackState, cur song, m *nativeHomeOverview, duplicateCover bool) int {
	geo := nativeHomeHeroGeometry(w)
	u.homeHero(g, geo.Feature, p, cur, m, duplicateCover)
	if !geo.Stats.Empty() {
		u.drawNativeHomeStats(g, geo.Stats, m)
	}
	return geo.Feature.Dy() + spaceLG
}
func (u *ui) nativeHomeHeroCopy(p PlaybackState, cur song, m *nativeHomeOverview) (song, string, string, string) {
	track := cur
	title, detail, eyebrow := "Vuelve a tu música", "Elige una canción y vuelve a conectar con tu biblioteca.", "TU ESPACIO MUSICAL"
	if p.Path != "" && cur.ID != "" {
		title = cur.Title
		detail = cur.Artist + " · " + cur.Album
		eyebrow = "AHORA EN TU REPRODUCTOR"
	}
	if p.Path == "" && u.history.Resume != nil {
		if t, ok := u.byID[u.history.Resume.TrackID]; ok {
			track = t
			title = t.Title
			detail = t.Artist + " · Continúa desde donde lo dejaste"
			eyebrow = "CONTINÚA ESCUCHANDO"
		}
	}
	if track.ID == "" && len(m.daily) > 0 {
		track = m.daily[0]
	}
	return track, title, detail, eyebrow
}
func (u *ui) nativeHomeHeroAction(p PlaybackState, m *nativeHomeOverview) {
	if p.Path != "" {
		u.control("toggle", 0)
	} else if u.history.Resume != nil {
		u.send(func(s *LibraryService) error { return s.ResumeListening() })
	} else if len(m.daily) > 0 {
		u.playNativeMix(m.daily)
	}
}
func (u *ui) homeHero(g ctx, r image.Rectangle, p PlaybackState, cur song, m *nativeHomeOverview, duplicateCover bool) {
	track, title, detail, eyebrow := u.nativeHomeHeroCopy(p, cur, m)
	u.drawThemeHero(g, r, u.nativeLibraryTint(track))
	c := nativeHomeHeroContentGeometry(r, duplicateCover)
	if !c.Art.Empty() {
		u.artRounded(g, c.Art.Min.X, c.Art.Min.Y, c.Art.Dx(), track, 256, radiusXL)
	}
	u.text(g, c.Eyebrow.Min.X, c.Eyebrow.Min.Y, c.Eyebrow.Dx(), c.Eyebrow.Dy(), eyebrow, nativeTextStyle{Size: typeMicro, Color: coral, Bold: true})
	u.drawNativeFittedTitle(g, c.Title, title, c.TitleSize, fg)
	u.text(g, c.Detail.Min.X, c.Detail.Min.Y, c.Detail.Dx(), c.Detail.Dy(), detail, nativeTextStyle{Size: typeUI, Color: fg})

	label, ic := "Continuar", icons.PlayFilled
	if p.IsPlaying {
		label = "Pausar"
		ic = icons.PauseFilled
	}
	if u.button(g, "resume", c.Action.Min.X, c.Action.Min.Y, c.Action.Dx(), c.Action.Dy(), ic, label, coral) {
		u.nativeHomeHeroAction(p, m)
	}
}
func (u *ui) drawNativeHomeStats(g ctx, r image.Rectangle, m *nativeHomeOverview) {
	box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusXL, panel)
	u.cardTitle(g, r.Min.X+14, r.Min.Y+6, r.Dx()-28, 30, "Tu colección")
	values := [4]struct {
		label, value string
		icon         []byte
	}{
		{"Canciones", fmt.Sprint(m.songCount), icons.Music2},
		{"Álbumes", fmt.Sprint(m.albumCount), icons.Disc3},
		{"Artistas", fmt.Sprint(m.artistCount), icons.Mic},
		{"Duración", fmt.Sprintf("%d h %02d min", m.seconds/3600, m.seconds%3600/60), icons.History},
	}
	for i, v := range values {
		c := nativeHomeStatsRowGeometry(r, i)
		icon(g, c.Icon.Min.X, c.Icon.Min.Y, c.Icon.Dx(), v.icon, coral)
		u.caption(g, c.Label.Min.X, c.Label.Min.Y, c.Label.Dx(), c.Label.Dy(), v.label, muted)
		u.playbackAlignedText(g, c.Value.Min.X, c.Value.Min.Y, c.Value.Dx(), c.Value.Dy(), v.value, nativeTextStyle{Size: typeUI, Bold: true, Align: text.End})
	}

}
func (u *ui) homeMixes(g ctx, w int, m *nativeHomeOverview) int {
	entries := []struct {
		id, title, sub string
		ic             []byte
		tracks         []song
	}{
		{"allmix", "Toda tu música", "Aleatorio", icons.Shuffle, m.all},
		{"favmix", "Tus favoritas", fmt.Sprintf("%d canciones", len(m.favorites)), icons.HeartFilled, m.favorites},
		{"dailymix", "Mezcla del día", "Una selección para ti", icons.PlayFilled, m.daily},
	}
	geo := nativeHomeMixGeometry(w)
	u.sectionTitle(g, 0, 0, w, 30, "Elige tu momento")
	for i, e := range entries {
		r := geo.Cards[i]
		c := nativeHomeMixCardGeometry(r, len(e.tracks) > 0)
		fill := blendTheme(panel, coral, 8+i*4)
		if u.terminalChrome {
			divider(g, r.Min.X, r.Min.Y, r.Dx())
			divider(g, r.Min.X, r.Max.Y-1, r.Dx())
		} else if u.brutalistaChrome {
			framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, panel, lineStrong())
			box(g, r.Min.X, r.Min.Y, 3, r.Dy(), 0, coral)
		} else {
			box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), radiusLG, fill)
		}
		if !c.Icon.Empty() {
			box(g, c.Icon.Min.X, c.Icon.Min.Y, c.Icon.Dx(), c.Icon.Dy(), radiusMD, blendTheme(fill, coral, 12))
			icon(g, c.Icon.Min.X+5, c.Icon.Min.Y+5, 22, e.ic, coral)
		}
		if !c.Art.Empty() {
			u.artRounded(g, c.Art.Min.X, c.Art.Min.Y, c.Art.Dx(), e.tracks[0], 96, radiusMD)
		}
		u.text(g, c.Title.Min.X, c.Title.Min.Y, c.Title.Dx(), c.Title.Dy(), e.title, nativeTextStyle{Size: typeTitle, Bold: true})
		u.caption(g, c.Subtitle.Min.X, c.Subtitle.Min.Y, c.Subtitle.Dx(), c.Subtitle.Dy(), e.sub, muted)
		if u.button(g, e.id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), nil, "", ink{}, e.title) {
			if e.id == "allmix" {
				// A shuffled deterministic view of the complete available library.
				u.send(func(s *LibraryService) error {
					ids := make([]string, 0, len(e.tracks))
					for _, t := range e.tracks {
						if t.Available {
							ids = append(ids, t.ID)
						}
					}
					if len(ids) == 0 {
						return nil
					}
					at := rand.IntN(len(ids))
					s.SetQueue(ids, at)
					s.SetShuffle(true)
					return s.PlayTrack(ids[at])
				})
				u.queueDirty = true
			} else {
				u.playNativeMix(e.tracks)
			}
		}
	}
	return geo.Height
}

func (u *ui) homeShelf(g ctx, w int, id, title string, items []nativeGroup, artist, refresh bool) int {
	cols, n := nativeHomeGrid(w, len(items))
	if u.vaporwaveChrome && cols > 6 {
		cols = 6
		n = max(1, (w-(cols-1)*spaceMD)/cols)
	}
	u.sectionTitle(g, 0, 0, max(1, w-108), 36, title)
	action := "Ver todos"
	if refresh {
		action = "Otros"
	}
	if u.button(g, "home-action-"+id, w-100, 4, 100, 28, nil, action, ink{}) {
		if refresh {
			u.homeSeed++
			u.homeDirty = true
		} else if artist {
			u.navigate("Artistas")
		} else {
			u.navigate("Álbumes")
		}
	}
	n = min(n, 200)
	d := nativeHomeShelfTileGeometry(n)
	if u.vaporwaveChrome {
		d = nativeVaporwaveTileGeometry(n)
	}
	height := 44 + d.Card.Dy() + 12
	for i, a := range items[:min(cols, len(items))] {
		xx := i * (n + spaceMD)
		if u.vaporwaveChrome {
			u.drawVaporwaveGroupTile(g, xx, 42, n, a, !artist, "home:"+id+":"+a.key, d, true, i+1)
		} else {
			u.drawNativeGroupTileLayout(g, xx, 42, n, a, !artist, "home:"+id+":"+a.key, d, true)
		}
	}
	return height
}
