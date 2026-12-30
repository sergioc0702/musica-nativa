package commands

import (
	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func SetAnimationsDisabled(u *ui.State, disabled bool) {
	if u.Library.AnimationsDisabled == disabled {
		return
	}
	ChangeLibrary(u, func(s ui.Service) error { return s.SetAnimationsDisabled(disabled) })
}

func OpenGroup(u *ui.State, g collection.Group, album bool) {
	u.LibrarySortExplicit = false
	u.GroupKey = g.Key
	u.GroupName = g.Name
	u.GroupAlbum = album
	u.Navigate("Grupo")
}

func ChangeLibrary(u *ui.State, action session.Command) bool {
	return u.Send(func(s ui.Service) error {
		if err := action(s); err != nil {
			return err
		}
		u.Reload()
		return nil
	})
}

func ToggleFavorite(u *ui.State, id string) {
	if id != "" {
		ChangeLibrary(u, func(s ui.Service) error { return s.ToggleFavorite(id) })
	}
}

func RemoveFolder(u *ui.State, path string) {
	if u.FolderRemove != path {
		u.FolderRemove = path
		return
	}
	u.FolderRemove = ""
	ChangeLibrary(u, func(s ui.Service) error { return s.RemoveMusicFolder(path) })
}
