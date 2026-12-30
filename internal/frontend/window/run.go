// Package window owns the Gio event loop and composes the visible views.
package window

import (
	"bufio"
	"os"

	"gioui.org/app"
	"gioui.org/op"

	"musica-nativa/internal/contract"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

// Run abre la ventana y procesa los eventos de Windows hasta su cierre.
func Run(open contract.OpenSession, updates contract.Updates) {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Música Nativa · Gio"), app.Size(1280, 760), app.MinSize(900, 560), app.Maximized.Option())
		b := session.New(w)
		b.Updates = updates
		u := ui.New(b)
		probeEnabled := os.Getenv("MN_GIO_PROBE") == "1"
		benchmarkIsolate := probeEnabled && os.Getenv("MN_GIO_BENCH_ISOLATE_INPUT") == "1"
		if probeEnabled {
			go func() {
				s := bufio.NewScanner(os.Stdin)
				for s.Scan() {
					u.Bench <- s.Text()
					w.Invalidate()
				}
			}()
		}
		go b.Run(open)
		var ops op.Ops
		frames := 0
		for {
			switch e := w.Event().(type) {
			case app.ViewEvent:
				u.WindowChrome.View(e, u.ActiveTheme())
			case app.ConfigEvent:
				active := e.Config.Focused && e.Config.Mode != app.Minimized
				if active != u.WindowActive {
					u.WindowActive = active
					if active {
						w.Invalidate()
					}
				}
			case app.DestroyEvent:
				close(b.Stop)
				<-b.Done
				os.Exit(0)
			case app.FrameEvent:
				g := app.NewContext(&ops, e)
				Drain(u)
				cmd := ""
				select {
				case cmd = <-u.Bench:
					probe(u, cmd)
				default:
				}
				if benchmarkIsolate {
					g = g.Disabled() // do not let desktop mouse/keyboard change benchmark scenario
				} else {
					keys(u, g)
				}
				if u.UsedButtons == nil {
					u.UsedButtons = make(map[string]struct{})
				}
				clear(u.UsedButtons)
				u.RedrawAfterClick = false
				p := draw(u, g)
				for id := range u.Buttons {
					if _, ok := u.UsedButtons[id]; !ok {
						delete(u.Buttons, id)
					}
				}
				e.Frame(g.Ops)
				if u.RedrawAfterClick {
					w.Invalidate()
				}
				if u.UpdateReady && !u.UpdateReported {
					u.UpdateReported = true
					updates.ReportHealth()
					if !probeEnabled {
						checkNativeUpdatesAtStartup(u)
					}
				}
				frames++
				if cmd != "" {
					reportProbe(u, cmd, frames, e.Size, p)
				}
			}
		}
	}()
	app.Main()
}
