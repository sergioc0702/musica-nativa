package ui

import (
	"musica-nativa/internal/frontend/session"
	terminalgio "musica-nativa/internal/frontend/themes/terminal"
)

// Keep album tiles separate from the single now-playing image. Otherwise
// each tile evicts the next one, invalidating the window indefinitely.
func (u *State) Remember(c session.Cover) {
	if c.Key.Size == ThemeBackgroundSize && c.Key.ID != ThemeImageID(u.ActiveTheme().BackgroundImage) {
		return
	}
	limit := map[int]int{64: terminalgio.PixelCacheLimit, 96: 64, 256: 32, 320: 1, 640: 1, ThemeBackgroundSize: 1, ThemePreviewSize: 2}[c.Key.Size]
	if limit == 0 {
		return
	}
	// A repeated completion must not add a duplicate FIFO slot.
	if _, exists := u.Cache[c.Key]; exists {
		u.Cache[c.Key] = c.Image
		if c.Tint.A != 0 {
			if u.CoverTints == nil {
				u.CoverTints = make(map[session.CoverKey]Ink)
			}
			u.CoverTints[c.Key] = c.Tint
		}
		return
	}
	first, count := -1, 0
	for i, k := range u.fifo {
		if k.Size == c.Key.Size || ((k.Size == 320 || k.Size == 640) && (c.Key.Size == 320 || c.Key.Size == 640)) {
			if first < 0 {
				first = i
			}
			count++
		}
	}
	if count >= limit && first >= 0 {
		delete(u.Cache, u.fifo[first])
		delete(u.CoverTints, u.fifo[first])
		u.fifo = append(u.fifo[:first], u.fifo[first+1:]...)
	}
	u.fifo = append(u.fifo, c.Key)
	u.Cache[c.Key] = c.Image
	if c.Tint.A != 0 {
		if u.CoverTints == nil {
			u.CoverTints = make(map[session.CoverKey]Ink)
		}
		u.CoverTints[c.Key] = c.Tint
	}
}
