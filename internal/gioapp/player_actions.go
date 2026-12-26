//go:build !wails

package gioapp

import (
	"fmt"
	"time"
)

func (u *ui) play(i int) {
	if i < 0 || i >= len(u.rows) {
		return
	}
	u.selected = i
	if u.page == "Cola" {
		u.playNativeQueueAt(i)
		return
	}
	rows := u.rows
	u.send(func(s *LibraryService) error {
		ids := make([]string, 0, len(rows))
		at := 0
		for j, t := range rows {
			if j == i {
				at = len(ids)
			}
			if t.Available {
				ids = append(ids, t.ID)
			}
		}
		if rows[i].Available {
			s.SetQueue(ids, at)
		}
		return s.PlayTrack(rows[i].ID)
	})
	u.lastPath = ""
	u.queueDirty = true
}

func (u *ui) control(a string, n int) {
	if !u.libraryLoaded {
		return
	}
	if a == "toggle" && u.library.Tracks != nil && u.playbackState().Path == "" {
		if u.page == "Escena" {
			u.nativeHomeHeroAction(PlaybackState{}, u.nativeHomeModel(time.Now()))
			return
		}
		u.play(u.selected)
		return
	}
	u.send(func(s *LibraryService) error {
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
			s.SetShuffle(!s.PlayMode().Shuffle)
		case "repeat":
			m := s.PlayMode()
			_, err := s.SetRepeat(map[string]string{RepeatOff: RepeatAll, RepeatAll: RepeatOne, RepeatOne: RepeatOff}[m.Repeat])
			return err
		}
		return nil
	})
}

func clock(s int) string { return fmt.Sprintf("%d:%02d", s/60, s%60) }
