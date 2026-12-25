//go:build gio

package gioapp

import (
	"errors"
	"image"
	"musica-nativa/internal/core"
	"testing"
)

func TestNativeSettingsGeometry(t *testing.T) {
	for _, w := range []int{340, 500, 778, 958, 1400} {
		q := nativeSettingsRowGeometry(w)
		if !q.Icon.In(q.Card) || !q.Copy.In(q.Card) || !q.Action.In(q.Card) || q.Icon.Overlaps(q.Copy) || q.Copy.Overlaps(q.Action) || q.Copy.Dx() < 100 {
			t.Fatalf("row %d: %+v", w, q)
		}
	}
}
func TestNativeThemeGalleryGeometry(t *testing.T) {
	for _, w := range []int{340, 500, 619, 620, 778, 958, 1400} {
		cols, cw := nativeThemeGridGeometry(w)
		if cols < 1 || cols*cw+(cols-1)*spaceMD > w || cw < 300 {
			t.Fatalf("grid %d: %d %d", w, cols, cw)
		}
		for _, custom := range []bool{true, false} {
			q := nativeThemeCardGeometry(cw, custom)
			all := append([]image.Rectangle{q.Preview, q.Copy}, q.Actions...)
			for i, r := range all {
				if !r.In(q.Card) || r.Empty() {
					t.Fatalf("outside %+v", q)
				}
				for _, other := range all[:i] {
					if r.Overlaps(other) {
						t.Fatalf("overlap %+v", q)
					}
				}
			}
		}
	}
}
func TestNativeUpdateSessionRequiresMatchingOffer(t *testing.T) {
	var s nativeUpdateSession
	if _, ok := s.beginApply("v99.0.0"); ok {
		t.Fatal("update without offer")
	}
	if !s.beginCheck() || s.beginCheck() {
		t.Fatal("check concurrency")
	}
	if v := s.snapshot(); v.Phase != "checking" || !v.Busy || v.Version != "" {
		t.Fatalf("checking %+v", v)
	}
	offer := nativeTestOffer("abc", "checksum")
	s.finishCheck(&offer, nil)
	if v := s.snapshot(); v.Phase != "available" || v.Busy || v.Version != offer.Version || v.Bytes != offer.Exe.Size {
		t.Fatalf("offer %+v", v)
	}
	if _, ok := s.beginApply("v98.0.0"); ok {
		t.Fatal("stale version accepted")
	}
	if _, ok := s.beginApply(offer.Version); !ok {
		t.Fatal("confirmed candidate not accepted")
	}
	if _, ok := s.beginApply(offer.Version); ok || s.beginCheck() {
		t.Fatal("concurrent install")
	}
	s.finishApply(nil)
	if v := s.snapshot(); v.Phase != "restarting" || !v.Busy || v.Version != "" {
		t.Fatalf("restart %+v", v)
	}
}
func TestNativeUpdateSessionLatestAndError(t *testing.T) {
	var s nativeUpdateSession
	s.beginCheck()
	s.finishCheck(nil, nil)
	if v := s.snapshot(); v.Phase != "current" || v.Busy {
		t.Fatal(v)
	}
	s.beginCheck()
	s.finishCheck(nil, errors.New("fixture error"))
	if v := s.snapshot(); v.Phase != "error" || v.Busy || v.Status == "" {
		t.Fatal(v)
	}
}

func TestNativeUpdateFailedApplyCanRetryOnlySameVersion(t *testing.T) {
	var s nativeUpdateSession
	o := nativeTestOffer("abc", "checksum")
	s.beginCheck()
	s.finishCheck(&o, nil)
	if _, ok := s.beginApply(o.Version); !ok {
		t.Fatal("candidate rejected")
	}
	s.finishApply(errors.New("checksum failed"))
	v := s.snapshot()
	if v.Phase != "error" || v.Busy || v.Version != o.Version {
		t.Fatal(v)
	}
	if _, ok := s.beginApply("v100.0.0"); ok {
		t.Fatal("different candidate accepted")
	}
	if _, ok := s.beginApply(o.Version); !ok {
		t.Fatal("explicit retry rejected")
	}
}

func TestNativeSettingsBandsResponsive(t *testing.T) {
	for _, width := range []int{320, 420, 700, 879, 880, 1024, 1400} {
		bands := nativeSettingsBands(width)
		if width < 880 && len(bands) != 6 || width >= 880 && len(bands) != 3 {
			t.Fatalf("width %d: %v", width, bands)
		}
		seen := map[int]bool{}
		for _, band := range bands {
			for i, idx := range band {
				if seen[idx] {
					t.Fatal("duplicate section", idx)
				}
				seen[idx] = true
				r := nativeSettingsSectionGeometry(width, len(band), i)
				if !r.In(image.Rect(0, 0, width, 1)) || r.Dx() < 320 {
					t.Fatalf("bad section width %d: %v", width, r)
				}
				if i > 0 && r.Overlaps(nativeSettingsSectionGeometry(width, len(band), i-1)) {
					t.Fatal("overlap")
				}
			}
		}
		if len(seen) != 6 {
			t.Fatal("section missing")
		}
	}
}

func TestNativeSettingsSectionsPreserveActions(t *testing.T) {
	u := &ui{}
	u.library.Themes = core.NativeBuiltInThemes()
	u.library.ActiveTheme = auroraDesktopThemeID
	u.library.OutputDevices = []AudioDevice{{ID: "one", Name: "Headphones"}}
	sections := u.nativeSettingsSections(PlaybackState{OutputMode: "exclusive", DeviceID: "one"})
	if len(sections) != 6 {
		t.Fatalf("sections %d", len(sections))
	}
	seen := map[string]nativeSettingEntry{}
	for _, section := range sections {
		for _, row := range section.entries {
			if _, exists := seen[row.id]; exists || row.action == nil {
				t.Fatalf("invalid row %s", row.id)
			}
			seen[row.id] = row
		}
	}
	for _, id := range []string{"native-update", "theme-edit", "library-folders", "library-refresh", "lyrics", "diagnostics", "shortcuts", "eq", "mode:shared", "mode:exclusive", "default-output", "device:one"} {
		if _, ok := seen[id]; !ok {
			t.Fatalf("action lost %s", id)
		}
	}
	if !seen["mode:exclusive"].selected || !seen["device:one"].selected || seen["mode:shared"].selected || seen["default-output"].selected {
		t.Fatal("incorrect audio selection")
	}
}

// Startup checks must never replace a manual check or prompt an installation.
func TestNativeStartupUpdateCheckRunsOnce(t *testing.T) {
	var s nativeUpdateSession
	if s.beginStartupCheck(false) {
		t.Fatal("portable application checked automatically")
	}
	if !s.beginStartupCheck(true) {
		t.Fatal("installed application did not check")
	}
	if s.beginStartupCheck(true) || s.beginCheck() {
		t.Fatal("concurrent checks")
	}
	offer := nativeTestOffer("abc", "hash")
	s.finishCheck(&offer, nil)
	if s.beginStartupCheck(true) {
		t.Fatal("startup replaced existing offer")
	}
	if v := s.snapshot(); v.Phase != "available" || v.Busy || v.Version != offer.Version {
		t.Fatal(v)
	}
	if !s.beginCheck() {
		t.Fatal("manual check should still work")
	}
}
