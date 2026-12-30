package catalog

import (
	"context"
	"testing"
	"time"
)

func TestScanControllerStopsBeforeReturning(t *testing.T) {
	var controller scanController
	stopped := make(chan struct{})
	run := func(ctx context.Context) bool {
		<-ctx.Done()
		return false
	}
	if !controller.start(run, func() { close(stopped) }) {
		t.Fatal("no inició el escaneo")
	}
	if controller.start(run, nil) {
		t.Fatal("se aceptaron dos escaneos simultáneos")
	}
	controller.stop()
	select {
	case <-stopped:
	default:
		t.Fatal("el cierre terminó sin notificar la cancelación")
	}
	if controller.start(run, nil) {
		t.Fatal("se aceptó un nuevo escaneo después del cierre")
	}
}

func TestScanControllerRestartsAfterCancellationRequest(t *testing.T) {
	var controller scanController
	started := make(chan int, 2)
	releaseSecond := make(chan struct{})
	var runs int
	run := func(ctx context.Context) bool {
		runs++
		started <- runs
		if runs == 1 {
			<-ctx.Done()
			return false
		}
		<-releaseSecond
		return true
	}
	if !controller.start(run, nil) {
		t.Fatal("el primer escaneo no inició")
	}
	if got := <-started; got != 1 {
		t.Fatalf("primera ejecución = %d; se esperaba 1", got)
	}
	controller.requestAgain(true, run, nil)
	select {
	case got := <-started:
		if got != 2 {
			t.Fatalf("segunda ejecución = %d; se esperaba 2", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("el controlador no inició el escaneo solicitado")
	}
	if !controller.isBusy() {
		t.Fatal("el controlador dejó de indicar actividad mientras corría el segundo escaneo")
	}
	close(releaseSecond)
	controller.stop()
	if controller.isBusy() {
		t.Fatal("el controlador siguió indicando actividad después de completar")
	}
}
