package playback

import (
	"log"

	"github.com/xiaowumin-mark/smtc-suite-go/pkg/smtc"
)

// A snapshot contains no audio data. Only changes in playback state reach SMTC.
type mediaSessionSnapshot struct {
	path               string
	playing            bool
	position, duration int64
}

type mediaSessionDriver interface {
	update(mediaSessionSnapshot) error
	buttons() <-chan smtc.Button
	close()
}

// Owned exclusively by the media session worker. A new track gets a new session
// so a track without artwork cannot accidentally retain the previous cover.
type mediaSessionSync struct {
	open   func(mediaSessionSnapshot) (mediaSessionDriver, error)
	driver mediaSessionDriver
	last   mediaSessionSnapshot
}

func (s *mediaSessionSync) close() {
	if s.driver != nil {
		s.driver.close()
		s.driver = nil
	}
}

func (s *mediaSessionSync) refresh(next mediaSessionSnapshot) {
	if next.path != s.last.path {
		s.close()
		s.last = next
		if next.path == "" {
			return
		}
		driver, err := s.open(next)
		if err != nil {
			log.Printf("Windows media session unavailable: %v", err)
			return
		}
		s.driver = driver
		return
	}
	if s.driver == nil || s.last == next {
		return
	}
	s.last = next
	if err := s.driver.update(next); err != nil {
		log.Printf("Windows media session update failed: %v", err)
		s.close()
	}
}

func (s *mediaSessionSync) buttons() <-chan smtc.Button {
	if s.driver == nil {
		return nil
	}
	return s.driver.buttons()
}
