package ui

import "musica-nativa/internal/domain/collection"

func nativeOriginalOrderPage(page string) bool { return page == "Grupo" || page == "Lista" }

func LibraryRows(rows []Song, query, page string, explicit bool, col int, desc bool) []Song {
	if page == "Cola" || (nativeOriginalOrderPage(page) && !explicit) {
		col = collection.OriginalOrder
	}
	return collection.Rows(rows, query, col, desc)
}

func (u *State) UsesOriginalOrder() bool {
	return u.Page == "Cola" || (nativeOriginalOrderPage(u.Page) && !u.LibrarySortExplicit)
}

func (u *State) ChooseTrackSort(col int) {
	if u.Page == "Cola" {
		return
	}
	u.Descending = !u.UsesOriginalOrder() && u.Column == col && !u.Descending
	u.Column = col
	u.LibrarySortExplicit = true
	u.Filter()
}

func (u *State) CycleTrackSort() {
	if nativeOriginalOrderPage(u.Page) {
		if !u.LibrarySortExplicit {
			u.Column = 0
			u.LibrarySortExplicit = true
		} else if u.Column == 3 {
			u.Column = 0
			u.LibrarySortExplicit = false
		} else {
			u.Column++
		}
	} else {
		u.Column = (u.Column + 1) % 4
		u.LibrarySortExplicit = true
	}
	u.Descending = false
	u.Filter()
}
