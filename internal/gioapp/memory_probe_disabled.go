//go:build !wails && !gio_memprobe

package gioapp

func (*ui) nativeMemoryProbe(string, int) any { return nil }
