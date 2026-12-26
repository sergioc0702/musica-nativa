//go:build !wails

package gioapp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"gioui.org/app"
	"gioui.org/op"

	"musica-nativa/internal/updater"
)

// Run abre la ventana y procesa los eventos de Windows hasta su cierre.
func Run() {
	if len(os.Args) == 2 && os.Args[1] == "--icon-license" {
		fmt.Print(nativeIconLicense())
		return
	}
	if updater.RunHelper(os.Args[1:]) {
		return
	}
	lock, err := updater.LockProfile()
	if err != nil {
		updater.ProfileLockedMessage(err)
		return
	}
	defer updater.UnlockProfile(lock)
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Música Nativa · Gio"), app.Size(1280, 760), app.MinSize(900, 560), app.Maximized.Option())
		b := newWindowBridge(w)
		u := newWindowUI(b)
		probeEnabled := os.Getenv("MN_GIO_PROBE") == "1"
		benchmarkIsolate := probeEnabled && os.Getenv("MN_GIO_BENCH_ISOLATE_INPUT") == "1"
		if probeEnabled {
			go func() {
				s := bufio.NewScanner(os.Stdin)
				for s.Scan() {
					u.bench <- s.Text()
					w.Invalidate()
				}
			}()
		}
		go b.run()
		var ops op.Ops
		frames := 0
		for {
			switch e := w.Event().(type) {
			case app.ViewEvent:
				u.windowChrome.view(e, u.activeNativeTheme())
			case app.ConfigEvent:
				active := e.Config.Focused && e.Config.Mode != app.Minimized
				if active != u.windowActive {
					u.windowActive = active
					if active {
						w.Invalidate()
					}
				}
			case app.DestroyEvent:
				close(b.stop)
				<-b.done
				os.Exit(0)
			case app.FrameEvent:
				g := app.NewContext(&ops, e)
				u.drain()
				cmd := ""
				select {
				case cmd = <-u.bench:
					u.probe(cmd)
				default:
				}
				if benchmarkIsolate {
					g = g.Disabled() // do not let desktop mouse/keyboard change benchmark scenario
				} else {
					u.keys(g)
				}
				if u.usedButtons == nil {
					u.usedButtons = make(map[string]struct{})
				}
				clear(u.usedButtons)
				u.redrawAfterClick = false
				p := u.draw(g)
				for id := range u.buttons {
					if _, ok := u.usedButtons[id]; !ok {
						delete(u.buttons, id)
					}
				}
				e.Frame(g.Ops)
				if u.redrawAfterClick {
					w.Invalidate()
				}
				if u.nativeUpdateReady && !u.nativeUpdateReported {
					u.nativeUpdateReported = true
					updater.ReportHealth(os.Args[1:])
					if !probeEnabled {
						u.checkNativeUpdatesAtStartup()
					}
				}
				frames++
				if cmd != "" {
					uv := nativeUpdateUI.snapshot()
					mem := u.nativeMemoryProbe(cmd, frames)
					// Las pruebas de rendimiento leen estos campos por posición.
					json.NewEncoder(os.Stdout).Encode([]any{
						cmd, len(u.rows), u.list.Position.First, u.list.Position.Count,
						u.selected, p.Path, p.IsPlaying, p.PositionMs,
						p.Volume, u.msg, len(u.queue), e.Size,
						frames, u.page, u.query, len(u.library.Tracks),
						p.EqualizerOn, p.Equalizer, nativeTrackIDs(u.queue), u.scanProgress.Phase,
						u.shell.order(), u.shell.collapsed, u.shell.rightMode, u.shell.panels[floatLyrics].lyricLoaded,
						uv.Phase, uv.Version, uv.Status, uv.Busy,
						u.library.ActiveTheme, u.auroraChrome, mem,
					})
				}
			}
		}
	}()
	app.Main()
}
