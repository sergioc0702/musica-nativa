package playback

import (
	"context"
	"encoding/json"
	"fmt"

	"musica-nativa/internal/backend/audio"
)

func (s *Player) SetVolume(value int) PlaybackState {
	s.player.SetVolume(value)
	_ = s.store.SetPreference(context.Background(), "volume", fmt.Sprint(value))
	s.emitPlayback()
	return s.player.State()
}

// SetAudioOptions applies the output mode and output device. A new
// mode and device are opened together; the player explains any fallback in
// the returned state's Error.
func (s *Player) SetAudioOptions(mode, deviceID string) PlaybackState {
	before := s.player.State()
	if mode != before.OutputMode || deviceID != before.DeviceID {
		_, _, _ = s.player.SetOutput(mode, deviceID)
	}
	after := s.player.State()
	ctx := context.Background()
	_ = s.store.SetPreference(ctx, "outputMode", after.OutputMode)
	_ = s.store.SetPreference(ctx, "outputDevice", after.DeviceID)
	s.emitPlayback()
	return after
}

// SetEqualizer turns the equalizer on or off and sets its ten bands (dB).
// The interface calls it while a slider moves, and the change is heard at once.
func (s *Player) SetEqualizer(enabled bool, bands []float64) PlaybackState {
	s.player.SetEqualizer(enabled, bands)
	state := s.player.State()
	s.saveEqualizer(context.Background(), state.EqualizerOn, state.Equalizer)
	s.emitPlayback()
	return state
}

func (s *Player) saveEqualizer(ctx context.Context, enabled bool, bands []float64) {
	_ = s.store.SetPreference(ctx, "equalizerEnabled", fmt.Sprint(enabled))
	if encoded, err := json.Marshal(bands); err == nil {
		_ = s.store.SetPreference(ctx, "equalizerBands", string(encoded))
	}
}

// loadEqualizer restores the equalizer of the last session. Versions up to
// 1.0.2 saved three bands; those become the ten bands with the same curve.
func (s *Player) loadEqualizer(ctx context.Context) {
	raw, _ := s.store.Preference(ctx, "equalizerBands", "[]")
	enabledRaw, _ := s.store.Preference(ctx, "equalizerEnabled", "false")
	var bands []float64
	if json.Unmarshal([]byte(raw), &bands) != nil {
		bands = nil
	}
	upgraded := len(bands) == 3
	if upgraded {
		converted := audio.LegacyEqualizerBands([3]float64{bands[0], bands[1], bands[2]})
		bands = converted[:]
	}
	s.player.SetEqualizer(enabledRaw == "true", bands)
	if upgraded {
		state := s.player.State()
		s.saveEqualizer(ctx, state.EqualizerOn, state.Equalizer)
	}
}

// Playback returns a private slice of gains. Sliders only change one band.
func (s *Player) SetEqualizerBand(index int, gain float64) error {
	state := s.Playback()
	if index < 0 || index >= len(state.Equalizer) {
		return fmt.Errorf("banda de ecualizador no disponible")
	}
	state.Equalizer[index] = gain
	s.SetEqualizer(state.EqualizerOn, state.Equalizer)
	return nil
}

func (s *Player) ToggleEqualizer() {
	state := s.Playback()
	s.SetEqualizer(!state.EqualizerOn, state.Equalizer)
}

func (s *Player) ResetEqualizer() {
	state := s.Playback()
	clear(state.Equalizer)
	s.SetEqualizer(state.EqualizerOn, state.Equalizer)
}

func (s *Player) loadAudioPreferences(ctx context.Context) {
	if volume, err := s.store.Preference(ctx, "volume", "72"); err == nil {
		var value int
		if _, scanErr := fmt.Sscanf(volume, "%d", &value); scanErr == nil {
			s.player.SetVolume(value)
		}
	}
	s.loadEqualizer(ctx)
	mode, _ := s.store.Preference(ctx, "outputMode", "shared")
	deviceID, _ := s.store.Preference(ctx, "outputDevice", "")
	if mode != "shared" || deviceID != "" {
		actualMode, actualDevice, _ := s.player.SetOutput(mode, deviceID)
		if actualMode != mode {
			_ = s.store.SetPreference(ctx, "outputMode", actualMode)
		}
		if actualDevice != deviceID {
			_ = s.store.SetPreference(ctx, "outputDevice", actualDevice)
		}
	}
}
