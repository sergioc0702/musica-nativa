package scenes

import (
	"image"
	"strings"

	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/commands"
	"musica-nativa/internal/frontend/ui"
)

// Only app commands are recognized; no process invocation, evaluation, or filesystem access.
func TerminalCommand(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "help", "play", "pause", "next", "prev", "home", "scene", "library", "palettes", "motion", "clear":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return ""
	}
}

func runTerminalCommand(u *ui.State, raw string, p ui.PlaybackState) {
	c := &u.TerminalConsole
	if strings.TrimSpace(raw) == "" {
		return
	}
	cmd := TerminalCommand(raw)
	result := "> " + cmd
	switch cmd {
	case "help":
		result = "play pause next prev home scene library palettes motion clear"
	case "play":
		if !p.IsPlaying {
			commands.Control(u, "toggle", 0)
		}
	case "pause":
		if p.IsPlaying {
			commands.Control(u, "toggle", 0)
		}
	case "next", "prev":
		commands.Control(u, cmd, 0)
	case "home":
		u.Navigate("Inicio")
	case "scene":
		u.Navigate("Escena")
	case "library":
		u.Navigate("Canciones")
	case "palettes":
		u.Navigate("Temas")
	case "motion":
		commands.SetAnimationsDisabled(u, !u.Library.AnimationsDisabled)
	case "clear":
		c.Count = 0
		clear(c.Logs[:])
		return
	default:
		result = "Comando desconocido. Escribe help."
	}
	c.Append(result)
}

func drawTerminalConsole(u *ui.State, g ui.Context, r image.Rectangle, p ui.PlaybackState) {
	c := &u.TerminalConsole
	c.Input.SingleLine = true
	c.Input.Submit = true
	c.Input.MaxLen = 40
	ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, ui.Background, ui.LineStrong())
	u.Text(g, r.Min.X+8, r.Min.Y, 23, r.Dy(), ">_", ui.TextStyle{Size: ui.TypeUI, Color: ui.Coral, Bold: true})
	for {
		e, ok := c.Input.Update(g)
		if !ok {
			break
		}
		if ev, ok := e.(widget.SubmitEvent); ok {
			c.Input.SetText("")
			runTerminalCommand(u, ev.Text, p)
		}
	}
	ui.Area(g, r.Min.X+33, r.Min.Y+3, r.Dx()-106, r.Dy()-6, func(g ui.Context) {
		e := material.Editor(u.Material, &c.Input, "help")
		e.TextSize = unit.Sp(ui.TypeUI)
		e.Color = ui.Foreground
		e.HintColor = ui.Muted
		e.Layout(g)
	})
	if u.Button(g, "terminal:execute", r.Max.X-69, r.Min.Y+2, 67, r.Dy()-4, nil, "OK", ui.Coral, "Ejecutar comando de la aplicación") {
		raw := c.Input.Text()
		c.Input.SetText("")
		runTerminalCommand(u, raw, p)
	}
}

func drawTerminalFeedback(u *ui.State, g ui.Context, r image.Rectangle) {
	c := &u.TerminalConsole
	if c.Count == 0 {
		u.Text(g, r.Min.X, r.Min.Y, r.Dx(), min(r.Dy(), 36), "Escribe help para ver los comandos.", ui.TextStyle{Size: 12, Color: ui.Muted, Lines: 2})
		return
	}
	n := min(c.Count, max(1, r.Dy()/25))
	for i := 0; i < n; i++ {
		y := r.Min.Y + i*25
		u.Text(g, r.Min.X, y, r.Dx(), min(25, r.Max.Y-y), c.Logs[c.Count-n+i], ui.TextStyle{Size: 12, Color: ui.Muted})
	}
}
