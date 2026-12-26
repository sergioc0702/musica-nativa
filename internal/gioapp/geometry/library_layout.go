//go:build !wails

package geometry

import "image"

const LibraryRowHeight = 54

type LibraryToolbarLayout struct{ Play, Shuffle, Sort, Remove image.Rectangle }

func LibraryToolbarGeometry(w int, remove bool) LibraryToolbarLayout {
	play := min(180, max(110, w/3))
	mix, sortWidth := 122, 132
	if w < 520 {
		mix, sortWidth = 42, 100
	}
	g := LibraryToolbarLayout{Play: image.Rect(0, 0, play, 42), Shuffle: image.Rect(play+8, 0, play+8+mix, 42)}
	end := w
	if remove {
		rw := 42
		if w >= 650 {
			rw = 118
		}
		g.Remove = image.Rect(end-rw, 0, end, 42)
		end -= rw + 8
	}
	g.Sort = image.Rect(end-sortWidth, 0, end, 42)
	return g
}

type TrackColumns struct{ Number, Cover, Title, Artist, Album, Duration, Favorite image.Rectangle }

func LibraryTrackColumns(w int, favorite bool) TrackColumns {
	h := LibraryRowHeight
	c := TrackColumns{Number: image.Rect(4, 0, 30, h), Cover: image.Rect(34, 7, 74, 47)}
	end := w
	if favorite {
		c.Favorite = image.Rect(w-36, 9, w-2, 45)
		end = w - 44
	}
	c.Duration = image.Rect(end-60, 0, end, h)
	textEnd := c.Duration.Min.X - 10
	if w < 680 {
		c.Title = image.Rect(84, 0, textEnd, h)
	} else {
		space := textEnd - 84
		t := 84 + space*40/100
		a := 84 + space*69/100
		c.Title = image.Rect(84, 0, t-8, h)
		c.Artist = image.Rect(t, 0, a-8, h)
		c.Album = image.Rect(a, 0, textEnd, h)
	}
	return c
}

// Header labels share exact horizontal coordinates with their row cells.
func TrackHeaderCells(c TrackColumns) [4]image.Rectangle {
	var out [4]image.Rectangle
	for i, r := range []image.Rectangle{c.Title, c.Artist, c.Album, c.Duration} {
		if !r.Empty() {
			out[i] = image.Rect(r.Min.X, 0, r.Max.X, 36)
		}
	}
	return out
}

func TrackTableHeight(available, rows int) int {
	if available <= 0 {
		return 0
	}
	return min(available, 40+max(0, rows)*LibraryRowHeight+4)
}

type HomeHeroLayout struct{ Feature, Stats image.Rectangle }

func HomeHeroGeometry(w int) HomeHeroLayout {
	const h = 174
	if w >= 760 {
		stats := min(280, w/3)
		return HomeHeroLayout{image.Rect(0, 0, w-stats-SpaceMD, h), image.Rect(w-stats, 0, w, h)}
	}
	return HomeHeroLayout{Feature: image.Rect(0, 0, w, h)}
}

// Reserve two complete title lines independently of the available width.
// If the now-playing panel already displays the cover, don't repeat it.
type HomeHeroContentLayout struct {
	Eyebrow, Title, Detail, Action, Art image.Rectangle
	TitleSize, LineHeight               int
}

func HomeHeroContentGeometry(r image.Rectangle, duplicateCover bool) HomeHeroContentLayout {
	x, end := r.Min.X+20, r.Max.X-20
	out := HomeHeroContentLayout{TitleSize: 28, LineHeight: 32}
	if !duplicateCover && r.Dx() >= 480 {
		n := min(136, r.Dx()/4)
		out.Art = image.Rect(r.Max.X-14-n, r.Min.Y+(r.Dy()-n)/2, r.Max.X-14, r.Min.Y+(r.Dy()+n)/2)
		end = out.Art.Min.X - 16
	}
	if end-x < 350 {
		out.TitleSize = 24
		out.LineHeight = 28
	}
	out.Eyebrow = image.Rect(x, r.Min.Y+8, end, r.Min.Y+29)
	out.Title = image.Rect(x, r.Min.Y+30, end, r.Min.Y+96)
	out.Detail = image.Rect(x, r.Min.Y+97, end, r.Min.Y+122)
	out.Action = image.Rect(x, r.Max.Y-46, min(end, x+172), r.Max.Y-10)
	return out
}

type HomeStatsRowLayout struct{ Icon, Label, Value image.Rectangle }

func HomeStatsRowGeometry(r image.Rectangle, i int) HomeStatsRowLayout {
	y := r.Min.Y + 41 + i*30
	end := r.Max.X - 14
	v := image.Rect(end-112, y, end, y+29)
	return HomeStatsRowLayout{
		Icon:  image.Rect(r.Min.X+14, y+5, r.Min.X+32, y+23),
		Label: image.Rect(r.Min.X+42, y, v.Min.X-6, y+29),
		Value: v,
	}
}

const HomeRankRowHeight = 50

type HomeRankRowLayout struct{ Row, Rank, Art, Title, Artist, Duration image.Rectangle }

func HomeRankRowGeometry(w int) HomeRankRowLayout {
	return HomeRankRowLayout{
		Row:      image.Rect(0, 0, w, HomeRankRowHeight),
		Rank:     image.Rect(2, 0, 34, HomeRankRowHeight),
		Art:      image.Rect(40, 6, 78, 44),
		Title:    image.Rect(90, 3, w-72, 26),
		Artist:   image.Rect(90, 26, w-72, 46),
		Duration: image.Rect(w-64, 0, w-8, HomeRankRowHeight),
	}
}

type LibraryDetailLayout struct{ Hero, Art, Copy, Back image.Rectangle }

func LibraryDetailGeometry(w int) LibraryDetailLayout {
	h, n := 140, 110
	if w >= 740 {
		h, n = 162, 132
	}
	art := image.Rect(14, (h-n)/2, 14+n, (h+n)/2)
	back := image.Rect(w-116, 12, w-12, 44)
	copy := image.Rect(art.Max.X+16, 12, back.Min.X-8, h-12)
	return LibraryDetailLayout{image.Rect(0, 0, w, h), art, copy, back}
}

type LibraryTileLayout struct{ Card, Art, Title, Subtitle, Play image.Rectangle }

func LibraryTileGeometry(w int) LibraryTileLayout {
	return LibraryTileLayout{
		Card:     image.Rect(0, 0, w, w+68),
		Art:      image.Rect(8, 8, w-8, w-8),
		Title:    image.Rect(10, w+2, w-47, w+30),
		Subtitle: image.Rect(10, w+30, w-47, w+60),
		Play:     image.Rect(w-42, w+16, w-8, w+50),
	}
}

// The home shelf has its play control over the artwork, leaving the
// entire metadata width for two title lines and a full-width subtitle.
func HomeShelfTileGeometry(w int) LibraryTileLayout {
	return LibraryTileLayout{
		Card:     image.Rect(0, 0, w, w+59),
		Art:      image.Rect(8, 8, w-8, w-8),
		Title:    image.Rect(10, w-2, w-10, w+35),
		Subtitle: image.Rect(10, w+35, w-10, w+55),
		Play:     image.Rect(w-48, w-48, w-14, w-14),
	}
}

type HomeMixLayout struct {
	Cards  [3]image.Rectangle
	Height int
}

// Keep the action cards on one row only while each has enough room for copy.
func HomeMixGeometry(w int) HomeMixLayout {
	w = max(1, w)
	const top, height = 36, 64
	out := HomeMixLayout{}
	for i := range out.Cards {
		if w >= 760 {
			usable := w - 2*SpaceMD
			x := i*usable/3 + i*SpaceMD
			end := (i+1)*usable/3 + i*SpaceMD
			out.Cards[i] = image.Rect(x, top, end, top+height)
		} else {
			y := top + i*(height+SpaceSM)
			out.Cards[i] = image.Rect(0, y, w, y+height)
		}
	}
	out.Height = out.Cards[2].Max.Y + SpaceMD
	return out
}

type HomeMixCardLayout struct {
	Icon, Art, Title, Subtitle image.Rectangle
}

func HomeMixCardGeometry(card image.Rectangle, cover bool) HomeMixCardLayout {
	out := HomeMixCardLayout{}
	x, end := card.Min.X+SpaceMD, card.Max.X-SpaceMD
	center := (card.Min.Y + card.Max.Y) / 2
	if card.Dx() >= 206 {
		out.Icon = image.Rect(x, center-16, x+32, center+16)
		x = out.Icon.Max.X + SpaceMD
	}
	if cover && card.Dx() >= 290 {
		out.Art = image.Rect(end-52, center-26, end, center+26)
		end = out.Art.Min.X - SpaceMD
	}
	end = max(x, end)
	out.Title = image.Rect(x, center-21, end, center+3)
	out.Subtitle = image.Rect(x, center+3, end, center+21)
	return out
}
