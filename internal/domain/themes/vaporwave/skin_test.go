package vaporwave

import (
	"testing"

	"musica-nativa/internal/domain/themes"
	"musica-nativa/internal/domain/themes/colorutil"
)

func TestResolveSkinUsesBuiltInAndDerivesCustom(t *testing.T) {
	builtin := themes.Theme{ID: "vaporwave-cromo", BuiltIn: true}
	want, _ := LookupSkin(builtin.ID)
	if got := ResolveSkin(builtin, colorutil.RGB(0), colorutil.RGB(0), colorutil.RGB(0), colorutil.RGB(0)); got != want {
		t.Fatalf("skin integrada = %#v, se esperaba %#v", got, want)
	}

	custom := ResolveSkin(themes.Theme{ID: "copia"}, colorutil.RGB(0x100820), colorutil.RGB(0x222233), colorutil.RGB(0xeeeeee), colorutil.RGB(0xff71ce))
	if custom.Floor != colorutil.Blend(colorutil.RGB(0x100820), colorutil.RGB(0x100820), 45) {
		t.Fatalf("suelo derivado inesperado: %#v", custom.Floor)
	}
	if custom.Sun1 != colorutil.Blend(colorutil.RGB(0xff71ce), colorutil.RGB(0xeeeeee), 55) {
		t.Fatalf("sol derivado inesperado: %#v", custom.Sun1)
	}
}
