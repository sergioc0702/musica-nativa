// Package updates tracks the release shown in one window and its confirmation.
package updates

import (
	"sync"
	"time"

	"musica-nativa/internal/contract"
)

// Snapshot is the release information displayed by one window.
type Snapshot struct {
	Phase, Status, Version string
	Bytes                  int64
	Busy                   bool
	Checked                time.Time
}

// Session binds confirmation to the exact version the user saw.
type Session struct {
	mu            sync.Mutex
	phase, status string
	busy          bool
	offer         *contract.Offer
	checked       time.Time
}

func (s *Session) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	phase, status := s.phase, s.status
	if phase == "" {
		phase = "idle"
		status = "Comprueba si hay una versión nueva."
	}
	v := Snapshot{Phase: phase, Status: status, Busy: s.busy, Checked: s.checked}
	if s.offer != nil {
		v.Version = s.offer.Version
		v.Bytes = s.offer.Exe.Size
	}
	return v
}

func (s *Session) BeginCheck() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.beginCheckLocked()
}

// Only the official installed copy checks at startup. A manual check that
// already completed wins over an automatic check arriving late.
func (s *Session) BeginStartupCheck(installed bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !installed || !s.checked.IsZero() {
		return false
	}
	return s.beginCheckLocked()
}

func (s *Session) beginCheckLocked() bool {
	if s.busy {
		return false
	}
	s.busy = true
	s.offer = nil
	s.phase = "checking"
	s.status = "Consultando versiones oficiales de Gio..."
	return true
}

func (s *Session) FinishCheck(o *contract.Offer, e error, checked time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
	s.checked = checked
	s.offer = nil
	switch {
	case e != nil:
		s.phase = "error"
		s.status = "Error: " + e.Error()
	case o == nil:
		s.phase = "current"
		s.status = "No hay una versión estable de Gio posterior."
	default:
		copy := *o
		s.offer = &copy
		s.phase = "available"
		s.status = "Hay una actualización compatible disponible."
	}
}

func (s *Session) BeginApply(version string) (contract.Offer, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy || s.offer == nil || version == "" || s.offer.Version != version {
		return contract.Offer{}, false
	}
	o := *s.offer
	s.busy = true
	s.phase = "downloading"
	s.status = "Descargando y verificando la actualización..."
	return o, true
}

func (s *Session) FinishApply(e error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e != nil {
		s.busy = false
		s.phase = "error"
		s.status = "Error: " + e.Error()
		return
	}
	s.phase = "restarting"
	s.status = "Actualización verificada; reiniciando Gio."
	s.offer = nil
	// Keep the operation locked until the current application closes.
	s.busy = true
}
