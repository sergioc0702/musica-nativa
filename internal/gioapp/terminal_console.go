//go:build !wails

package gioapp

import (
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"strings"
)

type nativeTerminalConsole struct {
	input widget.Editor
	logs  [5]string
	count int
}

func (c *nativeTerminalConsole) append(msg string) {
	if c.count < len(c.logs) {
		c.logs[c.count] = msg
		c.count++
		return
	}
	copy(c.logs[:], c.logs[1:])
	c.logs[len(c.logs)-1] = msg
}

// Only app commands are recognized; no process invocation, evaluation, or filesystem access.
func nativeTerminalCommand(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "help", "play", "pause", "next", "prev", "home", "scene", "library", "palettes", "motion", "clear":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return ""
	}
}
func (u *ui) runTerminalCommand(raw string, p PlaybackState) {
	c := &u.terminalConsole
	if strings.TrimSpace(raw) == "" {
		return
	}
	cmd := nativeTerminalCommand(raw)
	result := "> " + cmd
	switch cmd {
	case "help":
		result = "play pause next prev home scene library palettes motion clear"
	case "play":
		if !p.IsPlaying {
			u.control("toggle", 0)
		}
	case "pause":
		if p.IsPlaying {
			u.control("toggle", 0)
		}
	case "next", "prev":
		u.control(cmd, 0)
	case "home":
		u.navigate("Inicio")
	case "scene":
		u.navigate("Escena")
	case "library":
		u.navigate("Canciones")
	case "palettes":
		u.navigate("Temas")
	case "motion":
		u.setNativeAnimationsDisabled(!u.library.AnimationsDisabled)
	case "clear":
		c.count = 0
		clear(c.logs[:])
		return
	default:
		result = "Comando desconocido. Escribe help."
	}
	c.append(result)
}
func (u *ui) drawTerminalConsole(g ctx, r image.Rectangle, p PlaybackState) {
	c := &u.terminalConsole
	c.input.SingleLine = true
	c.input.Submit = true
	c.input.MaxLen = 40
	framedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, bg, lineStrong())
	u.text(g, r.Min.X+8, r.Min.Y, 23, r.Dy(), ">_", nativeTextStyle{Size: typeUI, Color: coral, Bold: true})
	for {
		e, ok := c.input.Update(g)
		if !ok {
			break
		}
		if ev, ok := e.(widget.SubmitEvent); ok {
			c.input.SetText("")
			u.runTerminalCommand(ev.Text, p)
		}
	}
	area(g, r.Min.X+33, r.Min.Y+3, r.Dx()-106, r.Dy()-6, func(g ctx) {
		e := material.Editor(u.th, &c.input, "help")
		e.TextSize = unit.Sp(typeUI)
		e.Color = fg
		e.HintColor = muted
		e.Layout(g)
	})
	if u.button(g, "terminal:execute", r.Max.X-69, r.Min.Y+2, 67, r.Dy()-4, nil, "OK", coral, "Ejecutar comando de la aplicación") {
		raw := c.input.Text()
		c.input.SetText("")
		u.runTerminalCommand(raw, p)
	}
}
func (u *ui) drawTerminalFeedback(g ctx, r image.Rectangle) {
	c := &u.terminalConsole
	if c.count == 0 {
		u.text(g, r.Min.X, r.Min.Y, r.Dx(), min(r.Dy(), 36), "Escribe help para ver los comandos.", nativeTextStyle{Size: 12, Color: muted, Lines: 2})
		return
	}
	n := min(c.count, max(1, r.Dy()/25))
	for i := 0; i < n; i++ {
		y := r.Min.Y + i*25
		u.text(g, r.Min.X, y, r.Dx(), min(25, r.Max.Y-y), c.logs[c.count-n+i], nativeTextStyle{Size: 12, Color: muted})
	}
}
