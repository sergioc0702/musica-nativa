package commands

import "musica-nativa/internal/frontend/ui"

func PlayMix(u *ui.State, tracks []ui.Song, shuffle bool) {
	ChangeQueue(u, func(s ui.Service) error { return s.PlayMix(tracks, shuffle) })
}
