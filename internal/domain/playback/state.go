// Package playback defines the snapshots and modes exchanged by the player and UI.
package playback

type State struct {
	Path        string    `json:"path"`
	IsPlaying   bool      `json:"isPlaying"`
	PositionMs  int64     `json:"positionMs"`
	DurationMs  int64     `json:"durationMs"`
	Volume      int       `json:"volume"`
	OutputMode  string    `json:"outputMode"`
	DeviceID    string    `json:"deviceID"`
	OutputReady bool      `json:"outputReady"`
	EqualizerOn bool      `json:"equalizerOn"`
	Equalizer   []float64 `json:"equalizer"`
	Error       string    `json:"error,omitempty"`
}

type Device struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

// Repeat modes for Mode.Repeat.
const (
	RepeatOff = "off"
	RepeatAll = "all"
	RepeatOne = "one"
)

// Mode is how the queue goes on: shuffled or in order, and whether it
// starts again or repeats the song when it gets to the end.
type Mode struct {
	Shuffle bool   `json:"shuffle"`
	Repeat  string `json:"repeat"`
}
