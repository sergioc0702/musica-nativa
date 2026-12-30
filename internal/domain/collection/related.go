package collection

import (
	"strings"

	"musica-nativa/internal/domain/library"
)

const RelatedLimit = 6

// One bounded snapshot per selected track. It is reset when a new library
// state arrives; normal playback frames do not scan or allocate track lists.
type Selection struct {
	Tracks [RelatedLimit]library.Track
	Count  int
	Album  bool
}

func (s *Selection) add(t library.Track) {
	if s.Count >= len(s.Tracks) {
		return
	}
	for _, existing := range s.Tracks[:s.Count] {
		if existing.ID == t.ID || (t.Path != "" && existing.Path == t.Path) {
			return
		}
	}
	s.Tracks[s.Count] = t
	s.Count++
}

func Related(cur library.Track, catalog []library.Track) Selection {
	if cur.ID == "" {
		return Selection{}
	}
	var sameArtist Selection
	sameAlbum := Selection{Album: true}
	artist := strings.TrimSpace(cur.Artist)
	album := strings.TrimSpace(cur.Album)
	albumArtist := TextOr(cur.AlbumArtist, artist)
	for _, t := range catalog {
		if t.ID == "" || !t.Available || t.ID == cur.ID || (cur.Path != "" && t.Path == cur.Path) {
			continue
		}
		if artist != "" && strings.EqualFold(strings.TrimSpace(t.Artist), artist) {
			sameArtist.add(t)
			if sameArtist.Count == RelatedLimit {
				return sameArtist
			}
		}
		// Album names alone are ambiguous. Match the same identity used by the
		// album view, including an album artist when the metadata provides one.
		if album != "" && albumArtist != "" && strings.EqualFold(strings.TrimSpace(t.Album), album) && strings.EqualFold(TextOr(t.AlbumArtist, strings.TrimSpace(t.Artist)), albumArtist) {
			sameAlbum.add(t)
		}
	}
	if sameArtist.Count > 0 {
		return sameArtist
	}
	return sameAlbum
}
