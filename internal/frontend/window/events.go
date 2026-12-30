package window

import (
	"musica-nativa/internal/frontend/appearance"
	"musica-nativa/internal/frontend/commands"
	"musica-nativa/internal/frontend/ui"
)

// Drain incorpora los resultados pendientes antes de dibujar. Sale en cuanto
// se vacían los canales para que la ventana nunca espere al motor.
func Drain(u *ui.State) {
	for {
		select {
		case scan := <-u.ScanUpdates:
			u.ScanProgress = scan
		case h := <-u.HistoryUpdates:
			u.Home.History = h
			u.Home.Dirty = true
			u.Home.Data = nil
		case a := <-u.States:
			acceptLibrary(u, a)
		case r := <-u.Playlists.Results:
			acceptPlaylist(u, r)
		case r := <-u.Lyrics.Tools.Results:
			u.ApplyLyricToolResult(r)
		case r := <-u.Lyrics.FloatResults:
			f := &u.Shell.Panels[ui.FloatLyrics]
			if r.ID == f.LyricID {
				f.Lyrics = r.Lyrics
				if r.Err != nil {
					f.Lyrics.Message = r.Err.Error()
				}
				f.LyricLoaded = true
			}
		case r := <-u.Lyrics.Results:
			acceptLyrics(u, r)
		case r := <-u.ThemeUI.Results:
			appearance.AcceptResult(u, r)
		case e := <-u.Errors:
			u.Message = e.Error()
		case c := <-u.Results:
			delete(u.Pending, c.Key)
			u.Remember(c)
		default:
			return
		}
	}
}

func acceptLibrary(u *ui.State, a ui.AppState) {
	u.Library = a
	u.Related = ui.RelatedCache{}
	u.Home.Dirty = true
	u.Home.Data = nil
	u.CurrentTrack = ui.Song{}
	u.CurrentPath = ""
	u.LibraryLoaded = true
	u.RefreshThemePalette()
	u.UpdateReady = true
	u.ByID = make(map[string]ui.Song, len(a.Tracks))
	for _, t := range a.Tracks {
		u.ByID[t.ID] = t
	}
	u.QueueDirty = true
	oldPage, oldMsg := u.Page, u.Message
	u.Navigate(oldPage)
	u.Message = oldMsg
	if oldPage == "Lista" && u.Playlists.ID != "" {
		commands.LoadPlaylist(u, u.Playlists.ID)
	}
}

func acceptPlaylist(u *ui.State, r ui.PlaylistViewResult) {
	if u.Page != "Lista" || u.Playlists.ID != r.ID || u.Playlists.Generation != r.Generation {
		return
	}
	if r.Err != nil {
		u.Message = r.Err.Error()
		return
	}
	u.Playlists.Rows = r.Rows
	u.All = r.Rows
	u.Filter()
}

func acceptLyrics(u *ui.State, r ui.LyricResult) {
	if u.Page != "Letras" || r.ID != u.Lyrics.TrackID || r.Generation != u.Lyrics.Generation {
		return
	}
	wasSearch := u.Lyrics.Tools.Searching
	u.Lyrics.Tools.Searching = false
	u.Lyrics.Timing.Saving = false
	u.Lyrics.Loaded = true
	if r.Err != nil {
		u.Message = r.Err.Error()
		return
	}
	u.Lyrics.Data = r.Lyrics
	u.Lyrics.Editor.SetText(r.Lyrics.Text)
	u.Lyrics.Active = -1
	switch {
	case r.Saved:
		u.Lyrics.Editing = false
		u.Lyrics.Timing.Open = false
		u.Lyrics.Timing.Draft = nil
		u.Lyrics.Timing.ID = ""
		u.Message = "Letra guardada"
	case wasSearch && r.Lyrics.Found:
		u.Message = "Letra encontrada o conservada"
	case wasSearch:
		u.Message = r.Lyrics.Message
	}
}
