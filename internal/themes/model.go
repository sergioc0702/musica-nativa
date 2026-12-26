// Package themes defines persisted palette data without UI or audio dependencies.
package themes

type Theme struct {
	Design     string `json:"design,omitempty"`
	ID         string `json:"id"`
	Name       string `json:"name"`
	Background string `json:"background"`
	Accent     string `json:"accent"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Muted      string `json:"muted"`
	// BackgroundImage is an /artwork/ URL when read. When saving it may also be
	// a data: URL with a new picture, or empty to remove the picture.
	BackgroundImage string `json:"backgroundImage,omitempty"`
	BuiltIn         bool   `json:"builtIn"`
}
