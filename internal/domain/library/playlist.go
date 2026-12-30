package library

type Playlist struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	TrackCount int    `json:"trackCount"`
	CreatedAt  int64  `json:"createdAt"`
	// Covers are the pictures of its first songs (up to four different ones),
	// for the playlist's mosaic.
	Covers []string `json:"covers"`
}
