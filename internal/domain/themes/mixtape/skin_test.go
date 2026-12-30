package mixtape

import (
	"testing"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/colorutil"
)

func TestResolveSkinUsesBuiltInAndDerivesCustom(t *testing.T) {
	builtin := themes.Theme{ID: "mixtape-ahumado", BuiltIn: true}
	want, _ := LookupSkin(builtin.ID)
	if got := ResolveSkin(builtin, colorutil.RGB(0), colorutil.RGB(0), colorutil.RGB(0), colorutil.RGB(0)); got != want {
		t.Fatalf("skin integrada = %#v, se esperaba %#v", got, want)
	}

	custom := ResolveSkin(themes.Theme{ID: "copia"}, colorutil.RGB(0), colorutil.RGB(0x202020), colorutil.RGB(0xeeeeee), colorutil.RGB(0xff0000))
	if custom.Deck != colorutil.RGB(0x09090c) {
		t.Fatalf("deck derivado inesperado: %#v", custom.Deck)
	}
	if custom.Stripe != colorutil.RGB(0xff0000) {
		t.Fatalf("la franja debe conservar el acento: %#v", custom.Stripe)
	}
}
