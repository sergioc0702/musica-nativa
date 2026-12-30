package contract

import "context"

type ReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

type Offer struct {
	Version       string
	Exe, Manifest ReleaseAsset
}

// Updates manages release checks independently of the library session.
type Updates interface {
	Installed() bool
	Check(ctx context.Context) (*Offer, error)
	Stage(ctx context.Context, offer Offer) error
	ReportHealth()
}
