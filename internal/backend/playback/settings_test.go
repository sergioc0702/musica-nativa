package playback

import (
	"context"
	"encoding/json"
	"testing"

	"musica-nativa/internal/backend/internal/testkit"
)

func slicesEqual(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEqualizerSettingsAreRemembered(t *testing.T) {
	store := testkit.OpenStore(t)
	service := New(store, newTestPlayer(&fakeOutputs{}))
	bands := []float64{1, 2, 3, 4, 5, -6, -5, -4, -3, -2.5}
	service.SetEqualizer(true, bands)

	reopened := New(store, newTestPlayer(&fakeOutputs{}))
	reopened.loadEqualizer(context.Background())

	if state := reopened.player.State(); !state.EqualizerOn || !slicesEqual(state.Equalizer, bands) {
		t.Fatalf("after reopening: on=%v bands=%v; want on with %v", state.EqualizerOn, state.Equalizer, bands)
	}
}

func TestThreeBandSettingsMoveToTenBandsOnStartup(t *testing.T) {
	store := testkit.OpenStore(t)
	ctx := context.Background()
	if err := store.SetPreference(ctx, "equalizerEnabled", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetPreference(ctx, "equalizerBands", "[6,0,0]"); err != nil {
		t.Fatal(err)
	}
	service := New(store, newTestPlayer(&fakeOutputs{}))

	service.loadEqualizer(ctx)

	state := service.player.State()
	if !state.EqualizerOn || len(state.Equalizer) != 10 || state.Equalizer[1] < 4 || state.Equalizer[0] > 6 {
		t.Fatalf("equalizer after upgrade: on=%v %v; want the old bass boost spread over the ten bands", state.EqualizerOn, state.Equalizer)
	}
	raw, _ := store.Preference(ctx, "equalizerBands", "")
	var saved []float64
	if err := json.Unmarshal([]byte(raw), &saved); err != nil || !slicesEqual(saved, state.Equalizer) {
		t.Fatalf("saved bands = %s; want the ten converted bands %v", raw, state.Equalizer)
	}
}

func TestSetAudioOptionsChangesDeviceAndModeTogether(t *testing.T) {
	store := testkit.OpenStore(t)
	outputs := &fakeOutputs{}
	player := newTestPlayer(outputs)
	if _, _, err := player.SetOutput("shared", ""); err != nil {
		t.Fatal(err)
	}
	service := New(store, player)

	state := service.SetAudioOptions("exclusive", "usb-dac")
	if state.OutputMode != "exclusive" || state.DeviceID != "usb-dac" || !state.OutputReady {
		t.Fatalf("output = %s on %q (ready %v); want exclusive on usb-dac", state.OutputMode, state.DeviceID, state.OutputReady)
	}
	ctx := context.Background()
	mode, _ := store.Preference(ctx, "outputMode", "")
	device, _ := store.Preference(ctx, "outputDevice", "")
	if mode != "exclusive" || device != "usb-dac" {
		t.Fatalf("saved output = %s on %q; want exclusive on usb-dac", mode, device)
	}
}
