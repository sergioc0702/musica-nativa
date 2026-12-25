//go:build gio && windows

package gioapp

import (
	"gioui.org/app"
	"golang.org/x/sys/windows"
	"unsafe"
)

const (
	dwmUseImmersiveDarkMode = 20
	dwmCaptionColor         = 35
	dwmTextColor            = 36
)

var nativeDwmSetAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

func (c *nativeWindowChrome) view(e app.ViewEvent, theme Theme) {
	if win, ok := e.(app.Win32ViewEvent); ok {
		if win.HWND != c.hwnd {
			c.appliedHWND = 0
			nativeApplyBrandIcon(win.HWND)
		}
		c.hwnd = win.HWND
		c.sync(theme)
	}
}

func (c *nativeWindowChrome) sync(theme Theme) {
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
