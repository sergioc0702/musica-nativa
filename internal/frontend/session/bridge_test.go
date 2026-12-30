package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"gioui.org/app"

	"musica-nativa/internal/contract"
	"musica-nativa/internal/domain/library"
)

// These tests exercise the real command loop without starting a device, SQLite or a window.
type sessionProbe struct {
	contract.Session
	ctx        context.Context
	events     contract.Events
	startError error
	closed     bool
	cancelled  bool
	calls      int
}

func (p *sessionProbe) Start(ctx context.Context, events contract.Events) error {
	p.ctx, p.events = ctx, events
	return p.startError
}

func (p *sessionProbe) ListeningHistory() (library.ListeningHistory, error) {
	return library.ListeningHistory{Recent: []string{"first"}}, nil
}

func (p *sessionProbe) AppState() (contract.AppState, error) {
	p.calls++
	return contract.AppState{Scanning: p.calls == 1}, nil
}

func (p *sessionProbe) Close() error {
	p.closed = true
	p.cancelled = p.ctx.Err() != nil
	return nil
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the session")
	}
	var zero T
	return zero
}

func TestBridgePassesCommandsAndEventsThroughContract(t *testing.T) {
	b := New(new(app.Window))
	service := new(sessionProbe)
	go b.Run(func() (contract.Session, error) { return service, nil })
	t.Cleanup(func() {
		close(b.Stop)
		receive(t, b.Done)
		if !service.cancelled || !service.closed {
			t.Error("session must be cancelled before close")
		}
	})
	if !receive(t, b.States).Scanning || receive(t, b.HistoryUpdates).Recent[0] != "first" {
		t.Fatal("missing initial snapshots")
	}
	service.events.ScanChanged(contract.ScanProgress{Phase: "scanning", Discovered: 2})
	service.events.ScanChanged(contract.ScanProgress{Phase: "done", Discovered: 3})
	if receive(t, b.States).Scanning || receive(t, b.ScanUpdates).Discovered != 3 {
		t.Fatal("stale scan state")
	}
	failure := errors.New("command failed")
	if !b.TrySend(func(s contract.Service) error {
		if s != service {
			return errors.New("unexpected session")
		}
		return failure
	}) {
		t.Fatal("bridge rejected a command with space in the queue")
	}
	if err := receive(t, b.Errors); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	service.events.DevicesChanged()
	receive(t, b.States)
	if service.calls != 3 {
		t.Fatalf("catalog reads: %d", service.calls)
	}
}

func TestBridgeReleasesSessionOnStartError(t *testing.T) {
	fault := errors.New("startup failed")
	service := &sessionProbe{startError: fault}
	b := New(new(app.Window))
	go b.Run(func() (contract.Session, error) { return service, nil })
	receive(t, b.Done)
	if err := receive(t, b.Errors); !errors.Is(err, fault) || !service.closed || !service.cancelled || service.calls != 0 {
		t.Fatalf("err=%v session=%+v", err, service)
	}
}
