package ui

import (
	"image"
	"testing"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/domain/themes/catalog"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/platform"
)

type paletteSnapshot struct{ bg, panel, fg, muted, coral, line, active Ink }

func savePalette() paletteSnapshot {
	return paletteSnapshot{Background, Panel, Foreground, Muted, Coral, Line, Active}
}

func (p paletteSnapshot) restore() {
	Background, Panel, Foreground, Muted, Coral, Line, Active = p.bg, p.panel, p.fg, p.muted, p.coral, p.line, p.active
}

func applyPalette(t Theme) {
	Background, Panel, Foreground, Muted, Coral = palette.ThemePalette(t)
	Line = palette.BlendTheme(Panel, Foreground, 10)
	Active = palette.BlendTheme(Panel, Coral, 30)
}

func TestDesignTokensKeepTheirOrder(t *testing.T) {
	spacing := []int{spaceXXS, spaceXS, spaceSM, SpaceMD, SpaceLG, SpaceXL, space2XL, space3XL, space4XL}
	for i := 1; i < len(spacing); i++ {
		if spacing[i] <= spacing[i-1] {
			t.Fatalf("spacing scale is not strictly increasing: %v", spacing)
		}
	}
	radii := []int{RadiusXS, RadiusSM, RadiusMD, RadiusLG, RadiusXL, RadiusPill}
	for i := 1; i < len(radii); i++ {
		if radii[i] <= radii[i-1] {
			t.Fatalf("radius scale is not strictly increasing: %v", radii)
		}
	}
	typeScale := []int{TypeMicro, TypeCaption, TypeUI, TypeBody, TypeTitle, TypeSubheading, TypeSection, TypePageTitle, TypeDisplay}
	for i := 1; i < len(typeScale); i++ {
		if typeScale[i] <= typeScale[i-1] {
			t.Fatalf("type scale is not strictly increasing: %v", typeScale)
		}
	}
	if !(controlSM < controlMD && controlMD < controlLG) {
		t.Fatalf("control heights are not ordered: %d %d %d", controlSM, controlMD, controlLG)
	}
	if !(iconSM < IconMD && IconMD < iconLG && iconLG <= controlMD) {
		t.Fatalf("icon sizes do not fit their controls: %d %d %d", iconSM, IconMD, iconLG)
	}
}

func TestDesignPaletteContrastForBuiltInThemes(t *testing.T) {
	saved := savePalette()
	defer saved.restore()

	for _, theme := range catalog.BuiltIn() {
		applyPalette(theme)
		checks := []struct {
			name        string
			a, b        Ink
			minContrast float64
		}{
			{"texto sobre fondo", Foreground, Background, 7},
			{"texto sobre panel", Foreground, Panel, 7},
			{"texto sobre superficie elevada", Foreground, SurfaceRaised(), 7},
			{"texto sobre hover", Foreground, surfaceHover(), 7},
			{"secundario sobre fondo", Muted, Background, 4.5},
			{"secundario sobre panel", Muted, Panel, 4.5},
			{"secundario sobre superficie elevada", Muted, SurfaceRaised(), 4.5},
			{"texto sobre selección", Foreground, Active, 4.5},
			{"texto primario sobre acento", OnAccent(Coral), Coral, 4.5},
			{"acento como borde sobre superficie", Coral, SurfaceRaised(), 3},
		}
		for _, c := range checks {
			if got := platform.ContrastRatio(c.a, c.b); got < c.minContrast {
				t.Errorf("%s: %s contrast %.2f < %.2f", theme.ID, c.name, got, c.minContrast)
			}
		}
		if SurfaceRaised() == Panel || surfaceHover() == SurfaceRaised() || LineStrong() == Line || AccentBorder() == Line {
			t.Errorf("%s: derived surfaces did not react to the active palette", theme.ID)
		}
	}
}

func TestDesignAccentForegroundHandlesCustomThemes(t *testing.T) {
	cases := []struct {
		name   string
		accent Ink
		want   Ink
	}{
		{"coral incluido", palette.RGB(0xff7a59), palette.BlendTheme(palette.RGB(0), palette.RGB(0xff7a59), 10)},
		{"verde incluido", palette.RGB(0x7fd1a0), palette.BlendTheme(palette.RGB(0), palette.RGB(0x7fd1a0), 10)},
		{"azul incluido", palette.RGB(0x7aa2ff), palette.BlendTheme(palette.RGB(0), palette.RGB(0x7aa2ff), 10)},
		{"acento oscuro", palette.RGB(0x1b2a5e), palette.BlendTheme(palette.RGB(0xffffff), palette.RGB(0x1b2a5e), 6)},
		{"acento amarillo", palette.RGB(0xffd43b), palette.BlendTheme(palette.RGB(0), palette.RGB(0xffd43b), 10)},
		{"acento marrón", palette.RGB(0xb45309), palette.BlendTheme(palette.RGB(0xffffff), palette.RGB(0xb45309), 6)},
	}
	for _, c := range cases {
		got := OnAccent(c.accent)
		if got != c.want {
			t.Errorf("%s: onAccent=%v want %v", c.name, got, c.want)
		}
		if ratio := platform.ContrastRatio(got, c.accent); ratio < 4.5 {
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
		a, b Ink
		min  float64
	}{
		{"texto sobre fondo", Foreground, Background, 7},
		{"texto sobre panel", Foreground, Panel, 7},
		{"secundario sobre fondo", Muted, Background, 4.5},
		{"secundario sobre panel", Muted, Panel, 4.5},
		{"texto primario sobre acento", OnAccent(Coral), Coral, 4.5},
		{"texto sobre hover", Foreground, surfaceHover(), 4.5},
		{"texto sobre selección", Foreground, Active, 4.5},
	} {
		if ratio := platform.ContrastRatio(c.a, c.b); ratio < c.min {
			t.Errorf("%s: contrast %.2f < %.2f", c.name, ratio, c.min)
		}
	}
}

func TestButtonToneCoversEveryLegacyFill(t *testing.T) {
	primary := buttonTone(Coral, 154, 40)
	if primary.rest != Coral || !primary.primary || primary.fg != OnAccent(Coral) {
		t.Fatalf("primary tone mismatch: %+v", primary)
	}
	if primary.hover == primary.rest || primary.pressed == primary.hover || primary.pressed == primary.rest {
		t.Fatalf("primary states do not differ: %+v", primary)
	}
	if primary.radius != RadiusMD {
		t.Fatalf("primary wide radius=%d", primary.radius)
	}
	if primary.focusRing() != WithAlpha(OnAccent(Coral), 235) {
		t.Fatalf("primary focus ring should contrast with the accent fill")
	}

	circle := buttonTone(Coral, 42, 42)
	if circle.radius != RadiusPill {
		t.Fatalf("square transport button radius=%d", circle.radius)
	}
	small := buttonTone(Ink{}, 38, 35)
	if small.radius != RadiusMD {
		t.Fatalf("non-square button radius=%d", small.radius)
	}

	secondary := buttonTone(Line, 140, 38)
	if secondary.rest != SurfaceRaised() || secondary.hover != surfaceHover() || secondary.border != LineStrong() || secondary.borderW != 1 {
		t.Fatalf("secondary tone mismatch: %+v", secondary)
	}
	if secondary.primary || secondary.active || secondary.fg != Foreground {
		t.Fatalf("secondary tone flags mismatch: %+v", secondary)
	}

	selected := buttonTone(Active, 210, 40)
	if selected.rest != Active || !selected.active || selected.border != AccentBorder() || selected.borderW != 1 {
		t.Fatalf("selected tone mismatch: %+v", selected)
	}
	if selected.hover == selected.rest {
		t.Fatalf("selected tone has no hover feedback")
	}

	ghost := buttonTone(Ink{}, 96, 38)
	if ghost.rest.A != 0 || ghost.hover.A == 0 || ghost.pressed.A <= ghost.hover.A || ghost.fg != Foreground {
		t.Fatalf("ghost tone mismatch: %+v", ghost)
	}

	custom := buttonTone(palette.RGB(0x336699), 96, 38)
	if custom.rest != palette.RGB(0x336699) || custom.primary || custom.fg != Foreground {
		t.Fatalf("custom fill tone mismatch: %+v", custom)
	}
}

func TestDesignWidgetsLayoutWithRealShaper(t *testing.T) {
	var ops op.Ops
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	u := &State{Material: th, Buttons: map[string]*widget.Clickable{}}
	g := layout.Context{
		Ops:         &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(480, 320)),
	}

	Box(g, 0, 0, 120, 40, RadiusMD, Panel)
	FramedBox(g, 0, 0, 120, 40, RadiusMD, 1, SurfaceRaised(), Line)
	FramedBox(g, 0, 0, 0, 0, RadiusMD, 1, Panel, Line)
	StrokeBox(g, 0, 0, 120, 40, RadiusMD, 2, Coral)
	StrokeBox(g, 0, 0, 10, 10, 100, 2, Coral)
	Card(g, 0, 0, 120, 40, RadiusMD, Panel)
	CardRaised(g, 0, 0, 120, 40, RadiusMD, Panel)
	Divider(g, 0, 40, 120)
	u.EmptyState(g, 0, 0, 300, "Tu biblioteca está vacía", "Añade una carpeta local para comenzar.")
	u.label(g, 0, 0, 200, 24, TypeUI, "Etiqueta", Foreground, false)
	u.InputField(g, 0, 0, 220, 40, 12, &widget.Editor{SingleLine: true}, "Buscar", TypeBody)
	if u.Button(g, "design-demo", 0, 0, 154, 40, nil, "Botón", Line) {
		t.Fatal("unexpected click without pointer input")
	}
	if _, ok := u.UsedButtons["design-demo"]; !ok {
		t.Fatal("button was not registered for the frame cleanup")
	}
	if u.Buttons["design-demo"] == nil {
		t.Fatal("button clickable was not created")
	}
	if u.Button(g, "design-ghost", 0, 0, 42, 42, nil, "", Ink{}) {
		t.Fatal("unexpected ghost click")
	}
	// Leading rows, narrow action buttons and icon+label action buttons all
	// share the same widget path without panicking at tight sizes.
	if u.ButtonLeading(g, "design-row", 0, 0, 200, 42, nil, "Gestor de biblioteca", Line) {
		t.Fatal("unexpected leading click without pointer input")
	}
	if u.Button(g, "design-narrow", 0, 0, 64, 38, nil, "Confirmar", Line) {
		t.Fatal("unexpected narrow click without pointer input")
	}
	if u.Button(g, "design-icon-action", 0, 0, 154, 40, icons.House, "Inicio", Coral) {
		t.Fatal("unexpected icon click without pointer input")
	}

	// Minimal zero-metric contexts are used by layout-only tests; helpers
	// must degrade to no-ops instead of panicking.
	var tiny op.Ops
	zero := layout.Context{Ops: &tiny}
	u.EmptyState(zero, 0, 0, 100, "Vacío", "Detalle")
	u.InputField(zero, 0, 0, 100, 40, 8, nil, "", TypeBody)
	u.label(zero, 0, 0, 100, 20, TypeBody, "x", Foreground, false)
	u.Text(zero, 0, 0, 0, 20, "oculto", TextStyle{Size: TypeBody})
}

func TestNativeCornerRadiusFitsDrawingBounds(t *testing.T) {
	cases := []struct{ w, h, r, want int }{
		{42, 42, RadiusPill, 21}, {120, 40, RadiusPill, 20}, {3, 5, 12, 1}, {10, 10, -2, 0}, {0, 10, 8, 0}, {100, 100, 8, 8},
	}
	for _, c := range cases {
		if got := CornerRadius(c.w, c.h, c.r); got != c.want {
			t.Fatalf("%+v: got %d", c, got)
		}
	}
}
