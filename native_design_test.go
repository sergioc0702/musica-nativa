//go:build gio

package main

import (
	"image"
	"math"
	"testing"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

func relativeLuminance(c ink) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func contrastRatio(a, b ink) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

type paletteSnapshot struct{ bg, panel, fg, muted, coral, line, active ink }

func savePalette() paletteSnapshot {
	return paletteSnapshot{bg, panel, fg, muted, coral, line, active}
}

func (p paletteSnapshot) restore() {
	bg, panel, fg, muted, coral, line, active = p.bg, p.panel, p.fg, p.muted, p.coral, p.line, p.active
}

func applyPalette(t Theme) {
	bg, panel, fg, muted, coral = nativeThemePalette(t)
	line = blendTheme(panel, fg, 10)
	active = blendTheme(panel, coral, 30)
}

func TestDesignTokensKeepTheirOrder(t *testing.T) {
	spacing := []int{spaceXXS, spaceXS, spaceSM, spaceMD, spaceLG, spaceXL, space2XL, space3XL, space4XL}
	for i := 1; i < len(spacing); i++ {
		if spacing[i] <= spacing[i-1] {
			t.Fatalf("spacing scale is not strictly increasing: %v", spacing)
		}
	}
	radii := []int{radiusXS, radiusSM, radiusMD, radiusLG, radiusXL, radiusPill}
	for i := 1; i < len(radii); i++ {
		if radii[i] <= radii[i-1] {
			t.Fatalf("radius scale is not strictly increasing: %v", radii)
		}
	}
	typeScale := []int{typeMicro, typeCaption, typeUI, typeBody, typeTitle, typeSubheading, typeSection, typePageTitle, typeDisplay}
	for i := 1; i < len(typeScale); i++ {
		if typeScale[i] <= typeScale[i-1] {
			t.Fatalf("type scale is not strictly increasing: %v", typeScale)
		}
	}
	if !(controlSM < controlMD && controlMD < controlLG) {
		t.Fatalf("control heights are not ordered: %d %d %d", controlSM, controlMD, controlLG)
	}
	if !(iconSM < iconMD && iconMD < iconLG && iconLG <= controlMD) {
		t.Fatalf("icon sizes do not fit their controls: %d %d %d", iconSM, iconMD, iconLG)
	}
}

func TestDesignPaletteContrastForBuiltInThemes(t *testing.T) {
	saved := savePalette()
	defer saved.restore()

	for _, theme := range builtInThemes() {
		applyPalette(theme)
		checks := []struct {
			name        string
			a, b        ink
			minContrast float64
		}{
			{"texto sobre fondo", fg, bg, 7},
			{"texto sobre panel", fg, panel, 7},
			{"texto sobre superficie elevada", fg, surfaceRaised(), 7},
			{"texto sobre hover", fg, surfaceHover(), 7},
			{"secundario sobre fondo", muted, bg, 4.5},
			{"secundario sobre panel", muted, panel, 4.5},
			{"secundario sobre superficie elevada", muted, surfaceRaised(), 4.5},
			{"texto sobre selección", fg, active, 4.5},
			{"texto primario sobre acento", onAccent(coral), coral, 4.5},
			{"acento como borde sobre superficie", coral, surfaceRaised(), 3},
		}
		for _, c := range checks {
			if got := contrastRatio(c.a, c.b); got < c.minContrast {
				t.Errorf("%s: %s contrast %.2f < %.2f", theme.ID, c.name, got, c.minContrast)
			}
		}
		if surfaceRaised() == panel || surfaceHover() == surfaceRaised() || lineStrong() == line || accentBorder() == line {
			t.Errorf("%s: derived surfaces did not react to the active palette", theme.ID)
		}
	}
}

func TestDesignAccentForegroundHandlesCustomThemes(t *testing.T) {
	cases := []struct {
		name   string
		accent ink
		want   ink
	}{
		{"coral incluido", rgb(0xff7a59), blendTheme(rgb(0), rgb(0xff7a59), 10)},
		{"verde incluido", rgb(0x7fd1a0), blendTheme(rgb(0), rgb(0x7fd1a0), 10)},
		{"azul incluido", rgb(0x7aa2ff), blendTheme(rgb(0), rgb(0x7aa2ff), 10)},
		{"acento oscuro", rgb(0x1b2a5e), blendTheme(rgb(0xffffff), rgb(0x1b2a5e), 6)},
		{"acento amarillo", rgb(0xffd43b), blendTheme(rgb(0), rgb(0xffd43b), 10)},
		{"acento marrón", rgb(0xb45309), blendTheme(rgb(0xffffff), rgb(0xb45309), 6)},
	}
	for _, c := range cases {
		got := onAccent(c.accent)
		if got != c.want {
			t.Errorf("%s: onAccent=%v want %v", c.name, got, c.want)
		}
		if ratio := contrastRatio(got, c.accent); ratio < 4.5 {
			t.Errorf("%s: contrast %.2f < 4.5", c.name, ratio)
		}
	}
}

func TestDesignLightCustomThemeKeepsContrast(t *testing.T) {
	saved := savePalette()
	defer saved.restore()

	applyPalette(Theme{ID: "claro", Name: "Claro", Background: "#f5f0e8", Surface: "#fffaf3", Text: "#1b1714", Muted: "#655c55", Accent: "#b45309"})
	for _, c := range []struct {
		name string
		a, b ink
		min  float64
	}{
		{"texto sobre fondo", fg, bg, 7},
		{"texto sobre panel", fg, panel, 7},
		{"secundario sobre fondo", muted, bg, 4.5},
		{"secundario sobre panel", muted, panel, 4.5},
		{"texto primario sobre acento", onAccent(coral), coral, 4.5},
		{"texto sobre hover", fg, surfaceHover(), 4.5},
		{"texto sobre selección", fg, active, 4.5},
	} {
		if ratio := contrastRatio(c.a, c.b); ratio < c.min {
			t.Errorf("%s: contrast %.2f < %.2f", c.name, ratio, c.min)
		}
	}
}

func TestButtonToneCoversEveryLegacyFill(t *testing.T) {
	primary := buttonTone(coral, 154, 40)
	if primary.rest != coral || !primary.primary || primary.fg != onAccent(coral) {
		t.Fatalf("primary tone mismatch: %+v", primary)
	}
	if primary.hover == primary.rest || primary.pressed == primary.hover || primary.pressed == primary.rest {
		t.Fatalf("primary states do not differ: %+v", primary)
	}
	if primary.radius != radiusMD {
		t.Fatalf("primary wide radius=%d", primary.radius)
	}
	if primary.focusRing() != withAlpha(onAccent(coral), 235) {
		t.Fatalf("primary focus ring should contrast with the accent fill")
	}

	circle := buttonTone(coral, 42, 42)
	if circle.radius != radiusPill {
		t.Fatalf("square transport button radius=%d", circle.radius)
	}
	small := buttonTone(ink{}, 38, 35)
	if small.radius != radiusMD {
		t.Fatalf("non-square button radius=%d", small.radius)
	}

	secondary := buttonTone(line, 140, 38)
	if secondary.rest != surfaceRaised() || secondary.hover != surfaceHover() || secondary.border != lineStrong() || secondary.borderW != 1 {
		t.Fatalf("secondary tone mismatch: %+v", secondary)
	}
	if secondary.primary || secondary.active || secondary.fg != fg {
		t.Fatalf("secondary tone flags mismatch: %+v", secondary)
	}

	selected := buttonTone(active, 210, 40)
	if selected.rest != active || !selected.active || selected.border != accentBorder() || selected.borderW != 1 {
		t.Fatalf("selected tone mismatch: %+v", selected)
	}
	if selected.hover == selected.rest {
		t.Fatalf("selected tone has no hover feedback")
	}

	ghost := buttonTone(ink{}, 96, 38)
	if ghost.rest.A != 0 || ghost.hover.A == 0 || ghost.pressed.A <= ghost.hover.A || ghost.fg != fg {
		t.Fatalf("ghost tone mismatch: %+v", ghost)
	}

	custom := buttonTone(rgb(0x336699), 96, 38)
	if custom.rest != rgb(0x336699) || custom.primary || custom.fg != fg {
		t.Fatalf("custom fill tone mismatch: %+v", custom)
	}
}

func TestDesignWidgetsLayoutWithRealShaper(t *testing.T) {
	var ops op.Ops
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	u := &ui{th: th, buttons: map[string]*widget.Clickable{}}
	g := layout.Context{
		Ops:         &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(480, 320)),
	}

	box(g, 0, 0, 120, 40, radiusMD, panel)
	framedBox(g, 0, 0, 120, 40, radiusMD, 1, surfaceRaised(), line)
	framedBox(g, 0, 0, 0, 0, radiusMD, 1, panel, line)
	strokeBox(g, 0, 0, 120, 40, radiusMD, 2, coral)
	strokeBox(g, 0, 0, 10, 10, 100, 2, coral)
	card(g, 0, 0, 120, 40, radiusMD, panel)
	cardRaised(g, 0, 0, 120, 40, radiusMD, panel)
	divider(g, 0, 40, 120)
	u.emptyState(g, 0, 0, 300, "Tu biblioteca está vacía", "Añade una carpeta local para comenzar.")
	u.label(g, 0, 0, 200, 24, typeUI, "Etiqueta", fg, false)
	u.inputField(g, 0, 0, 220, 40, 12, &widget.Editor{SingleLine: true}, "Buscar", typeBody)
	if u.button(g, "design-demo", 0, 0, 154, 40, nil, "Botón", line) {
		t.Fatal("unexpected click without pointer input")
	}
	if _, ok := u.usedButtons["design-demo"]; !ok {
		t.Fatal("button was not registered for the frame cleanup")
	}
	if u.buttons["design-demo"] == nil {
		t.Fatal("button clickable was not created")
	}
	if u.button(g, "design-ghost", 0, 0, 42, 42, nil, "", ink{}) {
		t.Fatal("unexpected ghost click")
	}
	// Leading rows, narrow action buttons and icon+label action buttons all
	// share the same widget path without panicking at tight sizes.
	if u.buttonLeading(g, "design-row", 0, 0, 200, 42, nil, "Gestor de biblioteca", line) {
		t.Fatal("unexpected leading click without pointer input")
	}
	if u.button(g, "design-narrow", 0, 0, 64, 38, nil, "Confirmar", line) {
		t.Fatal("unexpected narrow click without pointer input")
	}
	if u.button(g, "design-icon-action", 0, 0, 154, 40, icons.ActionHome, "Inicio", coral) {
		t.Fatal("unexpected icon click without pointer input")
	}

	// Minimal zero-metric contexts are used by layout-only tests; helpers
	// must degrade to no-ops instead of panicking.
	var tiny op.Ops
	zero := layout.Context{Ops: &tiny}
	u.emptyState(zero, 0, 0, 100, "Vacío", "Detalle")
	u.inputField(zero, 0, 0, 100, 40, 8, nil, "", typeBody)
	u.label(zero, 0, 0, 100, 20, typeBody, "x", fg, false)
	u.text(zero, 0, 0, 0, 20, "oculto", nativeTextStyle{Size: typeBody})
}

func TestNativeCornerRadiusFitsDrawingBounds(t *testing.T) {
	cases := []struct{ w, h, r, want int }{
		{42, 42, radiusPill, 21}, {120, 40, radiusPill, 20}, {3, 5, 12, 1}, {10, 10, -2, 0}, {0, 10, 8, 0}, {100, 100, 8, 8},
	}
	for _, c := range cases {
		if got := nativeCornerRadius(c.w, c.h, c.r); got != c.want {
			t.Fatalf("%+v: got %d", c, got)
		}
	}
}
