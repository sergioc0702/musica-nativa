package updater

import (
	"context"

	"musica-nativa/internal/contract"
)

// Client owns release transport, verification and the installed-copy policy.
type Client struct{ Args []string }

var _ contract.Updates = Client{}

func (Client) Installed() bool { _, err := InstalledExecutable(); return err == nil }
func (Client) Check(ctx context.Context) (*Offer, error) {
	return Check(ctx, HTTPClient(), contract.Version())
}

func (Client) Stage(ctx context.Context, offer Offer) error {
	return StageUpdate(ctx, HTTPClient(), offer)
}

func (c Client) ReportHealth() { ReportHealth(c.Args) }
