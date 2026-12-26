//go:build !wails

package gioapp

import "strings"

func nativeOriginalOrderPage(page string) bool { return page == "Grupo" || page == "Lista" }
func nativeLibraryRows(rows []song, query, page string, explicit bool, col int, desc bool) []song {
	if page != "Cola" && (!nativeOriginalOrderPage(page) || explicit) {
		return filterSongs(rows, query, col, desc)
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return rows
	}
	out := make([]song, 0, min(len(rows), 64))
	for _, t := range rows {
		if strings.Contains(strings.ToLower(t.Title+" "+t.Artist+" "+t.Album), q) {
			out = append(out, t)
		}
	}
	return out
}
func (u *ui) usesOriginalOrder() bool {
	return u.page == "Cola" || (nativeOriginalOrderPage(u.page) && !u.librarySortExplicit)
}
func (u *ui) chooseNativeTrackSort(col int) {
	if u.page == "Cola" {
		return
	}
	u.desc = !u.usesOriginalOrder() && u.col == col && !u.desc
	u.col = col
	u.librarySortExplicit = true
	u.filter()
}
func (u *ui) cycleNativeTrackSort() {
	if nativeOriginalOrderPage(u.page) {
		if !u.librarySortExplicit {
			u.col = 0
			u.librarySortExplicit = true
		} else if u.col == 3 {
			u.col = 0
			u.librarySortExplicit = false
		} else {
			u.col++
		}
	} else {
		u.col = (u.col + 1) % 4
		u.librarySortExplicit = true
	}
	u.desc = false
	u.filter()
}
