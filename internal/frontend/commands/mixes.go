package commands

import "musica-nativa/internal/frontend/ui"

func PlayMix(u *ui.State, tracks []ui.Song) {
	u.Send(func(s ui.Service) error { return s.PlayMix(tracks, false) })
	u.QueueDirty = true
}

func ShuffleLibrary(u *ui.State, tracks []ui.Song) {
	u.Send(func(s ui.Service) error { return s.PlayMix(tracks, true) })
	u.QueueDirty = true
}
