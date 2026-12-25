//go:build gio && windows

package gioapp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type nativeTestTransport func(*http.Request) (*http.Response, error)

func (f nativeTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func nativeTestOffer(payload, manifest string) nativeOffer {
	tag := "v99.0.0"
	return nativeOffer{Version: tag, Exe: nativeReleaseAsset{nativeAsset, nativeAssetURL(tag, nativeAsset), int64(len(payload))}, Manifest: nativeReleaseAsset{nativeManifest, nativeAssetURL(tag, nativeManifest), int64(len(manifest))}}
}
func TestNativeUpdateSelectsExplicitNativeAssets(t *testing.T) {
	o := nativeTestOffer("abc", "checksum")
	r := []nativeGitHubRelease{
		{Tag: "v100.0.0", Assets: []nativeReleaseAsset{{Name: "musica-nativa-windows-amd64.exe"}}},
		{Tag: "v101.0.0", Prerelease: true, Assets: []nativeReleaseAsset{o.Exe, o.Manifest}},
		{Tag: o.Version, Assets: []nativeReleaseAsset{o.Exe, o.Manifest}},
	}
	got, e := nativeFindOffer(r, "1.0.6")
	if e != nil || got == nil || got.Version != o.Version {
		t.Fatalf("offer=%+v err=%v", got, e)
	}
	if newer, e := nativeFindOffer(r, "99.0.0"); e != nil || newer != nil {
		t.Fatalf("unexpected update %v %v", newer, e)
	}
	r[2].Assets[0].URL = "https://evil.example/file.exe"
	if _, e = nativeFindOffer(r, "1.0.6"); e == nil {
		t.Fatal("untrusted asset accepted")
	}
}
func TestNativeUpdateHTTPSAndChecksums(t *testing.T) {
	for _, s := range []string{"http://github.com/", "https://github.com.evil/a", "https://user@github.com/a", "https://github.com:444/a", "file:///tmp/x"} {
		u, _ := url.Parse(s)
		if nativeHTTPS(u) {
			t.Fatalf("accepted %s", s)
		}
	}
	hash := fmt.Sprintf("%064x", 1)
	if h, e := nativeChecksum([]byte(hash + "  " + nativeAsset + "\r\n")); e != nil || h != hash {
		t.Fatal(h, e)
	}
	for _, m := range []string{hash + "  musica-nativa-windows-amd64.exe", hash + "  " + nativeAsset + "\n" + hash + "  " + nativeAsset, "zzz  " + nativeAsset} {
		if _, e := nativeChecksum([]byte(m)); e == nil {
			t.Fatalf("accepted %s", m)
		}
	}
}
func TestNativeUpdateDownloadHashAndNoOverwrite(t *testing.T) {
	payload := "test bytes"
	sum := sha256.Sum256([]byte(payload))
	hash := hex.EncodeToString(sum[:])
	manifest := hash + "  " + nativeAsset + "\n"
	o := nativeTestOffer(payload, manifest)
	responses := map[string]string{o.Exe.URL: payload, o.Manifest.URL: manifest}
	c := &http.Client{Transport: nativeTestTransport(func(r *http.Request) (*http.Response, error) {
		body, ok := responses[r.URL.String()]
		if !ok {
			t.Fatalf("unexpected request: %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	dst := filepath.Join(t.TempDir(), "candidate.exe")
	h, e := nativeDownload(context.Background(), c, o, dst)
	if e != nil || h != hash {
		t.Fatal(h, e)
	}
	if _, e = nativeDownload(context.Background(), c, o, dst); e == nil {
		t.Fatal("overwrote destination")
	}
	b, _ := os.ReadFile(dst)
	if string(b) != payload {
		t.Fatal("existing file changed")
	}
	responses[o.Exe.URL] = "bad payload"
	bad := filepath.Join(filepath.Dir(dst), "bad.exe")
	if _, e = nativeDownload(context.Background(), c, o, bad); e == nil {
		t.Fatal("bad checksum accepted")
	}
	if _, e = os.Stat(bad); !os.IsNotExist(e) {
		t.Fatalf("bad candidate left behind: %v", e)
	}
}
func TestNativeUpdateRollbackAndBackup(t *testing.T) {
	for _, mode := range []string{"success", "failed-start", "missing-candidate"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "app.exe")
			candidate := filepath.Join(dir, "new.exe")
			backup := filepath.Join(dir, "old.exe")
			if e := os.WriteFile(target, []byte("previous"), 0600); e != nil {
				t.Fatal(e)
			}
			if mode != "missing-candidate" {
				if e := os.WriteFile(candidate, []byte("new"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			restarted := false
			e := nativeSwap(target, candidate, backup, func() error {
				if mode == "failed-start" {
					return errors.New("startup failed")
				}
				return nil
			}, func() error { restarted = true; return nil })
			data, _ := os.ReadFile(target)
			if mode == "success" {
				if e != nil || string(data) != "new" || restarted {
					t.Fatal(e, string(data), restarted)
				}
				b, _ := os.ReadFile(backup)
				if string(b) != "previous" {
					t.Fatal("missing prior binary")
				}
			} else if e == nil || string(data) != "previous" || !restarted {
				t.Fatal(e, string(data), restarted)
			}
		})
	}
}

func TestNativeUpdateProfileLockExcludesSecondInstance(t *testing.T) {
	dir := t.TempDir()
	first, e := nativeLockProfileAt(dir)
	if e != nil {
		t.Fatal(e)
	}
	if second, e := nativeLockProfileAt(dir); e == nil {
		nativeUnlockProfile(second)
		nativeUnlockProfile(first)
		t.Fatal("second process acquired profile lock")
	}
	nativeUnlockProfile(first)
	second, e := nativeLockProfileAt(dir)
	if e != nil {
		t.Fatal(e)
	}
	nativeUnlockProfile(second)
}
