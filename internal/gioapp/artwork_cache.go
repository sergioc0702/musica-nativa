//go:build !wails

package gioapp

import terminalgio "musica-nativa/internal/themes/terminal/gio"

// Keep album tiles separate from the single now-playing image. Otherwise
// each tile evicts the next one, invalidating the window indefinitely.
func (u *ui) remember(c cover) {
	if c.key.size == nativeThemeBackgroundSize && c.key.id != nativeThemeImageID(u.activeNativeTheme().BackgroundImage) {
		return
	}
	limit := map[int]int{64: terminalgio.PixelCacheLimit, 96: 64, 256: 32, 320: 1, 640: 1, nativeThemeBackgroundSize: 1, nativeThemePreviewSize: 2}[c.key.size]
	if limit == 0 {
		return
	}
	// A repeated completion must not add a duplicate FIFO slot.
	if _, exists := u.cache[c.key]; exists {
		u.cache[c.key] = c.img
		if c.tint.A != 0 {
			if u.coverTints == nil {
				u.coverTints = make(map[coverKey]ink)
			}
			u.coverTints[c.key] = c.tint
		}
		return
	}
	first, count := -1, 0
	for i, k := range u.fifo {
		if k.size == c.key.size || ((k.size == 320 || k.size == 640) && (c.key.size == 320 || c.key.size == 640)) {
			if first < 0 {
				first = i
			}
			count++
		}
	}
	if count >= limit && first >= 0 {
		delete(u.cache, u.fifo[first])
		delete(u.coverTints, u.fifo[first])
		u.fifo = append(u.fifo[:first], u.fifo[first+1:]...)
	}
	u.fifo = append(u.fifo, c.key)
	u.cache[c.key] = c.img
	if c.tint.A != 0 {
		if u.coverTints == nil {
			u.coverTints = make(map[coverKey]ink)
		}
		u.coverTints[c.key] = c.tint
	}
}
