package collection

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"sort"
	"time"

	"musica-nativa/internal/domain/library"
)

// Keep only visible shelves in the cached presentation model. Library data is
// owned by AppState; this snapshot is rebuilt on library/history/date changes.
type Overview struct {
	SongCount, AlbumCount, ArtistCount, Seconds int
	Newest, Recent, Artists, Forgotten          []Group
	Top, Favorites, Daily                       []library.Track
	All                                         []library.Track
}

const shelfSize = 12

func BuildOverview(songs []library.Track, hist library.ListeningHistory, now time.Time, seed int) Overview {
	albums := Groups(songs, true)
	artists := Groups(songs, false)
	result := Overview{
		SongCount:   len(songs),
		AlbumCount:  len(albums),
		ArtistCount: len(artists),
		Daily:       DailyMix(songs, now.Format("2006-01-02")),
		All:         songs,
		Recent:      recentAlbums(albums, hist.Recent),
		Artists:     topArtists(artists, hist.Top),
	}
	byID := make(map[string]int, len(songs))
	for i, t := range songs {
		result.Seconds += max(0, t.DurationSeconds)
		byID[t.ID] = i
		if t.Available && t.Favorite {
			result.Favorites = append(result.Favorites, t)
		}
	}
	for _, played := range hist.Top {
		if i, ok := byID[played.TrackID]; ok && songs[i].Available {
			result.Top = append(result.Top, songs[i])
			if len(result.Top) == 8 {
				break
			}
		}
	}
	result.Newest, result.Forgotten = albumShelves(albums, hist.LastPlayed, now, seed)
	return result
}

func recentAlbums(albums []Group, recent []string) []Group {
	albumOf := make(map[string]int)
	for i, album := range albums {
		for _, track := range album.Tracks {
			albumOf[track.ID] = i
		}
	}
	seen := make(map[int]bool)
	var result []Group
	for _, id := range recent {
		i, ok := albumOf[id]
		if !ok || seen[i] {
			continue
		}
		seen[i] = true
		result = append(result, albums[i])
		if len(result) == shelfSize {
			break
		}
	}
	return result
}

func topArtists(artists []Group, top []library.TrackPlays) []Group {
	plays := make(map[string]int, len(top))
	for _, p := range top {
		plays[p.TrackID] = p.Plays
	}
	totals := make(map[string]int, len(artists))
	for _, artist := range artists {
		for _, t := range artist.Tracks {
			totals[artist.Key] += plays[t.ID]
		}
	}
	sort.SliceStable(artists, func(i, j int) bool {
		a, b := artists[i], artists[j]
		if totals[a.Key] != totals[b.Key] {
			return totals[a.Key] > totals[b.Key]
		}
		return len(a.Tracks) > len(b.Tracks)
	})
	return firstShelf(artists)
}

func albumShelves(albums []Group, lastPlayed map[string]int64, now time.Time, seed int) (newest, forgotten []Group) {
	modified := make(map[string]int64, len(albums))
	rank := make(map[string][32]byte)
	for _, album := range albums {
		var last int64
		var available bool
		for _, track := range album.Tracks {
			modified[album.Key] = max(modified[album.Key], track.ModifiedUnix)
			last = max(last, lastPlayed[track.ID])
			available = available || track.Available
		}
		if available && now.Unix()-last > 30*86400 {
			forgotten = append(forgotten, album)
			rank[album.Key] = sha256.Sum256([]byte(fmt.Sprintf("%d:%s", seed, album.Key)))
		}
	}
	// The catalog records modification time, not import time.
	sort.SliceStable(albums, func(i, j int) bool { return modified[albums[i].Key] > modified[albums[j].Key] })
	sort.SliceStable(forgotten, func(i, j int) bool {
		a, b := rank[forgotten[i].Key], rank[forgotten[j].Key]
		return bytes.Compare(a[:], b[:]) < 0
	})
	return firstShelf(albums), firstShelf(forgotten)
}

// Copy the visible groups so the cache does not retain all the other tracks.
func firstShelf(groups []Group) []Group {
	return slices.Clone(groups[:min(shelfSize, len(groups))])
}
