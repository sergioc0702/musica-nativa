//go:build gio && windows

package gioapp

import (
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const nativeAsset = "musica-nativa-gio-windows-amd64.exe"
const nativeManifest = "SHA256SUMS-GIO"
const nativeExecutable = "musica-nativa-gio.exe"
const nativeInstallMarker = "native-install.marker"
const nativeMarkerContent = "MusicaNativaGio-v1\n"
const nativeMaximumBytes = 150 << 20

var nativeVersionPattern = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func nativeVersion(s string) ([3]uint64, error) {
	var v [3]uint64
	m := nativeVersionPattern.FindStringSubmatch(s)
	if len(m) != 4 {
		return v, fmt.Errorf("version invalida: %s", s)
	}
	for i := range v {
		n, e := strconv.ParseUint(m[i+1], 10, 32)
		if e != nil {
			return v, e
		}
		v[i] = n
	}
	return v, nil
}
func nativeNewer(a, b string) bool {
	x, e := nativeVersion(a)
	y, f := nativeVersion(b)
	if e != nil || f != nil {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

type nativeReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}
type nativeGitHubRelease struct {
	Tag        string               `json:"tag_name"`
	Draft      bool                 `json:"draft"`
	Prerelease bool                 `json:"prerelease"`
	Assets     []nativeReleaseAsset `json:"assets"`
}
type nativeOffer struct {
	Version       string
	Exe, Manifest nativeReleaseAsset
}

func nativeAssetURL(tag, name string) string {
	return "https://github.com/" + updateRepository + "/releases/download/" + tag + "/" + name
}
func nativeFindOffer(releases []nativeGitHubRelease, current string) (*nativeOffer, error) {
	if _, e := nativeVersion(current); e != nil {
		return nil, e
	}
	var best *nativeOffer
	for _, r := range releases {
		if r.Draft || r.Prerelease || !nativeNewer(r.Tag, current) || !strings.HasPrefix(r.Tag, "v") {
			continue
		}
		if best != nil && !nativeNewer(r.Tag, best.Version) {
			continue
		}
		offer := nativeOffer{Version: r.Tag}
		countExe, countManifest := 0, 0
		for _, a := range r.Assets {
			switch a.Name {
			case nativeAsset:
				countExe++
				offer.Exe = a
			case nativeManifest:
				countManifest++
				offer.Manifest = a
			}
		}
		// Releases of the former Wails edition never qualify. A malformed candidate fails closed.
		if countExe == 0 || countManifest == 0 {
			continue
		}
		if countExe != 1 || countManifest != 1 || offer.Exe.URL != nativeAssetURL(r.Tag, nativeAsset) || offer.Manifest.URL != nativeAssetURL(r.Tag, nativeManifest) || offer.Exe.Size <= 0 || offer.Exe.Size > nativeMaximumBytes || offer.Manifest.Size <= 0 || offer.Manifest.Size > 32<<10 {
			return nil, errors.New("activos nativos invalidos en el release")
		}
		best = &offer
	}
	return best, nil
}
func nativeHTTPS(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "api.github.com", "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return true
	}
	return false
}
func nativeHTTPClient() *http.Client {
	return &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !nativeHTTPS(r.URL) {
			return errors.New("redireccion de actualizacion no permitida")
		}
		return nil
	}}
}
func nativeRequest(ctx context.Context, c *http.Client, address string) (*http.Response, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if e != nil {
		return nil, e
	}
	if !nativeHTTPS(req.URL) {
		return nil, errors.New("origen de actualizacion no autorizado")
	}
	req.Header.Set("User-Agent", "Musica-Nativa-Gio")
	resp, e := c.Do(req)
	if e != nil {
		return nil, e
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub devolvio HTTP %d", resp.StatusCode)
	}
	return resp, nil
}
func nativeReadBounded(ctx context.Context, c *http.Client, address string, max int64) ([]byte, error) {
	resp, e := nativeRequest(ctx, c, address)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	b, e := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > max {
		return nil, errors.New("respuesta de actualizacion demasiado grande")
	}
	return b, nil
}
func nativeCheck(ctx context.Context, c *http.Client, current string) (*nativeOffer, error) {
	b, e := nativeReadBounded(ctx, c, "https://api.github.com/repos/"+updateRepository+"/releases?per_page=20", 2<<20)
	if e != nil {
		return nil, e
	}
	var releases []nativeGitHubRelease
	if e = json.Unmarshal(b, &releases); e != nil {
		return nil, e
	}
	return nativeFindOffer(releases, current)
}
func nativeChecksum(manifest []byte) (string, error) {
	hash := ""
	for _, line := range strings.Split(string(manifest), "\n") {
		p := strings.Fields(strings.TrimSpace(line))
		if len(p) == 0 {
			continue
		}
		if len(p) != 2 {
			return "", errors.New("manifiesto SHA-256 invalido")
		}
		name := strings.TrimPrefix(p[1], "*")
		if name != nativeAsset {
			continue
		}
		if hash != "" {
			return "", errors.New("hash nativo duplicado")
		}
		b, e := hex.DecodeString(p[0])
		if e != nil || len(b) != sha256.Size {
			return "", errors.New("SHA-256 invalido")
		}
		hash = strings.ToLower(p[0])
	}
	if hash == "" {
		return "", errors.New("falta SHA-256 del ejecutable Gio")
	}
	return hash, nil
}
func nativeDownload(ctx context.Context, c *http.Client, o nativeOffer, dst string) (string, error) {
	// Revalidate caller-provided offer even when the UI holds a previous check result.
	if found, e := nativeFindOffer([]nativeGitHubRelease{{Tag: o.Version, Assets: []nativeReleaseAsset{o.Exe, o.Manifest}}}, appVersion); e != nil || found == nil {
		if e != nil {
			return "", e
		}
		return "", errors.New("oferta nativa invalida")
	}
	if !nativeNewer(o.Version, appVersion) || o.Exe.URL != nativeAssetURL(o.Version, nativeAsset) || o.Manifest.URL != nativeAssetURL(o.Version, nativeManifest) || o.Exe.Size <= 0 || o.Exe.Size > nativeMaximumBytes || o.Manifest.Size <= 0 || o.Manifest.Size > 32<<10 {
		return "", errors.New("oferta nativa invalida")
	}
	manifest, e := nativeReadBounded(ctx, c, o.Manifest.URL, 32<<10)
	if e != nil {
		return "", e
	}
	if int64(len(manifest)) != o.Manifest.Size {
		return "", errors.New("tamano del manifiesto invalido")
	}
	want, e := nativeChecksum(manifest)
	if e != nil {
		return "", e
	}
	resp, e := nativeRequest(ctx, c, o.Exe.URL)
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	f, e := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return "", e
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(dst)
		}
	}()
	hash := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, hash), io.LimitReader(resp.Body, o.Exe.Size+1))
	if e != nil {
		return "", e
	}
	if n != o.Exe.Size || hex.EncodeToString(hash.Sum(nil)) != want {
		return "", errors.New("tamano o SHA-256 incorrecto; no se aplicara")
	}
	if e = f.Sync(); e != nil {
		return "", e
	}
	if e = f.Close(); e != nil {
		return "", e
	}
	ok = true
	return want, nil
}
func nativeFileHash(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, nativeMaximumBytes+1))
	if e != nil {
		return "", e
	}
	if n == 0 || n > nativeMaximumBytes {
		return "", errors.New("tamano invalido")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func nativePE(path string) error {
	f, e := pe.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || f.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 || f.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return errors.New("no es un ejecutable Windows amd64")
	}
	return nil
}
func nativeRegular(path string) error {
	s, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !s.Mode().IsRegular() {
		return fmt.Errorf("archivo no regular: %s", filepath.Base(path))
	}
	return nil
}
func nativeInstallRoot() (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return "", errors.New("LOCALAPPDATA no disponible")
	}
	root := filepath.Join(local, "Programs", "Musica Nativa Gio")
	resolved, e := filepath.EvalSymlinks(root)
	if e != nil {
		return "", errors.New("instalacion nativa no encontrada")
	}
	abs, e := filepath.Abs(root)
	if e != nil {
		return "", e
	}
	if !strings.EqualFold(filepath.Clean(resolved), filepath.Clean(abs)) {
		return "", errors.New("ruta de instalacion enlazada")
	}
	marker := filepath.Join(root, nativeInstallMarker)
	if e = nativeRegular(marker); e != nil {
		return "", errors.New("instalacion nativa no verificada")
	}
	b, e := os.ReadFile(marker)
	if e != nil || string(b) != nativeMarkerContent {
		return "", errors.New("marcador de instalacion nativa no valido")
	}
	return abs, nil
}
func nativeInstalledExecutable() (string, error) {
	root, e := nativeInstallRoot()
	if e != nil {
		return "", e
	}
	target := filepath.Join(root, nativeExecutable)
	current, e := os.Executable()
	if e != nil {
		return "", e
	}
	if !strings.EqualFold(filepath.Clean(current), filepath.Clean(target)) {
		return "", errors.New("esta copia portatil no se actualiza; instala el paquete Gio para actualizar")
	}
	if e = nativeRegular(target); e != nil {
		return "", e
	}
	return target, nil
}
