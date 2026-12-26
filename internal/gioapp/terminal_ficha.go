//go:build gio

package gioapp

import (
	"fmt"
	"image"
	geom "musica-nativa/internal/gioapp/geometry"

	"gioui.org/op/paint"
	"gioui.org/text"
	icons "musica-nativa/internal/lucideicons"
)

const terminalNavHeight = 42
const nativeTerminalPixelCacheLimit = 128 // 2 MiB of RGBA pixels, independent of other cover sizes.

func nativeTerminalArtworkSize(terminal bool, original int) int {
	if terminal {
		return nativeTerminalPixelBucket
	}
	return original
}

type nativeFichaShellLayout struct {
	Body, Content, Header, Detail, Player image.Rectangle
}

func nativeFichaShellGeometry(w, h int, rightMode int, scene bool) nativeFichaShellLayout {
	bottom := max(terminalNavHeight, h-geom.PlayerHeightForWidth(w))
	right := 0
	// Details are opt-in; the Scene already contains the full track dossier.
	if !scene && rightMode > 0 && w >= 850 {
		right = min(330, w/4)
	}
	pad := 18
	if w < 780 {
		pad = 10
	}
	q := nativeFichaShellLayout{
		Body:    image.Rect(0, terminalNavHeight, w, bottom),
		Header:  image.Rect(pad, 0, w-right-pad, 64),
		Content: image.Rect(pad, 64, w-right-pad, bottom-terminalNavHeight),
		Player:  image.Rect(0, bottom, w, h),
	}
	if right > 0 {
		q.Detail = image.Rect(w-right+5, 6, w-8, bottom-terminalNavHeight-8)
	}
	return q
}

func (u *ui) drawTerminalFicha(g ctx, w, h int) PlaybackState {
	paint.Fill(g.Ops, bg)
	u.drawNativeThemeBackground(g, 0, 0, w, h)
	if !u.libraryLoaded {
		u.sectionTitle(g, 18, 50, w-36, 48, "Abriendo biblioteca.")
		return PlaybackState{}
	}
	p, cur := u.nativePlaybackSnapshot()
	u.drawTerminalNav(g, w)
	q := nativeFichaShellGeometry(w, h, u.shell.rightMode, u.page == "Escena")
	area(g, q.Body.Min.X, q.Body.Min.Y, q.Body.Dx(), q.Body.Dy(), func(g ctx) {
		u.drawTerminalHeader(g, q.Header, !q.Detail.Empty(), w >= 850 && u.page != "Escena")
		u.drawNativeContent(g, q.Content.Min.X, q.Content.Dx(), q.Content.Max.Y, p, cur)
		if !q.Detail.Empty() {
			u.drawNativeNowPlaying(g, q.Detail, p, cur)
		} else {
			u.nowPlayingMenuTrack = ""
		}
	})
	u.drawFloating(g, w, q.Player.Min.Y, p, cur)
	u.drawPlayerBar(g, w, q.Player.Min.Y, p, cur)
	return p
}

func (u *ui) drawTerminalNav(g ctx, w int) {
	box(g, 0, 0, w, terminalNavHeight, 0, bg)
	divider(g, 0, terminalNavHeight-1, w)
	brand := 42
	if w >= 1050 {
		brand = 200
	}
	if brand > 42 {
		icon(g, 12, 12, 18, icons.Music2, coral)
		u.text(g, 40, 0, brand-44, terminalNavHeight-1, "música nativa", nativeTextStyle{Size: 14, Color: coral, Bold: true})
	} else {
		icon(g, 12, 12, 18, icons.Music2, coral)
	}
	chosen := nativeSidebarPage(u.page, u.groupAlbum)
	remaining := max(1, w-brand-6)
	for i := 0; i < 8; i++ {
		item := nativeNavItem{}
		switch i {
		case 6:
			item = nativeNavItem{"Escena", icons.ChartNoAxesColumnIncreasing}
		case 7:
			item = nativeNavItem{"Ajustes", icons.Settings}
		default:
			item = nativeNavItems[i]
		}
		x, end := brand+i*remaining/8, brand+(i+1)*remaining/8
		width := end - x
		selected := item.page == chosen
		tone := muted
		if selected {
			tone = coral
			box(g, x+3, terminalNavHeight-2, width-6, 2, 0, coral)
		}
		if u.button(g, "ficha-nav:"+item.page, x, 0, width, terminalNavHeight-3, nil, "", ink{}, item.page) {
			u.navigate(item.page)
		}
		if width >= 88 {
			label := fmt.Sprintf("%02d %s", i+1, item.page)
			size := 13
			if width < 115 {
				size = 12
			}
			u.playbackAlignedText(g, x+3, 0, width-6, terminalNavHeight-3, label, nativeTextStyle{Size: size, Color: tone, Bold: selected, Align: text.Middle})
		} else if width >= 64 {
			u.playbackAlignedText(g, x+1, 0, width-2, terminalNavHeight-3, item.page, nativeTextStyle{Size: 11, Color: tone, Bold: selected, Align: text.Middle})
		} else {
			icon(g, x+(width-18)/2, 11, 18, item.icon, tone)
		}
		if i == 7 {
			v := nativeUpdateUI.snapshot()
			if !v.Busy && v.Version != "" {
				box(g, end-10, 5, 6, 6, 0, coral)
			}
		}
	}
}

func (u *ui) drawTerminalHeader(g ctx, r image.Rectangle, rightVisible, canDetails bool) {
	end := r.Max.X
	y := 10
	if canDetails {
		if u.button(g, "now-playing-toggle", end-38, y, 38, 40, icons.Disc3, "", ink{}, "Mostrar u ocultar detalles") {
			if rightVisible {
				u.shell.rightMode = -1
			} else {
				u.shell.rightMode = 1
			}
		}
		end -= 44
	}
	paletteW := min(170, max(40, r.Dx()/4))
	label := ""
	if paletteW >= 120 {
		label = nativePaletteName(u.activeNativeTheme())
	}
	if u.button(g, "ficha-palette", end-paletteW, y, paletteW, 40, icons.Palette, label, line, "Paleta de colores de Terminal") {
		u.navigate("Temas")
	}
	end -= paletteW + 8
	addW := 40
	addLabel := ""
	if r.Dx() >= 760 {
		addW = 116
		addLabel = "Añadir"
	}
	if u.button(g, "add", end-addW, y, addW, 40, icons.Plus, addLabel, line, "Añadir música") {
		u.chooseFolder()
	}
	end -= addW + 8
	if sw := end - r.Min.X; sw >= 82 {
		u.inputField(g, r.Min.X, y, sw, 40, 38, &u.search, "Buscar en tu biblioteca", typeUI)
		icon(g, r.Min.X+10, y+11, 18, icons.Search, muted)
		if u.search.Text() != "" {
			if u.button(g, "search-clear", end-32, y+4, 28, 32, icons.X, "", ink{}, "Limpiar búsqueda") {
				u.search.SetText("")
			}
		} else if sw >= 250 {
			u.text(g, end-60, y, 56, 40, "Ctrl K", nativeTextStyle{Size: 11, Color: muted, Align: text.Middle})
		}
	}
	if u.search.Text() != u.query {
		if u.page == "Inicio" || u.page == "Escena" {
			u.navigate("Canciones")
		}
		u.filter()
	}
	divider(g, r.Min.X, 57, r.Dx())
}

// Fine registration marks, rather than a filled card or thick frame.
func terminalRegistration(g ctx, r image.Rectangle) {
	if r.Dx() < 28 || r.Dy() < 28 {
		return
	}
	n := min(12, max(5, r.Dx()/10))
	for _, x := range [2]int{r.Min.X, r.Max.X - 1} {
		for _, y := range [2]int{r.Min.Y, r.Max.Y - 1} {
			xx, yy := x, y
			if x == r.Max.X-1 {
				xx -= n - 1
			}
			if y == r.Max.Y-1 {
				yy -= n - 1
			}
			box(g, xx, y, n, 1, 0, coral)
			box(g, x, yy, 1, n, 0, coral)
		}
	}
}

func nativeFichaDrawRuler(g ctx, x, y, w, h int, value float32) {
	if w < 3 || h < 5 {
		return
	}
	value = max(0, min(1, value))
	cy := y + h/2
	box(g, x, cy, w, 2, 0, lineStrong())
	n := min(20, max(2, w/25))
	for i := 0; i <= n; i++ {
		xx := x + i*(w-1)/n
		box(g, xx, cy-5, 1, 5, 0, lineStrong())
	}
	at := min(w-2, int(float32(w)*value))
	box(g, x, cy, max(0, at), 2, 0, coral)
	box(g, x+at, cy-7, 2, 16, 0, coral)
}

// The tiny selector swatch follows the Ficha geometry even when another
// family is active. All colors come from the candidate palette.
func (u *ui) drawFichaThemeSample(g ctx, r image.Rectangle, b, s, f, m, a ink) {
	if r.Dx() < 90 || r.Dy() < 45 {
		return
	}
	r = r.Inset(6)
	w, h := r.Dx(), r.Dy()
	paintRect := func(x, y, ww, hh int, c ink) { rawBox(g, r.Min.X+x, r.Min.Y+y, ww, hh, 0, c) }
	rule := blendTheme(s, f, 18)
	paintRect(0, 0, w, 14, s)
	paintRect(4, 4, 20, 5, a)
	for i := 0; i < 6; i++ {
		x := 32 + i*(w-36)/6
		paintRect(x, 5, max(2, (w-36)/6-6), 3, m)
	}
	paintRect(30, 12, max(4, (w-36)/6), 1, a)
	mainTop := 18
	mainEnd := h - 30
	split := w * 57 / 100
	paintRect(split, mainTop, 1, max(1, mainEnd-mainTop), rule)
	u.text(g, r.Min.X+4, r.Min.Y+mainTop, max(1, split-12), 25, "Terminal", nativeTextStyle{Size: 12, Color: f, Bold: true})
	if mainEnd-mainTop >= 34 {
		paintRect(4, mainTop+27, max(1, split*2/3), 2, a)
	}
	n := max(1, min(w-split-14, mainEnd-mainTop-4))
	ax := split + (w-split-n)/2
	ay := mainTop + 2
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			c := [4]ink{s, m, a, blendTheme(a, f, 40)}[(3*i+j)%4]
			paintRect(ax+j*n/4, ay+i*n/4, (j+1)*n/4-j*n/4, (i+1)*n/4-i*n/4, c)
		}
	}
	paintRect(0, mainEnd, w, 1, rule)
	for i := 0; i < 3; i++ {
		x := i * w / 3
		if i > 0 {
			paintRect(x, mainEnd+1, 1, 14, rule)
		}
		paintRect(x+3, mainEnd+4, max(2, w/5), 3, m)
		paintRect(x+3, mainEnd+10, max(2, w/6), 2, blendTheme(s, f, 54))
	}
	paintRect(0, h-12, w, 1, rule)
	paintRect(3, h-9, 7, 7, a)
	paintRect(15, h-7, w/5, 3, f)
	paintRect(w/2, h-6, w/2-5, 2, rule)
	paintRect(w/2, h-6, w/6, 2, a)
}
