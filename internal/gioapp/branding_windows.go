//go:build !wails && windows

package gioapp

import "golang.org/x/sys/windows"

var (
	nativeGetModuleHandle = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
	nativeUser32          = windows.NewLazySystemDLL("user32.dll")
	nativeLoadImage       = nativeUser32.NewProc("LoadImageW")
	nativePostMessage     = nativeUser32.NewProc("PostMessageW")
	nativeSystemMetrics   = nativeUser32.NewProc("GetSystemMetrics")
)

// Load the executable's shared icon resource for the actual Gio HWND, not
// just the Explorer shortcut. Resource ID 3 matches cmd/resourcegen.
// Post rather than SendMessage: the Gio window event thread owns this HWND.
func nativeApplyBrandIcon(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	module, _, _ := nativeGetModuleHandle.Call(0)
	if module == 0 {
		return
	}
	const (
		imageIcon      = 1
		sharedResource = 0x8000
		wmSetIcon      = 0x80
	)
	for _, v := range []struct{ kind, x, y uintptr }{{0, 49, 50}, {1, 11, 12}} {
		width, _, _ := nativeSystemMetrics.Call(v.x)
		height, _, _ := nativeSystemMetrics.Call(v.y)
		hicon, _, _ := nativeLoadImage.Call(module, 3, imageIcon, width, height, sharedResource)
		if hicon != 0 {
			nativePostMessage.Call(hwnd, wmSetIcon, v.kind, hicon)
		}
	}
}
