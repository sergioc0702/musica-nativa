// Package colorutil comparte operaciones de color entre familias y UI sin Gio.
package colorutil

import "image/color"

// RGB convierte un valor 0xRRGGBB en un color opaco.
func RGB(v int) color.NRGBA {
	return color.NRGBA{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255}
}

// Blend interpola dos colores opacos dando a b el peso indicado (0 a 100).
func Blend(a, b color.NRGBA, weight int) color.NRGBA {
	return color.NRGBA{R: uint8((int(a.R)*(100-weight) + int(b.R)*weight) / 100), G: uint8((int(a.G)*(100-weight) + int(b.G)*weight) / 100), B: uint8((int(a.B)*(100-weight) + int(b.B)*weight) / 100), A: 255}
}

// OnAccent devuelve tinta oscura o clara con contraste sobre el color dado.
func OnAccent(c color.NRGBA) color.NRGBA {
	luma := (299*int(c.R) + 587*int(c.G) + 114*int(c.B) + 500) / 1000
	if luma >= 128 {
		return Blend(color.NRGBA{A: 255}, c, 10)
	}
	return Blend(color.NRGBA{R: 255, G: 255, B: 255, A: 255}, c, 6)
}
