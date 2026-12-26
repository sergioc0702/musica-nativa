//go:build !wails

package mixtape

import (
	"testing"

	"musica-nativa/internal/themes"
)

func TestResolveSkinUsesBuiltInAndDerivesCustom(t *testing.T) {
	builtin := themes.Theme{ID: "mixtape-ahumado", BuiltIn: true}
	want, _ := LookupSkin(builtin.ID)
	if got := ResolveSkin(builtin, rgb(0), rgb(0), rgb(0), rgb(0)); got != want {
		t.Fatalf("skin integrada = %#v, se esperaba %#v", got, want)
	}

	custom := ResolveSkin(themes.Theme{ID: "copia"}, rgb(0), rgb(0x202020), rgb(0xeeeeee), rgb(0xff0000))
	if custom.Deck != rgb(0x09090c) {
		t.Fatalf("deck derivado inesperado: %#v", custom.Deck)
	}
	if custom.Stripe != rgb(0xff0000) {
		t.Fatalf("la franja debe conservar el acento: %#v", custom.Stripe)
	}
}
