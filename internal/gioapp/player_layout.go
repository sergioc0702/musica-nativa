//go:build gio

package gioapp

import "image"

const nativePlayerWideHeight = 78
const nativePlayerWideBreakpoint = 1200

func nativePlayerHeightForWidth(w int) int {
	if w >= nativePlayerWideBreakpoint {
		return nativePlayerWideHeight
	}
	return nativePlayerHeight
}

type playerRegions struct{ left, center, right int }

func nativePlayerGeometry(w int) playerRegions {
	left := min(330, max(245, w/4))
	right := min(338, max(220, w/4))
	return playerRegions{left, w - left - right, right}
}

type nativePlayerLayout struct {
	Bar, Track, Transport, Timeline, Seek, Tools, Volume image.Rectangle
	Artwork, TrackCopy, Favorite                         image.Rectangle
	Elapsed, Duration                                    image.Rectangle
	VolumeMute, VolumeSlider, VolumeValue                image.Rectangle
	Controls                                             [5]image.Rectangle
	ToolButtons                                          [3]image.Rectangle
	Wide                                                 bool
}

func centeredPlayerRect(x, w, cy, h int) image.Rectangle {
	return image.Rect(x, cy-h/2, x+w, cy-h/2+h)
}
func nativePlayerControlLayout(w, y int) nativePlayerLayout {
	h := nativePlayerHeightForWidth(w)
	c := nativePlayerLayout{Bar: image.Rect(8, y+3, w-8, y+h-7), Wide: w >= nativePlayerWideBreakpoint}
	cy := (c.Bar.Min.Y + c.Bar.Max.Y) / 2
	const transportW, toolsW = 232, 112
	if c.Wide {
		x, end := 20, w-20
		trackW := min(400, max(230, w*21/100))
		volumeW := min(250, max(156, w/8))
		c.Track = centeredPlayerRect(x, trackW, cy, 60)
		c.Transport = centeredPlayerRect(c.Track.Max.X+12, transportW, cy, 52)
		c.Volume = centeredPlayerRect(end-volumeW, volumeW, cy, 36)
		c.Tools = centeredPlayerRect(c.Volume.Min.X-toolsW-12, toolsW, cy, 36)
		tx := c.Transport.Max.X + 12
		c.Timeline = centeredPlayerRect(tx, c.Tools.Min.X-12-tx, cy, 34)
	} else {
		regions := nativePlayerGeometry(w)
		left, right := regions.left, w-regions.right
		center := (left + right) / 2
		c.Track = centeredPlayerRect(18, left-28, cy, 68)
		c.Transport = image.Rect(center-transportW/2, y+4, center+transportW/2, y+52)
		c.Timeline = image.Rect(left+4, y+53, right-4, y+87)
		c.Tools = image.Rect(right+8, y+6, w-18, y+42)
		c.Volume = image.Rect(right+8, y+51, w-18, y+87)
	}
	artSize := 52
	if !c.Wide {
		artSize = 48
	}
	tc := (c.Track.Min.Y + c.Track.Max.Y) / 2
	c.Artwork = centeredPlayerRect(c.Track.Min.X, artSize, tc, artSize)
	c.Favorite = centeredPlayerRect(c.Track.Max.X-32, 32, tc, 32)
	c.TrackCopy = image.Rect(c.Artwork.Max.X+10, c.Track.Min.Y, c.Favorite.Min.X-8, c.Track.Max.Y)
	const timeW = 46
	c.Elapsed = image.Rect(c.Timeline.Min.X, c.Timeline.Min.Y, c.Timeline.Min.X+timeW, c.Timeline.Max.Y)
	c.Duration = image.Rect(c.Timeline.Max.X-timeW, c.Timeline.Min.Y, c.Timeline.Max.X, c.Timeline.Max.Y)
	c.Seek = image.Rect(c.Elapsed.Max.X+5, c.Timeline.Min.Y, c.Duration.Min.X-5, c.Timeline.Max.Y)
	sizes := [5]int{34, 36, 48, 36, 34}
	total := 0
	for _, size := range sizes {
		total += size
	}
	total += 8 * 4
	x := c.Transport.Min.X + (c.Transport.Dx()-total)/2
	centerY := (c.Transport.Min.Y + c.Transport.Max.Y) / 2
	for i, size := range sizes {
		c.Controls[i] = centeredPlayerRect(x, size, centerY, size)
		x += size + 8
	}
	toolX := c.Tools.Min.X + (c.Tools.Dx()-108)/2
	toolY := (c.Tools.Min.Y + c.Tools.Max.Y) / 2
	for i := range c.ToolButtons {
		c.ToolButtons[i] = centeredPlayerRect(toolX+38*i, 32, toolY, 32)
	}
	vcy := (c.Volume.Min.Y + c.Volume.Max.Y) / 2
	c.VolumeMute = centeredPlayerRect(c.Volume.Min.X+2, 32, vcy, 32)
	c.VolumeValue = image.Rect(c.Volume.Max.X-40, c.Volume.Min.Y, c.Volume.Max.X, c.Volume.Max.Y)
	c.VolumeSlider = image.Rect(c.VolumeMute.Max.X+3, c.Volume.Min.Y, c.VolumeValue.Min.X-3, c.Volume.Max.Y)
	return c
}
