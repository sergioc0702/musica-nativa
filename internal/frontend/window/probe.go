package window

import (
	"encoding/json"
	"image"
	"os"
	"strconv"
	"strings"

	"gioui.org/io/system"

	"musica-nativa/internal/frontend/appearance"
	"musica-nativa/internal/frontend/commands"
	lyricsview "musica-nativa/internal/frontend/lyrics"
	playerview "musica-nativa/internal/frontend/player"
	"musica-nativa/internal/frontend/settings"
	"musica-nativa/internal/frontend/ui"
)

// The opt-in probe drives the same handlers and reports after Frame returns.
func probe(u *ui.State, line string) {
	a, v, _ := strings.Cut(line, " ")
	n, _ := strconv.Atoi(v)
	switch a {
	case "status", "memory", "heap":
	case "update-check":
		if u.Page == "Actualizaciones" {
			settings.CheckUpdates(u)
		}
	case "panel":
		if n >= 0 && n < 3 {
			u.Shell.Toggle(n)
		}
	case "sidebar":
		u.Shell.Collapsed = !u.Shell.Collapsed
	case "right-panel":
		u.Shell.RightMode = n
	case "nav":
		u.Navigate(v)
	case "scroll":
		u.SelectRow(n)
	case "play":
		commands.Play(u, n)
	case "find":
		u.Search.SetText(v)
		u.Filter()
	case "group":
		if n >= 0 && n < len(u.Groups) && (u.Page == "Álbumes" || u.Page == "Artistas") {
			commands.OpenGroup(u, u.Groups[n], u.Page == "Álbumes")
		}
	case "eq-preset":
		playerview.SetPreset(u, v)
	case "queue-edit":
		commands.QueueEdit(u, v)
	case "folder-remove":
		for _, path := range u.Library.Folders {
			if path == v {
				commands.RemoveFolder(u, path)
				break
			}
		}
	case "favorite":
		if n >= 0 && n < len(u.Rows) {
			commands.ToggleFavorite(u, u.Rows[n].ID)
		}
	case "create-list":
		commands.CreatePlaylist(u, v)
	case "add-list":
		if u.Selected >= 0 && u.Selected < len(u.Rows) {
			commands.AddPlaylistTrack(u, commands.FindPlaylist(u, v), u.Rows[u.Selected].ID)
		}
	case "open-list":
		if id := commands.FindPlaylist(u, v); id != "" {
			commands.OpenPlaylist(u, id)
		}
	case "remove-list-track":
		commands.RemoveSelectedFromPlaylist(u)
	case "lyrics":
		if n >= 0 && n < len(u.Rows) {
			lyricsview.OpenLyrics(u, u.Rows[n].ID)
		}
	case "timing":
		if u.Page == "Letras" && u.Lyrics.Loaded {
			lyricsview.BeginTiming(u)
		}
	case "timing-word":
		if u.Lyrics.Timing.Open {
			u.Lyrics.Timing.Word = true
			lyricsview.RefreshMarkInput(u)
		}
	case "timing-line":
		if u.Lyrics.Timing.Open {
			u.Lyrics.Timing.Word = false
			lyricsview.RefreshMarkInput(u)
		}
	case "timing-text":
		if u.Lyrics.Timing.Open {
			u.Lyrics.Timing.Base.SetText(strings.ReplaceAll(v, "\\n", "\n"))
			lyricsview.PrepareTiming(u)
		}
	case "timing-export":
		if u.Lyrics.Timing.Open && u.Service != nil {
			u.Lyrics.Timing.ExportPath.SetText(v)
			lyricsview.TimingExport(u, u.PlaybackState())
		}
	case "timing-mark":
		if u.Lyrics.Timing.Open && u.Service != nil {
			lyricsview.ApplyMark(u, int64(n), u.PlaybackState(), false)
		}
	case "timing-next":
		if u.Lyrics.Timing.Open {
			lyricsview.MoveTimingSelection(u, 1)
		}
	case "timing-save":
		if u.Lyrics.Timing.Open && u.Service != nil {
			lyricsview.TimingSave(u, u.PlaybackState())
		}
	case "lyrics-settings":
		lyricsview.OpenSettings(u)
	case "save-lyrics":
		if u.Page == "Letras" {
			u.Lyrics.Editor.SetText(v)
			lyricsview.SaveLyrics(u)
		}
	case "theme-new":
		appearance.Open(u, appearance.NewPaletteDraft(u))
	case "theme-edit":
		if t, ok := appearance.ThemeByID(u, v); ok {
			appearance.Open(u, t)
		}
	case "theme-dup":
		if t, ok := appearance.ThemeByID(u, v); ok {
			appearance.Open(u, appearance.Duplicate(t))
		}
	case "theme-field":
		index, text, ok := strings.Cut(v, " ")
		if i, err := strconv.Atoi(index); ok && err == nil && i >= 0 && i < len(u.ThemeUI.Fields) && u.Page == "Editar tema" {
			u.ThemeUI.Fields[i].SetText(text)
		}
	case "theme-save":
		if u.Page == "Editar tema" {
			appearance.Save(u)
		}
	case "theme-preview":
		if u.Page == "Editar tema" {
			appearance.PreviewThemeImage(u)
		}
	case "theme-clear":
		if u.Page == "Editar tema" {
			appearance.ClearThemeBackground(u)
		}
	case "theme-apply":
		appearance.ApplyTheme(u, v)
	case "theme-design":
		if v == "standard" {
			v = ""
		}
		appearance.ApplyDesign(u, v)
	case "theme-motion":
		commands.SetAnimationsDisabled(u, v == "off")
	case "theme-delete":
		appearance.DeleteTheme(u, v)
	case "sort":
		u.ChooseTrackSort(u.Column)
	case "close":
		u.Perform(system.ActionClose)
	default:
		commands.Control(u, a, n)
	}
}

func reportProbe(u *ui.State, cmd string, frames int, size image.Point, p ui.PlaybackState) {
	uv := u.UpdateState.Snapshot()
	mem := nativeMemoryProbe(u, cmd, frames)
	// Las pruebas de rendimiento leen estos campos por posición.
	json.NewEncoder(os.Stdout).Encode([]any{
		cmd, len(u.Rows), u.List.Position.First, u.List.Position.Count,
		u.Selected, p.Path, p.IsPlaying, p.PositionMs,
		p.Volume, u.Message, len(u.Queue), size,
		frames, u.Page, u.Query, len(u.Library.Tracks),
		p.EqualizerOn, p.Equalizer, commands.TrackIDs(u.Queue), u.ScanProgress.Phase,
		u.Shell.Order(), u.Shell.Collapsed, u.Shell.RightMode, u.Shell.Panels[ui.FloatLyrics].LyricLoaded,
		uv.Phase, uv.Version, uv.Status, uv.Busy,
		u.Library.ActiveTheme, u.AuroraChrome, mem,
	})
}
