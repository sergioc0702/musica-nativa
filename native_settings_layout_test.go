//go:build gio

package main

import (
	"errors"
	"image"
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
