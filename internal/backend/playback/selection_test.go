package playback

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"musica-nativa/internal/backend/internal/testkit"
	"musica-nativa/internal/domain/library"
)

func TestPlaySelectionPreservesOccurrenceAndSkipsMissingTracks(t *testing.T) {
	store := testkit.OpenStore(t)
	player := newTestPlayer(&fakeOutputs{})
	t.Cleanup(player.Close)
	if _, _, err := player.SetOutput("shared", ""); err != nil {
		t.Fatal(err)
	}
	service := New(store, player)
	path := filepath.Join(t.TempDir(), "sample.wav")
	if err := writeTestWAV(path, 8000, 8000); err != nil {
		t.Fatal(err)
	}
	a := library.Track{ID: "a", Path: path, Available: true}
	if err := store.UpsertTracks(context.Background(), []library.Track{a}); err != nil {
		t.Fatal(err)
	}
	rows := []library.Track{a, {ID: "missing"}, {ID: "b", Available: true}, a}
	if err := service.PlaySelection(rows, 3); err != nil {
		t.Fatal(err)
	}
	expected := []string{"a", "b", "a"}
	if ids, at := service.QueueSnapshot(); !slices.Equal(ids, expected) || at != 2 {
		t.Fatalf("selected wrong occurrence: %v %v", ids, at)
	}
	for _, index := range []int{-1, 1, 2, len(rows)} {
		if err := service.PlaySelection(rows, index); err == nil {
			t.Fatalf("accepted row %d", index)
		}
		if ids, at := service.QueueSnapshot(); !slices.Equal(ids, expected) || at != 2 {
			t.Fatalf("failed selection changed queue: %v %v", ids, at)
		}
	}
	if err := service.PlayMix(rows[1:2], true); err == nil || service.PlayMode().Shuffle {
		t.Fatal("empty mix changed shuffle mode")
	}
	if err := service.PlayMix([]library.Track{{ID: "missing"}, a}, true); err != nil {
		t.Fatal(err)
	}
	if ids, at := service.QueueSnapshot(); !slices.Equal(ids, []string{"a"}) || at != 0 || !service.PlayMode().Shuffle {
		t.Fatal(ids, at, service.PlayMode())
	}
}

func TestEqualizerActionsPreserveOtherBandsAndMode(t *testing.T) {
	store := testkit.OpenStore(t)
	player := newTestPlayer(&fakeOutputs{})
	t.Cleanup(player.Close)
	s := New(store, player)
	s.SetEqualizer(true, []float64{1, 2, 0, 0, 0, 0, 0, 0, 0, 0})
	if err := s.SetEqualizerBand(3, -1.5); err != nil {
		t.Fatal(err)
	}
	if err := s.SetEqualizerBand(10, 0); err == nil {
		t.Fatal("accepted invalid band")
	}
	s.ToggleEqualizer()
	state := s.Playback()
	if state.EqualizerOn || !slices.Equal(state.Equalizer, []float64{1, 2, 0, -1.5, 0, 0, 0, 0, 0, 0}) {
		t.Fatal(state)
	}
	s.ResetEqualizer()
	if got := s.Playback(); got.EqualizerOn || !slices.Equal(got.Equalizer, make([]float64, 10)) {
		t.Fatal(got)
	}
}
