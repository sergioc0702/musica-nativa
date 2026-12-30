package playback

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func (s *Player) emitPlayback() {
	if s.events != nil {
		s.events.PlaybackChanged()
	}
}

func (s *Player) playbackEvents(ctx context.Context) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	deviceTicker := time.NewTicker(3 * time.Second)
	defer deviceTicker.Stop()
	lastDeviceSignature := audioDeviceSignature(s.player.Devices())
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if s.player.TakeEnded() {
				if err := s.stepQueue(1, true); err != nil {
					s.emitPlayback()
				}
			}
			if s.player.State().IsPlaying {
				s.emitPlayback()
			} else {
				s.player.SuspendIdleOutput()
			}
			s.trackListening()
		case <-deviceTicker.C:
			lastDeviceSignature = s.refreshDevices(lastDeviceSignature)
		}
	}
}

// refreshDevices handles unplugging the selected device and recovering a
// temporarily unavailable output, independently of playback progress.
func (s *Player) refreshDevices(lastDeviceSignature string) string {
	devices := s.player.Devices()
	signature := audioDeviceSignature(devices)
	refreshDefault := false
	if signature != lastDeviceSignature {
		if s.events != nil {
			s.events.DevicesChanged()
		}
		state := s.player.State()
		if state.DeviceID != "" {
			found := false
			for _, device := range devices {
				if device.ID == state.DeviceID {
					found = true
					break
				}
			}
			if !found {
				_, _, _ = s.player.SetOutput(state.OutputMode, "")
				_ = s.store.SetPreference(context.Background(), "outputDevice", "")
				s.emitPlayback()
			}
		}
		refreshDefault = state.DeviceID == ""
	}
	state := s.player.State()
	if refreshDefault || !state.OutputReady {
		actualMode, _, err := s.player.SetOutput(state.OutputMode, state.DeviceID)
		if err == nil {
			if actualMode != state.OutputMode {
				_ = s.store.SetPreference(context.Background(), "outputMode", actualMode)
			}
			s.emitPlayback()
		} else if nextState := s.player.State(); nextState.Error != state.Error {
			s.emitPlayback()
		}
	}
	return signature
}

func audioDeviceSignature(devices []AudioDevice) string {
	var builder strings.Builder
	for _, device := range devices {
		fmt.Fprintf(&builder, "%s:%s:%t|", device.ID, device.Name, device.Default)
	}
	return builder.String()
}
