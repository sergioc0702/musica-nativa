package updates

import (
	"errors"
	"testing"
	"time"

	"musica-nativa/internal/contract"
)

func TestNativeUpdateSessionRequiresMatchingOffer(t *testing.T) {
	var s Session
	if _, ok := s.BeginApply("v99.0.0"); ok {
		t.Fatal("update without offer")
	}
	if !s.BeginCheck() || s.BeginCheck() {
		t.Fatal("check concurrency")
	}
	if v := s.Snapshot(); v.Phase != "checking" || !v.Busy || v.Version != "" {
		t.Fatalf("checking %+v", v)
	}
	offer := contract.Offer{Version: "v99.0.0", Exe: contract.ReleaseAsset{Size: 3}}
	s.FinishCheck(&offer, nil, time.Now())
	if v := s.Snapshot(); v.Phase != "available" || v.Busy || v.Version != offer.Version || v.Bytes != offer.Exe.Size {
		t.Fatalf("offer %+v", v)
	}
	if _, ok := s.BeginApply("v98.0.0"); ok {
		t.Fatal("stale version accepted")
	}
	if _, ok := s.BeginApply(offer.Version); !ok {
		t.Fatal("confirmed candidate not accepted")
	}
	if _, ok := s.BeginApply(offer.Version); ok || s.BeginCheck() {
		t.Fatal("concurrent install")
	}
	s.FinishApply(nil)
	if v := s.Snapshot(); v.Phase != "restarting" || !v.Busy || v.Version != "" {
		t.Fatalf("restart %+v", v)
	}
}

func TestNativeUpdateSessionLatestAndError(t *testing.T) {
	var s Session
	s.BeginCheck()
	s.FinishCheck(nil, nil, time.Now())
	if v := s.Snapshot(); v.Phase != "current" || v.Busy {
		t.Fatal(v)
	}
	s.BeginCheck()
	s.FinishCheck(nil, errors.New("fixture error"), time.Now())
	if v := s.Snapshot(); v.Phase != "error" || v.Busy || v.Status == "" {
		t.Fatal(v)
	}
}

func TestNativeUpdateFailedApplyCanRetryOnlySameVersion(t *testing.T) {
	var s Session
	o := contract.Offer{Version: "v99.0.0", Exe: contract.ReleaseAsset{Size: 3}}
	s.BeginCheck()
	s.FinishCheck(&o, nil, time.Now())
	if _, ok := s.BeginApply(o.Version); !ok {
		t.Fatal("candidate rejected")
	}
	s.FinishApply(errors.New("checksum failed"))
	v := s.Snapshot()
	if v.Phase != "error" || v.Busy || v.Version != o.Version {
		t.Fatal(v)
	}
	if _, ok := s.BeginApply("v100.0.0"); ok {
		t.Fatal("different candidate accepted")
	}
	if _, ok := s.BeginApply(o.Version); !ok {
		t.Fatal("explicit retry rejected")
	}
}

// Startup checks must never replace a manual check or prompt an installation.
func TestNativeStartupUpdateCheckRunsOnce(t *testing.T) {
	var s Session
	if s.BeginStartupCheck(false) {
		t.Fatal("portable application checked automatically")
	}
	if !s.BeginStartupCheck(true) {
		t.Fatal("installed application did not check")
	}
	if s.BeginStartupCheck(true) || s.BeginCheck() {
		t.Fatal("concurrent checks")
	}
	offer := contract.Offer{Version: "v99.0.0"}
	s.FinishCheck(&offer, nil, time.Now())
	if s.BeginStartupCheck(true) {
		t.Fatal("startup replaced existing offer")
	}
	if v := s.Snapshot(); v.Phase != "available" || v.Busy || v.Version != offer.Version {
		t.Fatal(v)
	}
	if !s.BeginCheck() {
		t.Fatal("manual check should still work")
	}
}
