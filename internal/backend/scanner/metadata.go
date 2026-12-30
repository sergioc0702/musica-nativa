package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
	"github.com/gopxl/beep"
	"github.com/gopxl/beep/flac"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/wav"

	"musica-nativa/internal/domain/library"
)

func readTrack(path string, info os.FileInfo) (library.Track, *library.Artwork, error) {
	resolved, err := filepath.Abs(path)
	if err != nil {
		return library.Track{}, nil, err
	}
	resolved = filepath.Clean(resolved)
	pathHash := sha256.Sum256([]byte(strings.ToLower(resolved)))
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	track := library.Track{
		ID:           hex.EncodeToString(pathHash[:]),
		Path:         resolved,
		Title:        base,
		Artist:       "Artista desconocido",
		Album:        "Sencillos",
		AlbumArtist:  "Artista desconocido",
		Format:       strings.TrimPrefix(strings.ToUpper(filepath.Ext(path)), "."),
		SizeBytes:    info.Size(),
		ModifiedUnix: info.ModTime().Unix(),
		Available:    true,
	}

	file, err := os.Open(path)
	if err != nil {
		return library.Track{}, nil, err
	}
	metadata, tagErr := tag.ReadFrom(file)
	_ = file.Close()
	var artwork *library.Artwork
	if tagErr == nil && metadata != nil {
		if value := strings.TrimSpace(metadata.Title()); value != "" {
			track.Title = value
		}
		if value := strings.TrimSpace(metadata.Artist()); value != "" {
			track.Artist = value
		}
		if value := strings.TrimSpace(metadata.Album()); value != "" {
			track.Album = value
		}
		if value := strings.TrimSpace(metadata.AlbumArtist()); value != "" {
			track.AlbumArtist = value
		} else {
			track.AlbumArtist = track.Artist
		}
		track.Genre = strings.TrimSpace(metadata.Genre())
		track.Year = metadata.Year()
		track.TrackNumber, _ = metadata.Track()
		track.DiscNumber, _ = metadata.Disc()
		if picture := metadata.Picture(); picture != nil {
			if art, ok := library.NewArtwork(picture.Data); ok {
				artwork = &art
			}
		}
	}
	track.DurationSeconds = probeDuration(resolved)
	return track, artwork, nil
}

func probeDuration(path string) int {
	file, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer file.Close()

	var stream beep.StreamSeekCloser
	var format beep.Format
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		stream, format, err = mp3.Decode(file)
	case ".wav":
		stream, format, err = wav.Decode(file)
	case ".flac":
		stream, format, err = flac.Decode(file)
	default:
		return 0
	}
	if err != nil || stream == nil || format.SampleRate <= 0 {
		return 0
	}
	defer stream.Close()
	seconds := stream.Len() / int(format.SampleRate)
	if stream.Len()%int(format.SampleRate) > 0 {
		seconds++
	}
	return seconds
}

// ReadLyrics returns the lyrics stored in the tags of the file at path, or ""
// when it has none or cannot be read.
func ReadLyrics(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	metadata, err := tag.ReadFrom(file)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(metadata.Lyrics())
}
