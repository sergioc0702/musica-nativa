// Package commands translates common user actions into service requests.
package commands

import (
	"time"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/frontend/ui"
)

func HomeHeroAction(u *ui.State, p ui.PlaybackState, m *collection.Overview) {
	if p.Path != "" {
		Control(u, "toggle", 0)
	} else if u.Home.History.Resume != nil {
		u.Send(func(s ui.Service) error { return s.ResumeListening() })
	} else if len(m.Daily) > 0 {
		PlayMix(u, m.Daily, false)
	}
}

func Play(u *ui.State, i int) {
	if i < 0 || i >= len(u.Rows) {
		return
	}
	u.Selected = i
	if u.Page == "Cola" {
		PlayQueueAt(u, i)
		return
	}
	rows := u.Rows
	if ChangeQueue(u, func(s ui.Service) error { return s.PlaySelection(rows, i) }) {
		u.LastPath = ""
	}
}

func Control(u *ui.State, a string, n int) {
	if !u.LibraryLoaded {
		return
	}
	if a == "toggle" && u.Library.Tracks != nil && u.PlaybackState().Path == "" {
		if u.Page == "Escena" {
			HomeHeroAction(u, ui.PlaybackState{}, u.HomeModel(time.Now()))
			return
		}
		Play(u, u.Selected)
		return
	}
	u.Send(func(s ui.Service) error {
		switch a {
		case "next":
			return s.NextTrack()
		case "prev":
			return s.PreviousTrack()
		case "toggle":
			s.TogglePlayback()
		case "volume":
			s.SetVolume(n)
		case "seek":
			s.SeekTo(int64(n))
		case "shuffle":
			s.ToggleShuffle()
		case "repeat":
			return s.CycleRepeat()
		}
		return nil
	})
}
