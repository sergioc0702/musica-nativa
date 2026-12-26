//go:build !wails

package vaporwave

import (
	"testing"

	"musica-nativa/internal/themes"
	"musica-nativa/internal/themes/colorutil"
)

func TestResolveSkinUsesBuiltInAndDerivesCustom(t *testing.T) {
	builtin := themes.Theme{ID: "vaporwave-cromo", BuiltIn: true}
	want, _ := LookupSkin(builtin.ID)
	if got := ResolveSkin(builtin, rgb(0), rgb(0), rgb(0), rgb(0)); got != want {
		t.Fatalf("skin integrada = %#v, se esperaba %#v", got, want)
	}

	custom := ResolveSkin(themes.Theme{ID: "copia"}, rgb(0x100820), rgb(0x222233), rgb(0xeeeeee), rgb(0xff71ce))
	if custom.Floor != colorutil.Blend(rgb(0x100820), rgb(0x100820), 45) {
		t.Fatalf("suelo derivado inesperado: %#v", custom.Floor)
	}
	if custom.Sun1 != colorutil.Blend(rgb(0xff71ce), rgb(0xeeeeee), 55) {
		t.Fatalf("sol derivado inesperado: %#v", custom.Sun1)
	}
}
