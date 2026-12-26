//go:build !wails

package gioapp

import "fmt"

type nativeTrackSummary struct{ Count, Available, Favorites, Seconds int }

func nativeLibraryTrackSummary(rows []song) nativeTrackSummary {
	out := nativeTrackSummary{Count: len(rows)}
	for _, t := range rows {
		out.Seconds += max(0, t.DurationSeconds)
		if t.Available {
			out.Available++
		}
		if t.Favorite {
			out.Favorites++
		}
	}
	return out
}
func nativeLibraryDuration(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d h %02d min", seconds/3600, seconds%3600/60)
	}
	if seconds >= 60 {
		return fmt.Sprintf("%d min", seconds/60)
	}
	return fmt.Sprintf("%d s", max(0, seconds))
}
