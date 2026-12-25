//go:build gio

package main

import (
	"fmt"
	"image"
)

const nativeLibraryRowHeight = 54

type nativeLibraryToolbarLayout struct{ Play, Shuffle, Sort, Remove image.Rectangle }

func nativeLibraryToolbarGeometry(w int, remove bool) nativeLibraryToolbarLayout {
	play := min(180, max(110, w/3))
	mix, sortWidth := 122, 132
	if w < 520 {
		mix, sortWidth = 42, 100
	}
	g := nativeLibraryToolbarLayout{Play: image.Rect(0, 0, play, 42), Shuffle: image.Rect(play+8, 0, play+8+mix, 42)}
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

type nativeTrackColumns struct{ Number, Cover, Title, Artist, Album, Duration, Favorite image.Rectangle }

func nativeLibraryTrackColumns(w int, favorite bool) nativeTrackColumns {
	h := nativeLibraryRowHeight
	c := nativeTrackColumns{Number: image.Rect(4, 0, 30, h), Cover: image.Rect(34, 7, 74, 47)}
	end := w
	if favorite {
		c.Favorite = image.Rect(w-36, 9, w-2, 45)
		end = w - 44
	}
	c.Duration = image.Rect(end-48, 0, end, h)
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

type nativeHomeHeroLayout struct{ Feature, Stats image.Rectangle }

func nativeHomeHeroGeometry(w int) nativeHomeHeroLayout {
	if w >= 760 {
		stats := min(270, w/3)
		return nativeHomeHeroLayout{image.Rect(0, 0, w-stats-spaceMD, 218), image.Rect(w-stats, 0, w, 218)}
	}
	return nativeHomeHeroLayout{Feature: image.Rect(0, 0, w, 204)}
}

type nativeLibraryDetailLayout struct{ Hero, Art, Copy, Back image.Rectangle }

func nativeLibraryDetailGeometry(w int) nativeLibraryDetailLayout {
	h, n := 140, 110
	if w >= 740 {
		h, n = 162, 132
	}
	art := image.Rect(14, (h-n)/2, 14+n, (h+n)/2)
	back := image.Rect(w-116, 12, w-12, 44)
	copy := image.Rect(art.Max.X+16, 12, back.Min.X-8, h-12)
	return nativeLibraryDetailLayout{image.Rect(0, 0, w, h), art, copy, back}
}

type nativeLibraryTileLayout struct{ Card, Art, Title, Subtitle, Play image.Rectangle }

func nativeLibraryTileGeometry(w int) nativeLibraryTileLayout {
	return nativeLibraryTileLayout{
		Card:     image.Rect(0, 0, w, w+68),
		Art:      image.Rect(8, 8, w-8, w-8),
		Title:    image.Rect(10, w+2, w-47, w+30),
		Subtitle: image.Rect(10, w+30, w-47, w+60),
		Play:     image.Rect(w-42, w+16, w-8, w+50),
	}
}

type nativeTrackSummary struct{ Count, Available, Favorites, Seconds int }

func nativeLibraryTrackSummary(rows []song) nativeTrackSummary {
	out := nativeTrackSummary{Count: len(rows)}
	for _, t := range rows {
		out.Seconds += max(0, t.DurationSeconds)
		if t.Available {
			out.Available++
		}
		if t.Favorite {
			out.Favorites++
		}
	}
	return out
}
func nativeLibraryDuration(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d h %02d min", seconds/3600, seconds%3600/60)
	}
	if seconds >= 60 {
		return fmt.Sprintf("%d min", seconds/60)
	}
	return fmt.Sprintf("%d s", max(0, seconds))
}

type nativeHomeMixLayout struct {
	Cards  [3]image.Rectangle
	Height int
}

// Keep the action cards on one row only while each has enough room for copy.
func nativeHomeMixGeometry(w int) nativeHomeMixLayout {
	w = max(1, w)
	const top, height = 36, 78
	out := nativeHomeMixLayout{}
	for i := range out.Cards {
		if w >= 760 {
			usable := w - 2*spaceMD
			x := i*usable/3 + i*spaceMD
			end := (i+1)*usable/3 + i*spaceMD
			out.Cards[i] = image.Rect(x, top, end, top+height)
		} else {
			y := top + i*(height+spaceSM)
			out.Cards[i] = image.Rect(0, y, w, y+height)
		}
	}
	out.Height = out.Cards[2].Max.Y + spaceMD
	return out
}

type nativeHomeMixCardLayout struct {
	Icon, Art, Title, Subtitle image.Rectangle
}

func nativeHomeMixCardGeometry(card image.Rectangle, cover bool) nativeHomeMixCardLayout {
	out := nativeHomeMixCardLayout{}
	x, end := card.Min.X+spaceMD, card.Max.X-spaceMD
	center := (card.Min.Y + card.Max.Y) / 2
	if card.Dx() >= 206 {
		out.Icon = image.Rect(x, center-16, x+32, center+16)
		x = out.Icon.Max.X + spaceMD
	}
	if cover && card.Dx() >= 290 {
		out.Art = image.Rect(end-52, center-26, end, center+26)
		end = out.Art.Min.X - spaceMD
	}
	end = max(x, end)
	out.Title = image.Rect(x, center-21, end, center+3)
	out.Subtitle = image.Rect(x, center+3, end, center+21)
	return out
}
