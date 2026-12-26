//go:build gio

package gioapp

import "musica-nativa/internal/themes/vaporwave"

type nativeVaporwaveSkin struct{ sky1, sky2, sun1, sun2, grid, floor, palm, deck, chromaA, chromaB ink }

func nativeVaporwaveSkinForTheme(t Theme) nativeVaporwaveSkin {
	if c, ok := vaporwave.LookupSkin(t.ID); ok && t.BuiltIn {
		return nativeVaporwaveSkin{c.Sky1, c.Sky2, c.Sun1, c.Sun2, c.Grid, c.Floor, c.Palm, c.Deck, c.ChromaA, c.ChromaB}
	}
	b, s, f, _, a := nativeThemePalette(t)
	floor := blendTheme(b, rgb(0x100820), 45)
	return nativeVaporwaveSkin{s, blendTheme(s, a, 45), blendTheme(a, f, 55), a, blendTheme(a, f, 20), floor, floor, s, a, blendTheme(a, f, 40)}
}
