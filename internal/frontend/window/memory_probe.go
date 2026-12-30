//go:build gio_memprobe

package window

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"

	"musica-nativa/internal/frontend/ui"
)

// Only compiled into diagnostic builds. No periodic sampling or forced GC in
// production; a heap capture is explicit and excluded from ordinary measurements.
func nativeMemoryProbe(u *ui.State, cmd string, frames int) any {
	if cmd != "memory" && cmd != "heap" {
		return nil
	}
	if cmd == "heap" {
		runtime.GC()
		if dst := os.Getenv("MN_GIO_HEAP_DIR"); dst != "" {
			f, err := os.Create(filepath.Join(dst, fmt.Sprintf("heap-%d.pprof", frames)))
			if err == nil {
				_ = pprof.WriteHeapProfile(f)
				_ = f.Close()
			}
		}
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var coverBytes int
	for _, im := range u.Cache {
		sz := im.Size()
		coverBytes += sz.X * sz.Y * 4
	}
	return map[string]any{"heapAlloc": m.HeapAlloc, "heapInuse": m.HeapInuse, "heapSys": m.HeapSys, "heapReleased": m.HeapReleased, "sys": m.Sys, "numGC": m.NumGC, "cacheBytes": coverBytes, "cacheEntries": len(u.Cache), "pending": len(u.Pending)}
}
