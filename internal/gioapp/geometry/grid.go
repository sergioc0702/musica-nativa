//go:build !wails

package geometry

func HomeGrid(w, count int) (int, int) {
	w = max(1, w)
	cols := max(1, min(max(1, count), min(7, (w+SpaceMD)/(132+SpaceMD))))
	return cols, max(1, (w-(cols-1)*SpaceMD)/cols)
}

func CardGrid(w, n, minWidth int) (cols, tile, rows int) {
	w = max(1, w)
	cols = max(1, min(7, max(1, n), (w+SpaceMD)/(max(1, minWidth)+SpaceMD)))
	tile = min(240, max(1, (w-(cols-1)*SpaceMD)/cols))
	rows = (n + cols - 1) / cols
	return
}
