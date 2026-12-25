package core

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xiaowumin-mark/smtc-suite-go/pkg/smtc"
	"github.com/xiaowumin-mark/smtc-suite-go/pkg/smtc/create"
)

type windowsMediaSession struct {
	session   *create.Creator
	thumbnail string
	last      mediaSessionSnapshot
}

func mediaStatus(s mediaSessionSnapshot) smtc.PlaybackStatus {
	if s.playing {
		return smtc.PlaybackStatusPlaying
	}
	if s.duration > 0 && s.position >= s.duration {
		return smtc.PlaybackStatusStopped
	}
	return smtc.PlaybackStatusPaused
}
func mediaTimeline(s mediaSessionSnapshot) smtc.TimelineInfo {
	duration := max(s.duration, 0)
	position := min(max(s.position, 0), duration)
	return smtc.TimelineInfo{EndTime: time.Duration(duration) * time.Millisecond, MaxSeekTime: time.Duration(duration) * time.Millisecond, Position: time.Duration(position) * time.Millisecond}
}

func (s *LibraryService) openMediaSession(ctx context.Context, snap mediaSessionSnapshot) (mediaSessionDriver, error) {
	info := smtc.MediaInfo{Title: strings.TrimSuffix(filepath.Base(snap.path), filepath.Ext(snap.path)), Artist: "Desconocido", PlaybackType: smtc.PlaybackTypeMusic}
	coverID := ""
	if id, err := s.store.TrackIDByPath(ctx, snap.path); err == nil {
		if track, err := s.store.Track(ctx, id); err == nil {
			if track.Title != "" {
				info.Title = track.Title
			}
			if track.Artist != "" {
				info.Artist = track.Artist
			}
			coverID = track.CoverID
		}
	}
	buttons := create.Buttons{Play: true, Pause: true, Next: true, Previous: true}
	c, err := create.New(&create.Config{MediaInfo: info, AppMediaID: "musica-nativa", PlaybackStatus: mediaStatus(snap), Buttons: &buttons, TimelineInfo: mediaTimeline(snap)})
	if err != nil {
		return nil, err
	}
	d := &windowsMediaSession{session: c, last: snap}
	// Windows reads the thumbnail lazily; keep the temporary file alive until the
	// session is released. Failure to show artwork must not prevent playback.
	if coverID != "" {
		if art, err := s.store.Artwork(ctx, coverID); err == nil {
			ext := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[art.MIME]
			if ext != "" {
				if f, err := os.CreateTemp("", "musica-nativa-media-*"+ext); err == nil {
					name := f.Name()
					_, writeErr := f.Write(art.Data)
					closeErr := f.Close()
					if writeErr == nil && closeErr == nil {
						if err := c.SetThumbnailFromFile(name); err == nil {
							d.thumbnail = name
						} else {
							log.Printf("Windows media artwork unavailable: %v", err)
						}
					}
					if d.thumbnail == "" {
						_ = os.Remove(name)
					}
				}
			}
		}
	}
	return d, nil
}
func (s *windowsMediaSession) update(next mediaSessionSnapshot) error {
	if mediaStatus(next) != mediaStatus(s.last) {
		if err := s.session.SetPlaybackStatus(mediaStatus(next)); err != nil {
			return err
		}
	}
	if next.duration > 0 && (next.position != s.last.position || next.duration != s.last.duration) {
		if err := s.session.SetTimelineInfo(mediaTimeline(next)); err != nil {
			return err
		}
	}
	s.last = next
	return nil
}
func (s *windowsMediaSession) buttons() <-chan smtc.Button { return s.session.ButtonEvents() }
func (s *windowsMediaSession) close() {
	_ = s.session.SetEnabled(false)
	if err := s.session.Close(); err != nil {
		log.Printf("Windows media session close: %v", err)
	}
	if s.thumbnail != "" {
		_ = os.Remove(s.thumbnail)
	}
}

// Keep Windows integration off the decoder, audio callback and app UI thread.
func (s *LibraryService) runMediaSession(ctx context.Context) {
	defer close(s.mediaDone)
	syncer := mediaSessionSync{open: func(snap mediaSessionSnapshot) (mediaSessionDriver, error) { return s.openMediaSession(ctx, snap) }}
	defer syncer.close()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	refresh := func() {
		state := s.player.State()
		syncer.refresh(mediaSessionSnapshot{path: state.Path, playing: state.IsPlaying, position: state.PositionMs, duration: state.DurationMs})
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
		case button, ok := <-syncer.buttons():
			if !ok {
				syncer.close()
				continue
			}
			path := syncer.last.path
			if path == "" || s.player.State().Path != path {
				refresh()
				continue
			}
			switch button {
			case smtc.ButtonPlay:
				s.player.setPlayingForPath(path, true)
				s.emitPlayback()
			case smtc.ButtonPause:
				s.player.setPlayingForPath(path, false)
				s.emitPlayback()
			case smtc.ButtonNext:
				_ = s.NextTrack()
			case smtc.ButtonPrevious:
				_ = s.PreviousTrack()
			}
			refresh()
		}
	}
}
