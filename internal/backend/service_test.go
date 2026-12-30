package backend

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"musica-nativa/internal/backend/audio"
	"musica-nativa/internal/backend/internal/testkit"
	"musica-nativa/internal/testsupport"
)

func TestShutdownStopsAudioPolling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		outputs := &testsupport.FakeOutputs{}
		service := NewLibraryService(testkit.OpenStore(t), audio.NewWithOutput(outputs.Open))
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if err := service.Start(ctx, nil); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if err := service.Close(); err != nil {
			t.Fatal(err)
		}
		// Advance past the device poll while the caller's context is still live.
		time.Sleep(4 * time.Second)
		synctest.Wait()
		if len(outputs.Opened) != 0 {
			t.Fatalf("audio reopened after shutdown: %v", outputs.Opened)
		}
	})
}
