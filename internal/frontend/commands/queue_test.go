package commands

import (
	"testing"

	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func TestRejectedCommandsPreserveSelection(t *testing.T) {
	u := &ui.State{
		Bridge: &session.Bridge{Jobs: make(chan session.Command, 1)},
		Page:   "Cola", Rows: []ui.Song{{ID: "first"}, {ID: "second"}},
	}
	u.Jobs <- func(ui.Service) error { return nil }
	QueueEdit(u, "down")
	if u.Selected != 0 || u.QueueDirty || u.Message == "" {
		t.Error("rejected edit moved the selection or dirtied the queue")
	}
	OpenPlaylist(u, "playlist")
	if u.Page != "Cola" || u.Playlists.ID != "" || u.Playlists.Generation != 0 {
		t.Error("rejected request left the playlist waiting for a result")
	}
	<-u.Jobs
	OpenPlaylist(u, "playlist")
	if u.Page != "Lista" || u.Playlists.ID != "playlist" || u.Playlists.Generation != 1 || len(u.Jobs) != 1 {
		t.Error("retry did not load the requested playlist")
	}
}
