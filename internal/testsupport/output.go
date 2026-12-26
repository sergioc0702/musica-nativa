package testsupport

import (
	"errors"
	"sync"
)

type fakeDevice struct{}

func (fakeDevice) Uninit() {}

// FakeOutputs stands in for WASAPI: it records each mode@device Opened and
// fails the combinations listed in Failing.
type FakeOutputs struct {
	mu      sync.Mutex
	Opened  []string
	Failing map[string]bool
}

func (f *FakeOutputs) Open(mode, deviceID string) (interface{ Uninit() }, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := mode + "@" + deviceID
	f.Opened = append(f.Opened, key)
	if f.Failing[key] {
		return nil, errors.New("dispositivo no disponible")
	}
	return fakeDevice{}, nil
}
