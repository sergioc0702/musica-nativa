// Package lyrics reads, edits and exports plain text and synchronized LRC
// without depending on a player, a database or a graphical interface.
package lyrics

// Word is a word of a line with its own start time, from enhanced LRC
// (<mm:ss.xx> tags inside the line).
type Word struct {
	TimeMs int64  `json:"timeMs"`
	Text   string `json:"text"`
}

// Line is one line of lyrics. In synced lyrics TimeMs is when it is sung;
// an empty Text marks an instrumental pause.
type Line struct {
	TimeMs int64  `json:"timeMs"`
	Text   string `json:"text"`
	Words  []Word `json:"words,omitempty"`
}

// Document is what the lyrics view shows for a song.
type Document struct {
	Found bool `json:"found"`
	// Source is where the lyrics came from: "manual" (added in the app),
	// "lrc" (a .lrc file next to the song), "tags" (inside the song file) or
	// "lrclib" (downloaded from lrclib.net).
	Source       string `json:"source"`
	Synced       bool   `json:"synced"`
	Instrumental bool   `json:"instrumental"`
	Lines        []Line `json:"lines"`
	// Text is the lyrics as stored, for editing.
	Text string `json:"text"`
	// Message explains why nothing was found or what went wrong.
	Message string `json:"message,omitempty"`
}

func From(source, text string, instrumental bool) Document {
	lines, synced := Parse(text)
	if lines == nil {
		lines = []Line{} // the interface reads it as a list, never as null
	}
	return Document{Found: len(lines) > 0 || instrumental, Source: source, Synced: synced, Instrumental: instrumental, Lines: lines, Text: text}
}
