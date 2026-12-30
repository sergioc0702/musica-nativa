// Package playback coordinates the audio device, play queue and listening history.
package playback

import (
	"context"
	"sync"
	"time"

	"musica-nativa/internal/backend/audio"
	"musica-nativa/internal/backend/queue"
	"musica-nativa/internal/backend/storage"
	"musica-nativa/internal/contract"
	"musica-nativa/internal/domain/library"
)

type (
	AudioDevice      = audio.AudioDevice
	PlaybackState    = audio.PlaybackState
	ListeningHistory = library.ListeningHistory
	ResumePoint      = library.ResumePoint
	TrackPlays       = library.TrackPlays
)

// Player owns playback commands, queue synchronization and listening history.
type Player struct {
	store                   *storage.Store
	player                  *audio.AudioPlayer
	events                  contract.Events
	mu                      sync.Mutex
	queue                   *queue.Queue
	plays                   playCounter
	resumeSaved             time.Time
	stopEvents              context.CancelFunc
	playbackDone, mediaDone chan struct{}
}

func New(store *storage.Store, player *audio.AudioPlayer) *Player {
	return &Player{store: store, player: player, queue: queue.New()}
}

func (s *Player) Start(ctx context.Context, events contract.Events) {
	s.events = events
	s.loadAudioPreferences(ctx)
	s.loadPlayMode(ctx)
	eventsCtx, cancel := context.WithCancel(ctx)
	s.stopEvents = cancel
	s.playbackDone = make(chan struct{})
	go func() {
		defer close(s.playbackDone)
		s.playbackEvents(eventsCtx)
	}()
	if s.events != nil {
		s.mediaDone = make(chan struct{})
		go s.runMediaSession(eventsCtx)
	}

}

func (s *Player) Stop() {
	if s.stopEvents != nil {
		s.stopEvents()
		<-s.playbackDone
		if s.mediaDone != nil {
			<-s.mediaDone
		}
	}

}

func (s *Player) Retain(visible map[string]bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue.Retain(visible)
}
