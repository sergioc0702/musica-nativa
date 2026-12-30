// Package library defines local music metadata and artwork identifiers.
package library

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

// MaxArtworkBytes caps the size of a single stored picture.
const MaxArtworkBytes = 10 * 1024 * 1024

// Track describes a local file. Paths remain references to the user's originals.
type Track struct {
	ID              string `json:"id"`
	Path            string `json:"path"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	Album           string `json:"album"`
	AlbumArtist     string `json:"albumArtist"`
	Genre           string `json:"genre"`
	Year            int    `json:"year"`
	TrackNumber     int    `json:"trackNumber"`
	DiscNumber      int    `json:"discNumber"`
	DurationSeconds int    `json:"durationSeconds"`
	Format          string `json:"format"`
	SizeBytes       int64  `json:"sizeBytes"`
	ModifiedUnix    int64  `json:"modifiedUnix"`
	// CoverID references stored Artwork; CoverURL is where the interface loads it.
	CoverID   string `json:"-"`
	CoverURL  string `json:"coverUrl,omitempty"`
	Available bool   `json:"available"`
	Favorite  bool   `json:"favorite"`
}

// Artwork is a picture embedded in a music file or chosen for a theme. Its ID
// is derived from its bytes, so identical album art is stored only once.
type Artwork struct {
	ID   string
	MIME string
	Data []byte
}

// NewArtwork identifies picture data. It reports false when the bytes are
// empty, too large, or not a recognised image format.
func NewArtwork(data []byte) (Artwork, bool) {
	if len(data) == 0 || len(data) > MaxArtworkBytes {
		return Artwork{}, false
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return Artwork{}, false
	}
	sum := sha256.Sum256(data)
	return Artwork{ID: hex.EncodeToString(sum[:]), MIME: mime, Data: data}, true
}
