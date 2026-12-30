package library

// TrackPlays is how many times a song was listened to.
type TrackPlays struct {
	TrackID string `json:"trackId"`
	Plays   int    `json:"plays"`
}

// ResumePoint is the song that was playing last and where it was.
type ResumePoint struct {
	TrackID    string `json:"trackId"`
	PositionMs int64  `json:"positionMs"`
}

// ListeningHistory is what the home page builds on.
type ListeningHistory struct {
	// Recent holds track IDs, the most recently listened first.
	Recent []string `json:"recent"`
	// Top holds the most listened songs, most plays first.
	Top []TrackPlays `json:"top"`
	// LastPlayed is when each listened song was last heard (Unix seconds).
	LastPlayed map[string]int64 `json:"lastPlayed"`
	Resume     *ResumePoint     `json:"resume,omitempty"`
}
