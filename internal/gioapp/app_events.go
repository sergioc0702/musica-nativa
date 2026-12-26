//go:build !wails

package gioapp

// drain incorpora los resultados pendientes antes de dibujar. Sale en cuanto
// se vacían los canales para que la ventana nunca espere al motor.
func (u *ui) drain() {
	for {
		select {
		case scan := <-u.scanUpdates:
			u.scanProgress = scan
		case h := <-u.historyUpdates:
			u.history = h
			u.homeDirty = true
			u.homeData = nil
		case a := <-u.states:
			u.library = a
			u.related = nativeRelatedCache{}
			u.homeDirty = true
			u.homeData = nil
			u.currentTrack = song{}
			u.currentPath = ""
			u.libraryLoaded = true
			u.refreshNativeThemePalette()
			u.nativeUpdateReady = true
			u.byID = make(map[string]song, len(a.Tracks))
			for _, t := range a.Tracks {
				u.byID[t.ID] = t
			}
			u.queueDirty = true
			oldPage, oldMsg := u.page, u.msg
			u.navigate(oldPage)
			u.msg = oldMsg
			if oldPage == "Lista" && u.playlistID != "" {
				u.loadPlaylist(u.playlistID)
			}
		case r := <-u.playlistResults:
			if u.page == "Lista" && u.playlistID == r.id && u.playlistGeneration == r.generation {
				if r.err != nil {
					u.msg = r.err.Error()
				} else {
					u.playlistRows = r.rows
					u.all = r.rows
					u.filter()
				}
			}
		case r := <-u.lyricTools.results:
			u.nativeLyricToolResult(r)
		case r := <-u.floatLyricsResults:
			f := &u.shell.panels[floatLyrics]
			if r.id == f.lyricID {
				f.lyrics = r.lyrics
				if r.err != nil {
					f.lyrics.Message = r.err.Error()
				}
				f.lyricLoaded = true
			}
		case r := <-u.lyricResults:
			if r.id == u.lyricTrackID && r.generation == u.lyricGeneration && u.page == "Letras" {
				wasSearch := u.lyricTools.searching
				u.lyricTools.searching = false
				u.timing.saving = false
				if r.err != nil {
					u.msg = r.err.Error()
					u.lyricLoaded = true
				} else {
					u.lyricData = r.lyrics
					if wasSearch {
						if r.lyrics.Found {
							u.msg = "Letra encontrada o conservada"
						} else {
							u.msg = r.lyrics.Message
						}
					}
					u.lyricLoaded = true
					u.lyricEditor.SetText(r.lyrics.Text)
					u.lyricActive = -1
					if r.saved {
						u.lyricEditing = false
						u.timing.open = false
						u.timing.draft = nil
						u.timing.id = ""
						u.msg = "Letra guardada"
					}
				}
			}
		case r := <-u.themeUI.results:
			u.acceptNativeThemeResult(r)
		case e := <-u.errors:
			u.msg = e.Error()
		case c := <-u.results:
			delete(u.pending, c.key)
			u.remember(c)
		default:
			return
		}
	}
}
