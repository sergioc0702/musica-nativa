//go:build gio

package gioapp

type nativeVaporwaveSkin struct{ sky1, sky2, sun1, sun2, grid, floor, palm, deck, chromaA, chromaB ink }

var nativeVaporwaveSkins = map[string]nativeVaporwaveSkin{
	"vaporwave-atardecer-rosa": {rgb(0x2a1146), rgb(0xff71ce), rgb(0xfffb96), rgb(0xff71ce), rgb(0x01cdfe), rgb(0x120622), rgb(0x120622), rgb(0x2a1146), rgb(0xff2a6d), rgb(0x05d9e8)},
	"vaporwave-menta-y-lila":   {rgb(0x211e44), rgb(0xb967ff), rgb(0x05ffa1), rgb(0xb967ff), rgb(0x05ffa1), rgb(0x0e0c20), rgb(0x0e0c20), rgb(0x211e44), rgb(0xb967ff), rgb(0x05ffa1)},
	"vaporwave-noche-purpura":  {rgb(0x0d0518), rgb(0x5a1f8f), rgb(0xff71ce), rgb(0xb967ff), rgb(0xb967ff), rgb(0x08030f), rgb(0x08030f), rgb(0x170a2b), rgb(0xff71ce), rgb(0x01cdfe)},
	"vaporwave-durazno":        {rgb(0x3a1c30), rgb(0xff8fa3), rgb(0xffe29a), rgb(0xff8fa3), rgb(0xffb38a), rgb(0x1c0c17), rgb(0x1c0c17), rgb(0x3a1c30), rgb(0xff8fa3), rgb(0xffe29a)},
	"vaporwave-oceano":         {rgb(0x0b2742), rgb(0x2ec4b6), rgb(0xffffff), rgb(0x01cdfe), rgb(0xff71ce), rgb(0x03101d), rgb(0x03101d), rgb(0x0b2742), rgb(0xff71ce), rgb(0x01cdfe)},
	"vaporwave-cromo":          {rgb(0xd7d0f0), rgb(0xffc2e2), rgb(0xffffff), rgb(0xff9fd0), rgb(0x6b4fd8), rgb(0xcfc8e8), rgb(0x3a3155), rgb(0xd7d0f0), rgb(0xff9fd0), rgb(0x6b4fd8)},
}

func nativeVaporwaveSkinForTheme(t Theme) nativeVaporwaveSkin {
	if c, ok := nativeVaporwaveSkins[t.ID]; ok && t.BuiltIn {
		return c
	}
	b, s, f, _, a := nativeThemePalette(t)
	floor := blendTheme(b, rgb(0x100820), 45)
	return nativeVaporwaveSkin{s, blendTheme(s, a, 45), blendTheme(a, f, 55), a, blendTheme(a, f, 20), floor, floor, s, a, blendTheme(a, f, 40)}
}
