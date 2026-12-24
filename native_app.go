//go:build gio

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"os"
	"strconv"
	"strings"
)

type ui struct {
	*bridge
	th               *material.Theme
	library          AppState
	all, rows, queue []song
	byID             map[string]song
	list             widget.List
	search           widget.Editor
	seek, volume     widget.Float
	buttons          map[string]*widget.Clickable
	cache            map[coverKey]paint.ImageOp
	pending          map[coverKey]bool
	fifo             []coverKey
	page, query, msg string
	selected, col    int
	desc             bool
	bench            chan string
	lastPath         string
	queueDirty       bool
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Música Nativa · Gio"), app.Size(1280, 760), app.MinSize(900, 560), app.Maximized.Option())
		b := &bridge{Window: w, jobs: make(chan command, 64), images: make(chan coverKey, 32), results: make(chan cover, 32), refresh: make(chan bool, 1), states: make(chan AppState, 2), errors: make(chan error, 4), stop: make(chan struct{}), done: make(chan struct{})}
		u := &ui{bridge: b, th: material.NewTheme(), page: "Inicio", buttons: map[string]*widget.Clickable{}, cache: map[coverKey]paint.ImageOp{}, pending: map[coverKey]bool{}, bench: make(chan string, 4)}
		u.th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
		u.list.Axis = layout.Vertical
		u.search.SingleLine = true
		if os.Getenv("MN_GIO_PROBE") == "1" {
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
				u.keys(g)
				p := u.draw(g)
				e.Frame(g.Ops)
				frames++
				if cmd != "" {
					json.NewEncoder(os.Stdout).Encode([]any{cmd, len(u.rows), u.list.Position.First, u.list.Position.Count, u.selected, p.Path, p.IsPlaying, p.PositionMs, p.Volume, u.msg, len(u.queue), e.Size, frames})
				}
			}
		}
	}()
	app.Main()
}
func (u *ui) drain() {
	for {
		select {
		case a := <-u.states:
			u.library = a
			for _, t := range a.Themes {
				if t.ID == a.ActiveTheme {
					bg = parseInk(t.Background, bg)
					panel = parseInk(t.Surface, panel)
					fg = parseInk(t.Text, fg)
					muted = parseInk(t.Muted, muted)
					coral = parseInk(t.Accent, coral)
				}
			}
			u.byID = make(map[string]song, len(a.Tracks))
			for _, t := range a.Tracks {
				u.byID[t.ID] = t
			}
			u.queueDirty = true
			u.navigate(u.page)
		case e := <-u.errors:
			u.msg = e.Error()
		case c := <-u.results:
			delete(u.pending, c.key)
			u.remember(c)
		default:
			return
		}
	}
}
func (u *ui) navigate(page string) {
	u.msg = ""
	u.page = page
	u.all = u.library.Tracks
	u.col = 0
	u.desc = false
	switch page {
	case "Álbumes":
		u.col = 2
	case "Artistas":
		u.col = 1
	case "Favoritos":
		u.all = nil
		for _, t := range u.library.Tracks {
			if t.Favorite {
				u.all = append(u.all, t)
			}
		}
	case "Cola":
		u.all = u.queue
	case "Ajustes", "Playlists":
		u.all = nil
		u.msg = "Disponible en la versión completa"
	}
	u.filter()
}
func (u *ui) filter() {
	u.query = u.search.Text()
	for id := range u.buttons {
		if strings.HasPrefix(id, "row") {
			delete(u.buttons, id)
		}
	}
	if u.page == "Cola" && u.query == "" {
		u.rows = u.all
	} else {
		u.rows = filterSongs(u.all, u.query, u.col, u.desc)
	}
	u.selectRow(0)
}
func (u *ui) selectRow(i int) {
	u.selected = max(0, min(i, len(u.rows)-1))
	u.list.ScrollTo(u.selected)
}
func (u *ui) play(i int) {
	if i < 0 || i >= len(u.rows) {
		return
	}
	u.selected = i
	rows := u.rows
	u.send(func(s *LibraryService) error {
		ids := make([]string, 0, len(rows))
		at := 0
		for j, t := range rows {
			if j == i {
				at = len(ids)
			}
			if t.Available {
				ids = append(ids, t.ID)
			}
		}
		if rows[i].Available {
			s.SetQueue(ids, at)
		}
		return s.PlayTrack(rows[i].ID)
	})
	u.lastPath = ""
	u.queueDirty = true
}
func (u *ui) control(a string, n int) {
	if a == "toggle" && u.library.Tracks != nil && u.service.player.State().Path == "" {
		u.play(u.selected)
		return
	}
	u.send(func(s *LibraryService) error {
		switch a {
		case "next":
			return s.NextTrack()
		case "prev":
			return s.PreviousTrack()
		case "toggle":
			s.TogglePlayback()
		case "volume":
			s.SetVolume(n)
		case "seek":
			s.SeekTo(int64(n))
		case "shuffle":
			s.SetShuffle(!s.PlayMode().Shuffle)
		case "repeat":
			m := s.PlayMode()
			_, err := s.SetRepeat(map[string]string{RepeatOff: RepeatAll, RepeatAll: RepeatOne, RepeatOne: RepeatOff}[m.Repeat])
			return err
		}
		return nil
	})
}
func (u *ui) keys(g layout.Context) {
	for {
		if g.Focused(&u.search) {
			if _, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
				g.Execute(key.FocusCmd{})
				u.search.SetText("")
				u.filter()
			}
			return
		}
		for _, b := range u.buttons {
			if g.Focused(b) {
				if _, ok := g.Event(key.Filter{Name: key.NameEscape}); ok {
					g.Execute(key.FocusCmd{})
				}
				return
			}
		}
		ev, ok := g.Event(key.Filter{Name: key.NameEnd}, key.Filter{Name: key.NameHome}, key.Filter{Name: key.NameUpArrow}, key.Filter{Name: key.NameDownArrow}, key.Filter{Name: key.NameReturn}, key.Filter{Name: key.NameSpace}, key.Filter{Name: key.NameEscape}, key.Filter{Name: "K", Required: key.ModCtrl})
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		if e.Name == "K" {
			g.Execute(key.FocusCmd{Tag: &u.search})
			continue
		}
		if e.Name == key.NameEscape {
			g.Execute(key.FocusCmd{})
			u.search.SetText("")
			u.msg = ""
			continue
		}
		switch e.Name {
		case key.NameEnd:
			u.selectRow(len(u.rows) - 1)
		case key.NameHome:
			u.selectRow(0)
		case key.NameUpArrow:
			u.selectRow(u.selected - 1)
		case key.NameDownArrow:
			u.selectRow(u.selected + 1)
		case key.NameReturn:
			u.play(u.selected)
		case key.NameSpace:
			u.control("toggle", 0)
		}
	}
}

// The opt-in probe drives the same handlers and reports after Frame returns.
func (u *ui) probe(line string) {
	a, v, _ := strings.Cut(line, " ")
	n, _ := strconv.Atoi(v)
	switch a {
	case "status":
	case "nav":
		u.navigate(v)
	case "scroll":
		u.selectRow(n)
	case "play":
		u.play(n)
	case "find":
		u.search.SetText(v)
		u.filter()
	case "sort":
		u.desc = !u.desc
		u.filter()
	case "close":
		u.Perform(system.ActionClose)
	default:
		u.control(a, n)
	}
}
func clock(s int) string { return fmt.Sprintf("%d:%02d", s/60, s%60) }

// Keep album tiles separate from the single now-playing image. Otherwise
// each tile evicts the next one, invalidating the window indefinitely.
func (u *ui) remember(c cover) {
	limit := map[int]int{96: 64, 256: 16, 640: 1}[c.key.size]
	first, count := -1, 0
	for i, k := range u.fifo {
		if k.size == c.key.size {
			if first < 0 {
				first = i
			}
			count++
		}
	}
	if count >= limit && first >= 0 {
		delete(u.cache, u.fifo[first])
		u.fifo = append(u.fifo[:first], u.fifo[first+1:]...)
	}
	u.fifo = append(u.fifo, c.key)
	u.cache[c.key] = c.img
}
