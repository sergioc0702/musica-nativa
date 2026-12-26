package core

import (
	"context"
	"encoding/json"
	"fmt"
	"musica-nativa/internal/core/audio"
)

func (s *LibraryService) SetVolume(value int) PlaybackState {
	s.player.SetVolume(value)
	_ = s.store.SetPreference(context.Background(), "volume", fmt.Sprint(value))
	s.emitPlayback()
	return s.player.State()
}

// SetAudioOptions applies the output mode and output device. A new
// mode and device are opened together; the player explains any fallback in
// the returned state's Error.
func (s *LibraryService) SetAudioOptions(mode, deviceID string) PlaybackState {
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
func (s *LibraryService) SetEqualizer(enabled bool, bands []float64) PlaybackState {
	s.player.SetEqualizer(enabled, bands)
	state := s.player.State()
	s.saveEqualizer(context.Background(), state.EqualizerOn, state.Equalizer)
	s.emitPlayback()
	return state
}

func (s *LibraryService) saveEqualizer(ctx context.Context, enabled bool, bands []float64) {
	_ = s.store.SetPreference(ctx, "equalizerEnabled", fmt.Sprint(enabled))
	if encoded, err := json.Marshal(bands); err == nil {
		_ = s.store.SetPreference(ctx, "equalizerBands", string(encoded))
	}
}

// loadEqualizer restores the equalizer of the last session. Versions up to
// 1.0.2 saved three bands; those become the ten bands with the same curve.
func (s *LibraryService) loadEqualizer(ctx context.Context) {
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
