//go:build gio

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"image"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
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
		card(g, x, y, w, 190, radiusXL, surfaceRaised())
		icon(g, x+spaceXL, y+spaceXL, 32, icons.ContentAdd, coral)
		u.emptyState(g, x+spaceXL, y+60, w-2*spaceXL, "Tu música empieza aquí", "Añade las carpetas de tu biblioteca local.")
		if u.button(g, "empty-add", x+spaceXL, y+140, min(w-40, 200), 38, icons.ContentAdd, "Añadir música", coral) {
			u.chooseFolder()
		}
		return
	}
	u.homeList.Axis = layout.Vertical
	sections := []string{"hero", "mix"}
	if len(m.recent) > 0 {
		sections = append(sections, "recent")
	}
	if len(m.top) > 0 {
		sections = append(sections, "top")
	}
	if len(m.newest) > 0 {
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
				height = 204
				u.homeHero(g, ww, 188, p, cur, m)
			case "mix":
				height = 104
				u.homeMixes(g, ww, m)
			case "recent":
				height = u.homeShelf(g, ww, "recent", "Escuchado recientemente", m.recent, false, false)
			case "new":
				height = u.homeShelf(g, ww, "new", "Álbumes recientes", m.newest, false, false)
			case "artists":
				height = u.homeShelf(g, ww, "artists", "Tus artistas", m.artists, true, false)
			case "forgotten":
				height = u.homeShelf(g, ww, "forgotten", "Redescubre", m.forgotten, false, true)
			case "top":
				n := min(5, len(m.top))
				height = 42 + n*46 + 14
				u.sectionTitle(g, 0, 0, ww, 36, "Lo que más escuchas")
				for i, t := range m.top[:n] {
					yy := 38 + i*46
					if u.buttonLeading(g, fmt.Sprintf("top%d", i), 0, yy, ww, 42, nil, "", line, t.Title) {
						u.playNativeMix(append(append([]song(nil), m.top[i:]...), m.top[:i]...))
					}
					u.art(g, 10, yy+4, 34, t)
					u.text(g, 54, yy, ww-106, 22, t.Title, nativeTextStyle{Size: typeUI, Bold: true})
					u.caption(g, 54, yy+22, ww-106, 17, t.Artist, muted)
					u.caption(g, ww-58, yy, 52, 42, clock(t.DurationSeconds), muted)
				}
			}
			return dim{Size: image.Pt(px(g, ww), px(g, height))}
		})
	})
}

func (u *ui) homeHero(g ctx, w, h int, p PlaybackState, cur song, m *nativeHomeOverview) {
	fill := blendTheme(panel, coral, 14)
	cardRaised(g, 0, 0, w, h, radiusXL, fill)
	func() {
		defer clip.UniformRRect(image.Rect(px(g, 1), px(g, 1), px(g, w-1), px(g, h-1)), px(g, radiusXL-1)).Push(g.Ops).Pop()
		paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Stop2: f32.Pt(float32(px(g, w)), float32(px(g, h))), Color1: blendTheme(panel, coral, 24), Color2: panel}.Add(g.Ops)
		paint.PaintOp{}.Add(g.Ops)
	}()
	n := min(156, max(70, w/3))
	artX := w - n - spaceXL
	heroTrack := cur
	textW := max(1, artX-2*spaceXL)
	u.caption(g, spaceXL, 12, textW, 26, "TU BIBLIOTECA LOCAL", coral)
	title := "Vuelve a tu música"
	detail := "Escoge algo para escuchar"
	if p.Path != "" && cur.ID != "" {
		title = cur.Title
		detail = cur.Artist + " · " + cur.Album
	}
	if p.Path == "" && u.history.Resume != nil {
		if t, ok := u.byID[u.history.Resume.TrackID]; ok {
			title = t.Title
			detail = "Sigue donde lo dejaste"
			heroTrack = t
		}
	}
	u.artSize(g, artX, (h-n)/2, n, heroTrack, 256)
	u.text(g, spaceXL, 44, textW, 45, title, nativeTextStyle{Size: typePageTitle, Bold: true})
	u.caption(g, spaceXL, 89, textW, 30, detail, fg)
	label := "Continuar"
	ic := icons.AVPlayArrow
	if p.IsPlaying {
		label = "Pausar"
		ic = icons.AVPause
	}
	if u.button(g, "resume", spaceXL, 128, min(textW, 170), 40, ic, label, coral) {
		if p.Path != "" {
			u.control("toggle", 0)
		} else if u.history.Resume != nil {
			u.send(func(s *LibraryService) error { return s.ResumeListening() })
		} else if len(m.daily) > 0 {
			u.playNativeMix(m.daily)
		}
	}
}

func (u *ui) homeMixes(g ctx, w int, m *nativeHomeOverview) {
	entries := []struct {
		id, title, sub string
		ic             []byte
		tracks         []song
	}{
		{"allmix", "Toda tu música", "Aleatorio", icons.AVShuffle, m.all},
		{"favmix", "Tus favoritas", fmt.Sprintf("%d canciones", len(m.favorites)), icons.ActionFavorite, m.favorites},
		{"dailymix", "Mezcla del día", "Una selección para ti", icons.AVPlayArrow, m.daily},
	}
	cw := max(1, (w-2*spaceMD)/3)
	for i, e := range entries {
		xx := i * (cw + spaceMD)
		card(g, xx, 2, cw, 84, radiusLG, surfaceRaised())
		n := min(44, max(24, cw/4))
		for j := 0; j < min(2, len(e.tracks)); j++ {
			u.art(g, xx+10+j*10, 14+j*8, n, e.tracks[j])
		}
		if len(e.tracks) == 0 {
			icon(g, xx+12, 26, iconLG, e.ic, coral)
		}
		tx := xx + n + 24
		tw := max(1, cw-n-30)
		u.text(g, tx, 10, tw, 30, e.title, nativeTextStyle{Size: typeTitle, Bold: true})
		u.caption(g, tx, 40, tw, 30, e.sub, muted)
		if u.button(g, e.id, xx, 2, cw, 84, nil, "", ink{}, e.title) {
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
}

func (u *ui) homeShelf(g ctx, w int, id, title string, items []nativeGroup, artist, refresh bool) int {
	cols, n := nativeHomeGrid(w, len(items))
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
	height := 44 + n + 52
	for i, a := range items[:min(cols, len(items))] {
		xx := i * (n + spaceMD)
		art := nativeHomeCover(a)
		card(g, xx, 42, n, n+43, radiusLG, surfaceRaised())
		if artist && art.CoverID == "" {
			box(g, xx+8, 50, n-16, n-16, radiusPill, active)
			words := strings.Fields(a.name)
			initials := ""
			for j := 0; j < min(2, len(words)); j++ {
				initials += strings.ToUpper(string([]rune(words[j])[0]))
			}
			u.text(g, xx+16, 50, n-32, n-16, initials, nativeTextStyle{Size: typeDisplay, Bold: true})
		} else {
			r := radiusMD
			if artist {
				r = radiusPill
			}
			u.artRounded(g, xx+5, 47, n-10, art, 96, r)
		}
		u.text(g, xx+8, 42+n-1, n-16, 25, a.name, nativeTextStyle{Size: typeUI, Bold: true})
		sub := a.artist
		if artist {
			sub = fmt.Sprintf("%d canciones", len(a.tracks))
		}
		u.caption(g, xx+8, 42+n+23, n-16, 18, sub, muted)
		if u.button(g, fmt.Sprintf("home-%s-%d", id, i), xx, 42, n, n+43, nil, "", ink{}, a.name) {
			u.openNativeGroup(a, !artist)
		}
	}
	return height
}
