//go:build !wails

package core

import (
	"testing"
)

func TestNativeLyricsLocalDoesNotLookup(t *testing.T) {
	fake := onlineSong("[00:01.00]Test")
	s, tr := lyricsTestService(t, fake)
	l, err := s.NativeLyrics(tr.ID)
	if err != nil || l.Found {
		t.Fatalf("expected local-only absence: %+v %v", l, err)
	}
	if len(fake.requests) != 0 {
		t.Fatal("unexpected network request")
	}
	if _, err = s.SaveLyrics(tr.ID, "[00:01.00]Local test"); err != nil {
		t.Fatal(err)
	}
	l, err = s.NativeLyrics(tr.ID)
	if err != nil || !l.Found || !l.Synced || l.Lines[0].Text != "Local test" {
		t.Fatalf("manual text lost: %+v %v", l, err)
	}
}
