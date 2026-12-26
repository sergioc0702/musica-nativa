//go:build !wails && windows

package gioapp

import (
	"context"
	"gioui.org/io/system"
	"musica-nativa/internal/updater"
	"sync"
	"time"
)

// Immutable presentation snapshot; the worker owns the offer and phase under
// one lock. A confirmation is bound to the exact version the user saw.
type nativeUpdateViewState struct {
	Phase, Status, Version string
	Bytes                  int64
	Busy                   bool
	Checked                time.Time
}
type nativeUpdateSession struct {
	sync.Mutex
	phase, status string
	busy          bool
	offer         *updater.Offer
	checked       time.Time
}

var nativeUpdateUI nativeUpdateSession

func (s *nativeUpdateSession) snapshot() nativeUpdateViewState {
	s.Lock()
	defer s.Unlock()
	phase, status := s.phase, s.status
	if phase == "" {
		phase = "idle"
		status = "Comprueba si hay una versión nueva."
	}
	v := nativeUpdateViewState{Phase: phase, Status: status, Busy: s.busy, Checked: s.checked}
	if s.offer != nil {
		v.Version = s.offer.Version
		v.Bytes = s.offer.Exe.Size
	}
	return v
}
func (s *nativeUpdateSession) beginCheck() bool {
	s.Lock()
	defer s.Unlock()
	return s.beginCheckLocked()
}

// Only the official installed copy checks at startup. A manual check that
// already completed wins over an automatic check arriving late.
func (s *nativeUpdateSession) beginStartupCheck(installed bool) bool {
	s.Lock()
	defer s.Unlock()
	if !installed || !s.checked.IsZero() {
		return false
	}
	return s.beginCheckLocked()
}

func (s *nativeUpdateSession) beginCheckLocked() bool {
	if s.busy {
		return false
	}
	s.busy = true
	s.offer = nil
	s.phase = "checking"
	s.status = "Consultando versiones oficiales de Gio..."
	return true
}
func (s *nativeUpdateSession) finishCheck(o *updater.Offer, e error) {
	s.Lock()
	defer s.Unlock()
	s.busy = false
	s.checked = time.Now()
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
func (s *nativeUpdateSession) beginApply(version string) (updater.Offer, bool) {
	s.Lock()
	defer s.Unlock()
	if s.busy || s.offer == nil || version == "" || s.offer.Version != version {
		return updater.Offer{}, false
	}
	o := *s.offer
	s.busy = true
	s.phase = "downloading"
	s.status = "Descargando y verificando la actualización..."
	return o, true
}
func (s *nativeUpdateSession) finishApply(e error) {
	s.Lock()
	defer s.Unlock()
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
func (u *ui) checkNativeUpdates() {
	u.updateConfirmVersion = ""
	if !nativeUpdateUI.beginCheck() {
		return
	}
	go u.runNativeUpdateCheck()
}

// Triggered once after the first healthy frame, never by a polling timer.
// The executable/marker checks and network request are off the UI thread.
func (u *ui) checkNativeUpdatesAtStartup() {
	go func() {
		_, err := updater.InstalledExecutable()
		if !nativeUpdateUI.beginStartupCheck(err == nil) {
			return
		}
		u.Invalidate()
		u.runNativeUpdateCheck()
	}()
}

func (u *ui) runNativeUpdateCheck() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	o, e := updater.Check(ctx, updater.HTTPClient(), appVersion)
	nativeUpdateUI.finishCheck(o, e)
	u.Invalidate()
}

func (u *ui) applyNativeUpdate(version string) {
	o, ok := nativeUpdateUI.beginApply(version)
	if !ok {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		e := updater.StageUpdate(ctx, updater.HTTPClient(), o)
		nativeUpdateUI.finishApply(e)
		u.Invalidate()
		if e == nil {
			u.Perform(system.ActionClose)
		}
	}()
}
