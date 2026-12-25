//go:build gio

package gioapp

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Copy a consistent SQLite snapshot, never sharing a live database between
// the web and native editions. The destination must not exist, including
// when another process creates it during the copy.
func copyNativeProfile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("perfil original: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("perfil original no es un archivo")
	}
	if _, err = os.Lstat(dst); err == nil {
		return fmt.Errorf("el perfil nativo ya existe; no se reemplazó")
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".profile-import-*.db")
	if err != nil {
		return err
	}
	out := tmp.Name()
	defer os.Remove(out)
	if err = tmp.Close(); err != nil {
		return err
	}
	abs, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	path := filepath.ToSlash(abs)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}).String()
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err = db.ExecContext(ctx, "VACUUM INTO ?", out); err != nil {
		return fmt.Errorf("no se pudo copiar el perfil: %w", err)
	}
	// Publish atomically on the same volume; Link fails if dst already exists.
	if err = os.Link(out, dst); err != nil {
		return fmt.Errorf("no se pudo activar la copia: %w", err)
	}
	return nil
}
