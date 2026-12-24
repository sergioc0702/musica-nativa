//go:build gio && windows

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"gioui.org/io/system"
	"golang.org/x/sys/windows"
)

const nativeUpdatePrefix = ".native-update-"
const nativeUpdateCandidate = "candidate.exe"
const nativeUpdateHelper = "helper.exe"
const nativeBackupExe = "previous.exe"
const nativeReadyFile = "ready"
const nativeUpdateLock = ".native-update.lock"

var nativeRollbackBlocked = errors.New("otra instancia utiliza el perfil; no se reemplazara su ejecutable ni datos")

func nativeLockProfileAt(dir string) (windows.Handle, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return windows.InvalidHandle, e
	}
	path := filepath.Join(dir, "profile.lock")
	if info, e := os.Lstat(path); e == nil && !info.Mode().IsRegular() {
		return windows.InvalidHandle, errors.New("bloqueo de perfil no regular")
	} else if e != nil && !os.IsNotExist(e) {
		return windows.InvalidHandle, e
	}
	name, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return windows.InvalidHandle, e
	}
	h, e := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if e != nil {
		return windows.InvalidHandle, fmt.Errorf("el perfil Gio ya esta en uso o no se puede bloquear: %w", e)
	}
	return h, nil
}
func nativeLockProfile() (windows.Handle, error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return windows.InvalidHandle, e
	}
	return nativeLockProfileAt(filepath.Join(dir, "MusicaNativaGio"))
}
func nativeUnlockProfile(h windows.Handle) {
	if h != windows.InvalidHandle {
		_ = windows.CloseHandle(h)
	}
}
func nativeProfileLockedMessage(e error) {
	title, _ := windows.UTF16PtrFromString("Musica Nativa Gio")
	msg, _ := windows.UTF16PtrFromString(e.Error())
	_, _ = windows.MessageBox(0, msg, title, windows.MB_OK|windows.MB_ICONINFORMATION)
}

var nativeUpdateUI struct {
	sync.Mutex
	busy   bool
	status string
	offer  *nativeOffer
}

func nativeUpdateStatus() string {
	nativeUpdateUI.Lock()
	defer nativeUpdateUI.Unlock()
	if nativeUpdateUI.status == "" {
		return "Buscar actualizaciones Gio"
	}
	return nativeUpdateUI.status
}
func nativeUpdateAvailable() bool {
	nativeUpdateUI.Lock()
	defer nativeUpdateUI.Unlock()
	return nativeUpdateUI.offer != nil && !nativeUpdateUI.busy
}
func (u *ui) checkNativeUpdates() {
	nativeUpdateUI.Lock()
	if nativeUpdateUI.busy {
		nativeUpdateUI.Unlock()
		return
	}
	nativeUpdateUI.busy = true
	nativeUpdateUI.offer = nil
	nativeUpdateUI.status = "Buscando actualizacion nativa..."
	nativeUpdateUI.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		o, e := nativeCheck(ctx, nativeHTTPClient(), appVersion)
		nativeUpdateUI.Lock()
		nativeUpdateUI.busy = false
		switch {
		case e != nil:
			nativeUpdateUI.status = "Error: " + e.Error()
		case o == nil:
			nativeUpdateUI.status = "No hay un release Gio posterior"
		default:
			nativeUpdateUI.offer = o
			nativeUpdateUI.status = "Gio " + o.Version + " disponible"
		}
		nativeUpdateUI.Unlock()
		u.Invalidate()
	}()
}
func (u *ui) applyNativeUpdate() {
	nativeUpdateUI.Lock()
	if nativeUpdateUI.busy || nativeUpdateUI.offer == nil {
		nativeUpdateUI.Unlock()
		return
	}
	o := *nativeUpdateUI.offer
	nativeUpdateUI.busy = true
	nativeUpdateUI.status = "Descargando y verificando..."
	nativeUpdateUI.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		e := nativeStageUpdate(ctx, nativeHTTPClient(), o)
		nativeUpdateUI.Lock()
		nativeUpdateUI.busy = false
		if e != nil {
			nativeUpdateUI.status = "Error: " + e.Error()
		} else {
			nativeUpdateUI.status = "Actualizacion verificada; reiniciando"
			nativeUpdateUI.offer = nil
		}
		nativeUpdateUI.Unlock()
		u.Invalidate()
		if e == nil {
			u.Perform(system.ActionClose)
		}
	}()
}
func nativeCopyFile(src, dst string) error {
	if e := nativeRegular(src); e != nil {
		return e
	}
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	out, e := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if e != nil {
		return e
	}
	ok := false
	defer func() {
		out.Close()
		if !ok {
			os.Remove(dst)
		}
	}()
	n, e := io.Copy(out, io.LimitReader(f, nativeMaximumBytes+1))
	if e != nil {
		return e
	}
	if n <= 0 || n > nativeMaximumBytes {
		return errors.New("tamano de ejecutable invalido")
	}
	if e = out.Sync(); e != nil {
		return e
	}
	if e = out.Close(); e != nil {
		return e
	}
	ok = true
	return nil
}
func nativeStageUpdate(ctx context.Context, c *http.Client, o nativeOffer) error {
	target, e := nativeInstalledExecutable()
	if e != nil {
		return e
	}
	stage, e := os.MkdirTemp(filepath.Dir(target), nativeUpdatePrefix)
	if e != nil {
		return e
	}
	// The unique stage has only files created by this request. Never remove arbitrary paths.
	keep := false
	lockOwned := false
	lockPath := filepath.Join(filepath.Dir(target), nativeUpdateLock)
	defer func() {
		if !keep {
			if lockOwned {
				os.Remove(lockPath)
			}
			os.Remove(filepath.Join(stage, nativeUpdateCandidate))
			os.Remove(filepath.Join(stage, nativeUpdateHelper))
			os.Remove(stage)
		}
	}()
	lock, e := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return fmt.Errorf("ya hay una actualizacion o recuperacion pendiente: %w", e)
	}
	lockOwned = true
	_, e = lock.WriteString(filepath.Base(stage))
	closeErr := lock.Close()
	if e != nil || closeErr != nil {
		return errors.Join(e, closeErr)
	}
	sha, e := nativeDownload(ctx, c, o, filepath.Join(stage, nativeUpdateCandidate))
	if e != nil {
		return e
	}
	if e = nativePE(filepath.Join(stage, nativeUpdateCandidate)); e != nil {
		return e
	}
	helper := filepath.Join(stage, nativeUpdateHelper)
	if e = nativeCopyFile(target, helper); e != nil {
		return e
	}
	cmd := exec.Command(helper, "--native-update-helper", strconv.Itoa(os.Getpid()), sha)
	cmd.Dir = stage
	if e = cmd.Start(); e != nil {
		return e
	}
	_ = cmd.Process.Release()
	keep = true
	return nil
}
func nativeStagePath(root, name string) (string, error) {
	if !strings.HasPrefix(name, nativeUpdatePrefix) || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") {
		return "", errors.New("ruta temporal de actualizacion invalida")
	}
	stage := filepath.Join(root, name)
	r, e := filepath.EvalSymlinks(stage)
	if e != nil {
		return "", e
	}
	if !strings.EqualFold(filepath.Clean(r), filepath.Clean(stage)) {
		return "", errors.New("ruta temporal enlazada")
	}
	return stage, nil
}
func nativeWaitParent(pid int) error {
	if pid <= 0 {
		return errors.New("PID padre invalido")
	}
	h, e := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if e != nil {
		if errors.Is(e, windows.ERROR_INVALID_PARAMETER) {
			return nil
		}
		return e
	}
	defer windows.CloseHandle(h)
	r, e := windows.WaitForSingleObject(h, 45000)
	if e != nil {
		return e
	}
	if r != windows.WAIT_OBJECT_0 {
		return errors.New("la aplicacion no cerro; actualizacion cancelada")
	}
	return nil
}

// nativeSwap retains the previous executable until the replacement confirms health.
// A failed rename or startup must restore it. The caller owns the unique backup path.
func nativeSwap(target, candidate, backup string, launch func() error, restartPrevious func() error) error {
	if _, e := os.Lstat(backup); !os.IsNotExist(e) {
		return errors.New("respaldo ya existe o no se pudo verificar")
	}
	if e := os.Rename(target, backup); e != nil {
		return errors.Join(e, restartPrevious())
	}
	if e := os.Rename(candidate, target); e != nil {
		if restore := os.Rename(backup, target); restore != nil {
			return errors.Join(e, fmt.Errorf("restauracion pendiente: %w", restore))
		}
		return errors.Join(e, restartPrevious())
	}
	if e := launch(); e != nil {
		if errors.Is(e, nativeRollbackBlocked) {
			return e
		}
		// Preserve the failed replacement for diagnostics and restore the old one.
		if move := os.Rename(target, candidate); move != nil {
			return errors.Join(e, fmt.Errorf("restauracion pendiente: %w", move))
		}
		if restore := os.Rename(backup, target); restore != nil {
			return errors.Join(e, fmt.Errorf("restauracion pendiente: %w", restore))
		}
		return errors.Join(e, restartPrevious())
	}
	// Keep the previous executable for manual recovery. No automatic removal of user files.
	return nil
}
func nativeRunHelper(args []string) (handled bool) {
	if len(args) == 0 || args[0] != "--native-update-helper" {
		return false
	}
	root, e := nativeInstallRoot()
	if e != nil || len(args) != 3 {
		return true
	}
	self, e := os.Executable()
	if e != nil || !strings.EqualFold(filepath.Base(self), nativeUpdateHelper) {
		return true
	}
	stage, e := nativeStagePath(root, filepath.Base(filepath.Dir(self)))
	if e != nil || !strings.EqualFold(filepath.Dir(self), stage) {
		return true
	}
	lockPath := filepath.Join(root, nativeUpdateLock)
	if e = nativeRegular(lockPath); e != nil {
		return true
	}
	lockData, e := os.ReadFile(lockPath)
	if e != nil || string(lockData) != filepath.Base(stage) {
		return true
	}
	defer os.Remove(lockPath)
	fail := func(e error) {
		if e != nil {
			_ = os.WriteFile(filepath.Join(stage, "update-error.txt"), []byte(e.Error()), 0600)
		}
	}
	pid, e := strconv.Atoi(args[1])
	if e != nil {
		fail(e)
		return true
	}
	candidate, target, backup := filepath.Join(stage, nativeUpdateCandidate), filepath.Join(root, nativeExecutable), filepath.Join(stage, nativeBackupExe)
	if e = nativeRegular(target); e != nil {
		fail(e)
		return true
	}
	if e = nativeRegular(candidate); e != nil {
		fail(e)
		return true
	}
	hash, e := nativeFileHash(candidate)
	if e != nil || hash != args[2] {
		fail(errors.New("SHA-256 de candidato cambiado"))
		return true
	}
	if e = nativePE(candidate); e != nil {
		fail(e)
		return true
	}
	if e = nativeWaitParent(pid); e != nil {
		fail(e)
		return true
	}
	profileLock, e := nativeLockProfile()
	if e != nil {
		fail(e)
		return true
	}
	releaseProfile := func() { nativeUnlockProfile(profileLock); profileLock = windows.InvalidHandle }
	defer releaseProfile()
	restart := func() error {
		releaseProfile()
		cmd := exec.Command(target)
		cmd.Dir = root
		if e := cmd.Start(); e != nil {
			return e
		}
		return cmd.Process.Release()
	}
	restartFail := func(e error) { fail(errors.Join(e, restart())) }
	// Preserve a consistent independent native profile snapshot before launching updated code.
	config, e := os.UserConfigDir()
	if e != nil {
		restartFail(e)
		return true
	}
	profile := filepath.Join(config, "MusicaNativaGio", "library.db")
	if _, e = os.Stat(profile); e == nil {
		if e = copyNativeProfile(profile, filepath.Join(stage, "library-before-update.db")); e != nil {
			restartFail(e)
			return true
		}
	} else if !os.IsNotExist(e) {
		restartFail(e)
		return true
	}
	ready := filepath.Join(stage, nativeReadyFile)
	launch := func() error {
		releaseProfile()
		rollbackGuard := func(e error) error {
			var lockErr error
			profileLock, lockErr = nativeLockProfile()
			if lockErr != nil {
				return errors.Join(e, nativeRollbackBlocked, lockErr)
			}
			return e
		}
		child := exec.Command(target, "--native-update-health", filepath.Base(stage))
		child.Dir = root
		if e := child.Start(); e != nil {
			return rollbackGuard(e)
		}
		done := make(chan error, 1)
		go func() { done <- child.Wait() }()
		deadline := time.NewTimer(35 * time.Second)
		defer deadline.Stop()
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case e := <-done:
				return rollbackGuard(fmt.Errorf("el candidato termino antes de verificar el arranque: %v", e))
			case <-deadline.C:
				_ = child.Process.Kill()
				<-done
				return rollbackGuard(errors.New("el candidato no confirmo el arranque"))
			case <-tick.C:
				if b, e := os.ReadFile(ready); e == nil && string(b) == "ready\n" {
					return nil
				}
			}
		}
	}
	fail(nativeSwap(target, candidate, backup, launch, restart))
	return true
}

// Called only after the first frame with an AppState, not just after process creation.
func nativeReportHealth(args []string) {
	if len(args) != 2 || args[0] != "--native-update-health" {
		return
	}
	target, e := nativeInstalledExecutable()
	if e != nil {
		return
	}
	stage, e := nativeStagePath(filepath.Dir(target), args[1])
	if e != nil {
		return
	}
	f, e := os.OpenFile(filepath.Join(stage, nativeReadyFile), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return
	}
	_, _ = f.WriteString("ready\n")
	_ = f.Close()
}
