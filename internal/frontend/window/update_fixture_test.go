//go:build windows

package window

import "musica-nativa/internal/contract"

func nativeTestOffer(payload, manifest string) contract.Offer {
	return contract.Offer{Version: "v99.0.0", Exe: contract.ReleaseAsset{Size: int64(len(payload))}, Manifest: contract.ReleaseAsset{Size: int64(len(manifest))}}
}
