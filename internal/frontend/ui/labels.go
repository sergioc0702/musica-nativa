package ui

import (
	"fmt"
	"strings"

	"musica-nativa/internal/domain/collection"
	"musica-nativa/internal/domain/themes/brutalista"
	"musica-nativa/internal/domain/themes/family"
	"musica-nativa/internal/domain/themes/mixtape"
	"musica-nativa/internal/domain/themes/terminal"
	"musica-nativa/internal/domain/themes/vaporwave"
)

func (u *State) HomeHeroCopy(p PlaybackState, cur Song, m *collection.Overview) (Song, string, string, string) {
	track := cur
	title, detail, eyebrow := "Vuelve a tu música", "Elige una canción y vuelve a conectar con tu biblioteca.", "TU ESPACIO MUSICAL"
	if p.Path != "" && cur.ID != "" {
		title = cur.Title
		detail = cur.Artist + " · " + cur.Album
		eyebrow = "AHORA EN TU REPRODUCTOR"
	}
	if p.Path == "" && u.Home.History.Resume != nil {
		if t, ok := u.ByID[u.Home.History.Resume.TrackID]; ok {
			track = t
			title = t.Title
			detail = t.Artist + " · Continúa desde donde lo dejaste"
			eyebrow = "CONTINÚA ESCUCHANDO"
		}
	}
	if track.ID == "" && len(m.Daily) > 0 {
		track = m.Daily[0]
	}
	return track, title, detail, eyebrow
}

func GroupTileSubtitle(group collection.Group, album, homeShelf bool) string {
	count := fmt.Sprintf("%d canciones", len(group.Tracks))
	if len(group.Tracks) == 1 {
		count = "1 canción"
	}
	if !album {
		return count
	}
	artist := strings.TrimSpace(group.Artist)
	if artist == "" {
		artist = "Artista desconocido"
	}
	if homeShelf {
		return artist
	}
	return artist + " · " + count
}

func (u *State) ShelfPlayEmphasized(g Context, id string) bool {
	for _, key := range []string{id, id + ":play"} {
		if b := u.Buttons[key]; b != nil && (b.Hovered() || b.Pressed() || g.Focused(b)) {
			return true
		}
	}
	return false
}

func LibraryDuration(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d h %02d min", seconds/3600, seconds%3600/60)
	}
	if seconds >= 60 {
		return fmt.Sprintf("%d min", seconds/60)
	}
	return fmt.Sprintf("%d s", max(0, seconds))
}

func DesignName(id string) string {
	switch id {
	case designfamily.Standard:
		return "Estándar"
	case vaporwave.Design:
		return "Vaporwave"
	case mixtape.Design:
		return "Mixtape"
	case terminal.Design:
		return "Terminal"
	case brutalista.Design:
		return "Brutalista"
	default:
		return id
	}
}

func PaletteName(t Theme) string {
	if t.BuiltIn && t.Design != designfamily.Standard {
		return strings.TrimPrefix(t.Name, DesignName(t.Design)+" · ")
	}
	return t.Name
}
