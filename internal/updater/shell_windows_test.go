//go:build !wails && windows

package updater

import (
	"errors"
	"path/filepath"
	"testing"
)

type fakeShellRegistration map[string]string

func (k fakeShellRegistration) GetStringValue(name string) (string, uint32, error) {
	v, ok := k[name]
	if !ok {
		return "", 0, errors.New("missing")
	}
	return v, 1, nil
}
func (k fakeShellRegistration) SetStringValue(name, value string) error { k[name] = value; return nil }

func TestNativeUpdateRefreshesExistingRegistrationOnly(t *testing.T) {
	target := filepath.Join(t.TempDir(), "musica-nativa-gio.exe")
	k := fakeShellRegistration{"DisplayIcon": target, "DisplayVersion": "1.0.6.0", "UninstallString": "keep me"}
	if changed, err := refreshRegistration(k, target, "1.3.0"); err != nil || !changed {
		t.Fatalf("refresh: %v %v", changed, err)
	}
	if k["DisplayVersion"] != "1.3.0.0" || k["DisplayIcon"] != target || k["UninstallString"] != "keep me" {
		t.Fatalf("wrong registration: %v", k)
	}
	foreign := fakeShellRegistration{"DisplayIcon": filepath.Join(t.TempDir(), "other.exe"), "DisplayVersion": "9.9.9.0"}
	if changed, err := refreshRegistration(foreign, target, "1.3.0"); err != nil || changed || foreign["DisplayVersion"] != "9.9.9.0" {
		t.Fatalf("unrelated registration touched: %v %v %v", changed, err, foreign)
	}
}
