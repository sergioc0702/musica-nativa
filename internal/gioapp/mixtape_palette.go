//go:build gio

package gioapp

import "musica-nativa/internal/themes/mixtape"

// Exact original Mi Música color surfaces. Custom palettes derive their
// cassette colors from the edited theme rather than silently ignoring edits.
type nativeMixtapeSkin struct{ shell, paper, ink, stripe, glass, deck, deckInk, key, keyInk, meter ink }

func nativeMixtapeSkinForTheme(t Theme) nativeMixtapeSkin {
	if c, ok := mixtape.LookupSkin(t.ID); ok && t.BuiltIn {
		return nativeMixtapeSkin{c.Shell, c.Paper, c.Ink, c.Stripe, c.Glass, c.Deck, c.DeckInk, c.Key, c.KeyInk, c.Meter}
	}
	b, s, f, _, a := nativeThemePalette(t)
	paper := blendTheme(f, rgb(0xf5ead3), 76)
	ink := onAccent(paper)
	deck := blendTheme(b, rgb(0x101014), 60)
	return nativeMixtapeSkin{blendTheme(s, deck, 40), paper, ink, a, blendTheme(paper, s, 35), deck, onAccent(deck), a, onAccent(a), blendTheme(a, f, 45)}
}
