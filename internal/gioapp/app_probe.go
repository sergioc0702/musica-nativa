//go:build !wails

package gioapp

import (
	"gioui.org/io/system"
	"strconv"
	"strings"
)

// The opt-in probe drives the same handlers and reports after Frame returns.
func (u *ui) probe(line string) {
	a, v, _ := strings.Cut(line, " ")
	n, _ := strconv.Atoi(v)
	switch a {
	case "status", "memory", "heap":
	case "update-check":
		if u.page == "Actualizaciones" {
			u.checkNativeUpdates()
		}
	case "panel":
		if n >= 0 && n < 3 {
			u.shell.toggle(n)
		}
	case "sidebar":
		u.shell.collapsed = !u.shell.collapsed
	case "right-panel":
		u.shell.rightMode = n
	case "nav":
		u.navigate(v)
	case "scroll":
		u.selectRow(n)
	case "play":
		u.play(n)
	case "find":
		u.search.SetText(v)
		u.filter()
	case "group":
		if n >= 0 && n < len(u.groups) && (u.page == "Álbumes" || u.page == "Artistas") {
			u.openNativeGroup(u.groups[n], u.page == "Álbumes")
		}
	case "eq-preset":
		u.setNativePreset(v)
	case "queue-edit":
		u.queueEdit(v)
	case "folder-remove":
		for _, path := range u.library.Folders {
			if path == v {
				u.removeNativeFolder(path)
				break
			}
		}
	case "favorite":
		if n >= 0 && n < len(u.rows) {
			u.toggleNativeFavorite(u.rows[n].ID)
		}
	case "create-list":
		u.createNativePlaylist(v)
	case "add-list":
		if u.selected >= 0 && u.selected < len(u.rows) {
			u.addNativePlaylistTrack(u.findNativePlaylist(v), u.rows[u.selected].ID)
		}
	case "open-list":
		if id := u.findNativePlaylist(v); id != "" {
			u.openPlaylist(id)
		}
	case "remove-list-track":
		u.removeSelectedFromPlaylist()
	case "lyrics":
		if n >= 0 && n < len(u.rows) {
			u.openLyrics(u.rows[n].ID)
		}
	case "timing":
		if u.page == "Letras" && u.lyricLoaded {
			u.beginNativeTiming()
		}
	case "timing-word":
		if u.timing.open {
			u.timing.word = true
			u.refreshNativeMarkInput()
		}
	case "timing-line":
		if u.timing.open {
			u.timing.word = false
			u.refreshNativeMarkInput()
		}
	case "timing-text":
		if u.timing.open {
			u.timing.base.SetText(strings.ReplaceAll(v, "\\n", "\n"))
			u.prepareNativeTiming()
		}
	case "timing-export":
		if u.timing.open && u.service != nil {
			u.timing.exportPath.SetText(v)
			u.nativeTimingExport(u.playbackState())
		}
	case "timing-mark":
		if u.timing.open && u.service != nil {
			u.applyNativeMark(int64(n), u.playbackState(), false)
		}
	case "timing-next":
		if u.timing.open {
			u.moveNativeTimingSelection(1)
		}
	case "timing-save":
		if u.timing.open && u.service != nil {
			u.nativeTimingSave(u.playbackState())
		}
	case "lyrics-settings":
		u.openNativeLyricSettings()
	case "save-lyrics":
		if u.page == "Letras" {
			u.lyricEditor.SetText(v)
			u.saveNativeLyrics()
		}
	case "theme-new":
		u.openNativeTheme(u.newNativePaletteDraft())
	case "theme-edit":
		if t, ok := u.nativeThemeByID(v); ok {
			u.openNativeTheme(t)
		}
	case "theme-dup":
		if t, ok := u.nativeThemeByID(v); ok {
			u.openNativeTheme(duplicateNativeTheme(t))
		}
	case "theme-field":
		index, text, ok := strings.Cut(v, " ")
		if i, err := strconv.Atoi(index); ok && err == nil && i >= 0 && i < len(u.themeUI.fields) && u.page == "Editar tema" {
			u.themeUI.fields[i].SetText(text)
		}
	case "theme-save":
		if u.page == "Editar tema" {
			u.saveNativeTheme()
		}
	case "theme-preview":
		if u.page == "Editar tema" {
			u.previewNativeThemeImage()
		}
	case "theme-clear":
		if u.page == "Editar tema" {
			u.clearNativeThemeBackground()
		}
	case "theme-apply":
		u.applyNativeTheme(v)
	case "theme-design":
		if v == "standard" {
			v = ""
		}
		u.applyNativeDesign(v)
	case "theme-motion":
		u.setNativeAnimationsDisabled(v == "off")
	case "theme-delete":
		u.deleteNativeTheme(v)
	case "sort":
		u.chooseNativeTrackSort(u.col)
	case "close":
		u.Perform(system.ActionClose)
	default:
		u.control(a, n)
	}
}
