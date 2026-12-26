//go:build !wails && windows

package updater

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"musica-nativa/internal/core"
)

const nativeUninstallKey = "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\MusicaNativaGio"

type shellRegistration interface {
	GetStringValue(string) (string, uint32, error)
	SetStringValue(string, string) error
}

// Only update an existing registration belonging to this exact installation.
// An unrelated app, portable copy, or missing registration is never modified.
func refreshRegistration(k shellRegistration, target, version string) (bool, error) {
	icon, _, err := k.GetStringValue("DisplayIcon")
	if err != nil {
		return false, err
	}
	icon = strings.Trim(strings.TrimSuffix(strings.TrimSpace(icon), ",0"), "\"")
	if !filepath.IsAbs(icon) || !strings.EqualFold(filepath.Clean(icon), filepath.Clean(target)) {
		return false, nil
	}
	_, err = nativeVersion(version)
	if err != nil {
		return false, err
	}
	if err = k.SetStringValue("DisplayVersion", strings.TrimPrefix(version, "v")+".0"); err != nil {
		return false, err
	}
	return true, nil
}

var (
	shell32          = windows.NewLazySystemDLL("shell32.dll")
	shellNotify      = shell32.NewProc("SHChangeNotify")
	shellGetFileInfo = shell32.NewProc("SHGetFileInfoW")
	shellUpdateImage = shell32.NewProc("SHUpdateImageW")
	shellCOM         = windows.NewLazySystemDLL("ole32.dll")
	shellCOMInit     = shellCOM.NewProc("CoInitializeEx")
	shellCOMDone     = shellCOM.NewProc("CoUninitialize")
)

type shellFileInfo struct {
	Icon        uintptr
	IconIndex   int32
	Attributes  uint32
	DisplayName [260]uint16
	TypeName    [80]uint16
}

// Refresh only the replaced executable's image-list entry; no global cache
// deletion, Explorer restart, or alteration of a pinned shortcut is needed.
func refreshExecutableIcon(target string) {
	path, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := shellCOMInit.Call(0, 2) // COINIT_APARTMENTTHREADED
	if hr == 0 || hr == 1 {
		defer shellCOMDone.Call()
		var info shellFileInfo
		const sysIconIndex = 0x4000
		got, _, _ := shellGetFileInfo.Call(uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), sysIconIndex)
		if got != 0 && info.IconIndex >= 0 && shellUpdateImage.Find() == nil {
			shellUpdateImage.Call(uintptr(unsafe.Pointer(path)), 0, 0, uintptr(info.IconIndex))
		}
	}
	notifyShellItem(target)
	if config, err := os.UserConfigDir(); err == nil {
		shortcut := filepath.Join(config, "Microsoft", "Windows", "Start Menu", "Programs", "Musica Nativa Gio", "Musica Nativa Gio.lnk")
		if info, err := os.Lstat(shortcut); err == nil && info.Mode().IsRegular() {
			notifyShellItem(shortcut)
		}
	}
}

func notifyShellItem(path string) {
	utf16, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	const updateItem = 0x2000
	const pathW = 0x0005
	const flushNoWait = 0x2000
	shellNotify.Call(updateItem, pathW|flushNoWait, uintptr(unsafe.Pointer(utf16)), 0)
}

// Called once after an installed update confirms its healthy first frame.
// Shell and registry errors cannot invalidate an otherwise successful update.
func refreshNativeShell(target string) {
	k, err := registry.OpenKey(registry.CURRENT_USER, nativeUninstallKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err == nil {
		if _, err = refreshRegistration(k, target, core.NativeVersion()); err != nil {
			log.Printf("native registration refresh: %v", err)
		}
		_ = k.Close()
	} else if !errors.Is(err, registry.ErrNotExist) {
		log.Printf("native registration refresh: %v", err)
	}
	refreshExecutableIcon(target)
}
