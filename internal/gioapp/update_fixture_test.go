//go:build !wails && windows

package gioapp

import "musica-nativa/internal/updater"

func nativeTestOffer(payload, manifest string) updater.Offer {
	return updater.Offer{Version: "v99.0.0", Exe: updater.ReleaseAsset{Size: int64(len(payload))}, Manifest: updater.ReleaseAsset{Size: int64(len(manifest))}}
}
