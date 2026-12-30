package collection

import (
	"sort"
	"strings"

	"musica-nativa/internal/domain/library"
)

// OriginalOrder preserves playlist, queue and album positions.
const OriginalOrder = -1

// Rows returns a filtered view. Sorting always works on a copy.
// With no query or sorting, the caller gets a read-only view of src.
func Rows(src []library.Track, query string, column int, descending bool) []library.Track {
	query = strings.ToLower(strings.TrimSpace(query))
	if column == OriginalOrder && query == "" {
		return src
	}
	out := make([]library.Track, 0, len(src))
	for _, t := range src {
		if query == "" || strings.Contains(strings.ToLower(t.Title+" "+t.Artist+" "+t.Album), query) {
			out = append(out, t)
		}
	}
	if column == OriginalOrder {
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		if descending {
			i, j = j, i
		}
		a, b := out[i], out[j]
		switch column {
		case 1:
			return a.Artist < b.Artist
		case 2:
			return a.Album < b.Album
		case 3:
			return a.DurationSeconds < b.DurationSeconds
		default:
			return a.Title < b.Title
		}
	})
	return out
}

type Summary struct{ Count, Available, Favorites, Seconds int }

func Summarize(rows []library.Track) Summary {
	out := Summary{Count: len(rows)}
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
