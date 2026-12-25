//go:build gio && !gio_memprobe

package gioapp

func (*ui) nativeMemoryProbe(string, int) any { return nil }
