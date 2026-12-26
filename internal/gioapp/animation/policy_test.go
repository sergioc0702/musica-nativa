//go:build !wails

package animation

import "testing"

func TestAllowedSoloConTodasLasCondiciones(t *testing.T) {
	cases := []struct {
		name                              string
		visible, playing, scene, disabled bool
		want                              bool
	}{
		{"activo visible", true, true, true, false, true},
		{"ventana oculta", false, true, true, false, false},
		{"reproducción detenida", true, false, true, false, false},
		{"fuera de escena", true, true, false, false, false},
		{"movimiento reducido", true, true, true, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Allowed(tc.visible, tc.playing, tc.scene, tc.disabled); got != tc.want {
				t.Fatalf("Allowed(...) = %v; se esperaba %v", got, tc.want)
			}
		})
	}
}
