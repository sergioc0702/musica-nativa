// Package player draws playback controls, the queue and floating panels.
package player

import (
	"fmt"
	"image"
	"math"

	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/widget/material"

	"musica-nativa/internal/frontend/commands"
	geom "musica-nativa/internal/frontend/geometry"
	icons "musica-nativa/internal/frontend/lucideicons"
	"musica-nativa/internal/frontend/palette"
	"musica-nativa/internal/frontend/scenes"
	"musica-nativa/internal/frontend/session"
	"musica-nativa/internal/frontend/ui"
)

func nativeSeekTarget(v float32, d int64) int {
	if d <= 0 || math.IsNaN(float64(v)) {
		return 0
	}
	return int(float64(max(0, min(1, v)))*float64(d) + .5)
}

func playerTint(u *ui.State, t ui.Song) ui.Ink {
	if c := u.CoverTints[session.CoverKey{ID: t.CoverID, Size: 96}]; c.A != 0 {
		return palette.BlendTheme(ui.Panel, c, 12)
	}
	return ui.Panel
}

func DrawBar(u *ui.State, g ui.Context, w, y int, p ui.PlaybackState, cur ui.Song) {
	if w <= 0 {
		return
	}
	c := geom.PlayerControlLayout(w, y)
	fill := playerTint(u, cur)
	if u.HasScene() && !u.VaporwaveChrome {
		fill = ui.SurfaceRaised()
	}
	if u.VaporwaveChrome {
		fill = u.VaporwaveSkin.Deck
	}
	scenes.DrawThemeChrome(u, g, c.Bar, fill, true)
	if p.Path == "" {
		cur = ui.Song{Title: "Nada en reproducción", Artist: "Elige una canción"}
	}
	drawPlayerTrack(u, g, c, p, cur)
	drawPlayerTransport(u, g, c, p)
	drawPlayerTimeline(u, g, c, p)
	drawPlayerTools(u, g, c, p)
}

func drawPlayerTrack(u *ui.State, g ui.Context, c geom.PlayerLayout, p ui.PlaybackState, cur ui.Song) {
	a := c.Artwork
	u.ArtRounded(g, a.Min.X, a.Min.Y, a.Dx(), cur, 96, ui.RadiusLG)
	r := c.TrackCopy
	empty := cur.ID == "" || p.Path == ""
	if empty {
		r.Max.X = c.Track.Max.X
	}
	center := (r.Min.Y + r.Max.Y) / 2
	titleSize := ui.TypeTitle
	if !c.Wide && r.Dx() < 160 {
		titleSize = ui.TypeUI
	}
	if (u.MixtapeChrome || u.VaporwaveChrome) && !c.Wide {
		u.DrawFittedTitle(g, image.Rect(r.Min.X, center-29, r.Max.X, center+10), cur.Title, 15, ui.Foreground)
		u.Caption(g, r.Min.X, center+11, r.Dx(), 20, cur.Artist, ui.Muted)
	} else {
		u.Text(g, r.Min.X, center-21, r.Dx(), 26, cur.Title, ui.TextStyle{Size: titleSize, Bold: true})
		u.Caption(g, r.Min.X, center+5, r.Dx(), 22, cur.Artist, ui.Muted)
	}
	if empty {
		return
	}
	fav := icons.Heart
	fill := ui.Ink{}
	if cur.Favorite {
		fav = icons.HeartFilled
		fill = ui.Active
	}
	r = c.Favorite
	if u.Button(g, "player-favorite", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), fav, "", fill, "Favorito") {
		commands.ToggleFavorite(u, cur.ID)
	}
}

func drawPlayerTransport(u *ui.State, g ui.Context, c geom.PlayerLayout, p ui.PlaybackState) {
	r := c.Transport
	if u.TerminalChrome {
		// Ficha uses an unboxed status-bar transport.
	} else if u.MixtapeChrome {
		// Separate physical keys, no enclosing transport pill.
	} else if u.HasScene() && !u.VaporwaveChrome {
		ui.FramedBox(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, 1, ui.Background, ui.LineStrong())
	} else {
		ui.Box(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.RadiusPill, ui.SurfaceSunken())
	}
	mode := u.Service.PlayMode()
	play := icons.PlayFilled
	if p.IsPlaying {
		play = icons.PauseFilled
	}
	repeat := icons.Repeat
	if mode.Repeat == ui.RepeatOne {
		repeat = icons.Repeat1
	}
	controls := [5]struct {
		id, action, name string
		ic               []byte
		fill             ui.Ink
	}{
		{"player-shuffle", "shuffle", "Aleatorio", icons.Shuffle, ui.Ink{}},
		{"prev", "prev", "Anterior", icons.SkipBack, ui.Ink{}},
		{"toggle", "toggle", "Reproducir o pausar", play, ui.Coral},
		{"next", "next", "Siguiente", icons.SkipForward, ui.Ink{}},
		{"player-repeat", "repeat", "Repetir", repeat, ui.Ink{}},
	}
	if mode.Shuffle {
		controls[0].fill = ui.Active
	}
	if mode.Repeat != ui.RepeatOff {
		controls[4].fill = ui.Active
	}
	for i, b := range controls {
		r := c.Controls[i]
		if u.MixtapeChrome {
			b.fill = u.MixtapeSkin.Paper
			if i == 2 || (i == 0 && mode.Shuffle) || (i == 4 && mode.Repeat != ui.RepeatOff) {
				b.fill = u.MixtapeSkin.Key
			}
			ui.Box(g, r.Min.X, r.Max.Y-3, r.Dx(), 4, 4, palette.BlendTheme(ui.Background, ui.Foreground, 22))
		}
		if u.Button(g, b.id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), b.ic, "", b.fill, b.name) {
			if b.action == "toggle" && p.Path == "" && len(u.Rows) > 0 {
				commands.Play(u, 0)
			} else {
				commands.Control(u, b.action, 0)
			}
		}
	}
}

func nativeTimelineState(p ui.PlaybackState) ui.PlaybackState {
	if p.Path == "" {
		p.PositionMs = 0
		p.DurationMs = 0
	}
	return p
}

func drawPlayerTimeline(u *ui.State, g ui.Context, c geom.PlayerLayout, p ui.PlaybackState) {
	p = nativeTimelineState(p)
	shown := p.PositionMs
	if p.DurationMs > 0 && u.Seek.Dragging() {
		shown = int64(nativeSeekTarget(u.Seek.Value, p.DurationMs))
	}
	r := c.Elapsed
	if u.VaporwaveChrome {
		scenes.VaporwaveVHS(u, g, r, ui.Clock(int(shown/1000)), 20, ui.Muted, text.End)
	} else {
		u.PlaybackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.Clock(int(shown/1000)), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.End})
	}
	r = c.Duration
	if u.VaporwaveChrome {
		scenes.VaporwaveVHS(u, g, r, ui.Clock(int(p.DurationMs/1000)), 20, ui.Muted, text.Start)
	} else {
		u.PlaybackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ui.Clock(int(p.DurationMs/1000)), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.Start})
	}
	r = c.Seek
	if p.DurationMs <= 0 {
		u.SeekPending = false
		u.Seek.Value = 0
		cy := (r.Min.Y + r.Max.Y) / 2
		if u.TerminalChrome {
			scenes.FichaDrawRuler(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0)
			return
		}
		if u.MixtapeChrome {
			scenes.MixtapeTrack(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0)
			return
		}
		if u.HasScene() && !u.VaporwaveChrome {
			ui.BrutalistaDrawTrack(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 0, true)
			return
		}
		ui.Box(g, r.Min.X+6, cy-1, r.Dx()-12, 2, ui.RadiusPill, ui.LineStrong())
		ui.Box(g, r.Min.X+4, cy-4, 8, 8, ui.RadiusPill, ui.Muted)
		return
	}
	playerSeek(u, g, r.Min.X, r.Min.Y, r.Dx(), p)
}

func drawPlayerTools(u *ui.State, g ui.Context, c geom.PlayerLayout, p ui.PlaybackState) {
	eqFill := ui.Ink{}
	if p.EqualizerOn || u.Shell.Panels[ui.FloatEQ].Open {
		eqFill = ui.Active
	}
	for i, t := range [3]struct {
		id, label string
		ic        []byte
		fill      ui.Ink
		panel     int
	}{
		{"player-lyrics", "Letras", icons.Captions, floatTone(u, ui.FloatLyrics), ui.FloatLyrics},
		{"player-queue", "Cola", icons.ListMusic, floatTone(u, ui.FloatQueue), ui.FloatQueue},
		{"player-eq", "Ecualizador", icons.SlidersHorizontal, eqFill, ui.FloatEQ},
	} {
		r := c.ToolButtons[i]
		if u.Button(g, t.id, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), t.ic, "", t.fill, t.label) {
			u.Shell.Toggle(t.panel)
		}
	}
	if p.Volume > 0 {
		u.LastNonzeroVolume = p.Volume
	}
	// The mute control, slider and actual value read as a single control.
	vol := c.Volume
	ui.Box(g, vol.Min.X, vol.Min.Y, vol.Dx(), vol.Dy(), ui.RadiusPill, ui.SurfaceSunken())
	ic := icons.Volume2
	if p.Volume == 0 {
		ic = icons.VolumeX
	}
	r := c.VolumeMute
	if u.Button(g, "player-mute", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), ic, "", ui.Ink{}, "Silenciar o activar sonido") {
		if p.Volume > 0 {
			commands.Control(u, "volume", 0)
		} else {
			commands.Control(u, "volume", max(1, u.LastNonzeroVolume))
		}
	}
	r = c.VolumeSlider
	commands.Slider(u, g, r.Min.X, r.Min.Y, r.Dx(), &u.Volume, "volume", p.Volume, 100)
	r = c.VolumeValue
	u.PlaybackAlignedText(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), fmt.Sprintf("%d%%", p.Volume), ui.TextStyle{Size: ui.TypeCaption, Color: ui.Muted, Align: text.Middle})
}

func playerSeek(u *ui.State, g ui.Context, x, y, w int, p ui.PlaybackState) {
	if w <= 0 {
		return
	}
	ui.Area(g, x, y, w, 34, func(g ui.Context) {
		was := u.Seek.Dragging()
		changed := u.Seek.Update(g)
		dragging := u.Seek.Dragging()
		if changed || was {
			u.SeekPending = true
		}
		if !dragging && u.SeekPending {
			u.SeekPending = false
			if p.DurationMs > 0 {
				commands.Control(u, "seek", nativeSeekTarget(u.Seek.Value, p.DurationMs))
			}
		} else if !dragging && !changed {
			u.Seek.Value = float32(max(0, p.PositionMs)) / float32(max(1, p.DurationMs))
			u.Seek.Value = max(0, min(1, u.Seek.Value))
		}
		if u.TerminalChrome {
			semantic.LabelOp("Posición de reproducción").Add(g.Ops)
			pointer.CursorPointer.Add(g.Ops)
			u.Seek.Layout(g, layout.Horizontal, 0)
			scenes.FichaDrawRuler(g, 0, 0, w, 34, u.Seek.Value)
		} else if u.MixtapeChrome {
			semantic.LabelOp("Posición de reproducción").Add(g.Ops)
			u.Seek.Layout(g, layout.Horizontal, 0)
			scenes.MixtapeTrack(g, 0, 0, w, 34, u.Seek.Value)
		} else if u.HasScene() && !u.VaporwaveChrome {
			ui.BrutalistaSlider(g, w, 34, &u.Seek, true, "Posición de reproducción")
		} else {
			s := material.Slider(u.Material, &u.Seek)
			s.Color = ui.Coral
			s.Layout(g)
		}
	})
}
