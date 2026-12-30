//go:build windows

package platform

import (
	"unsafe"

	"gioui.org/app"
	"golang.org/x/sys/windows"

	"musica-nativa/internal/domain/themes"
)

const (
	dwmUseImmersiveDarkMode = 20
	dwmCaptionColor         = 35
	dwmTextColor            = 36
)

var nativeDwmSetAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

// Respect Windows' animation preference without polling it during playback.
func SystemReducedMotion() bool {
	proc := windows.NewLazySystemDLL("user32.dll").NewProc("SystemParametersInfoW")
	var enabled uint32
	ok, _, _ := proc.Call(0x1042, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	return ok != 0 && enabled == 0
}

func (c *WindowChrome) View(e app.ViewEvent, theme themes.Theme) {
	if win, ok := e.(app.Win32ViewEvent); ok {
		if win.HWND != c.hwnd {
			c.appliedHWND = 0
			nativeApplyBrandIcon(win.HWND)
		}
		c.hwnd = win.HWND
		c.Sync(theme)
	}
}

func (c *WindowChrome) Sync(theme themes.Theme) {
	c.update(nativeCaptionForTheme(theme), nativeApplyCaption)
}

func nativeApplyCaption(hwnd uintptr, p nativeCaptionStyle) {
	if nativeDwmSetAttribute.Find() != nil {
		return
	}
	set := func(attr uintptr, value uint32) {
		// The supported attributes are DWORD/BOOL. Older versions of Windows
		// can reject individual attributes; keep the system frame as fallback.
		nativeDwmSetAttribute.Call(hwnd, attr, uintptr(unsafe.Pointer(&value)), 4)
	}
	var dark uint32
	if p.dark {
		dark = 1
	}
	set(dwmUseImmersiveDarkMode, dark)
	set(dwmCaptionColor, p.background)
	set(dwmTextColor, p.text)
}
