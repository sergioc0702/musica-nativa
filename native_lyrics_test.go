//go:build gio

package main

import "testing"

func TestNativeLyricsLocalDoesNotLookup(t *testing.T) {
	fake := onlineSong("[00:01.00]Test")
	s, tr := lyricsTestService(t, fake)
	l, err := s.lyricsForTrack(tr.ID, false)
	if err != nil || l.Found {
		t.Fatalf("expected local-only absence: %+v %v", l, err)
	}
	if len(fake.requests) != 0 {
		t.Fatal("unexpected network request")
	}
	if _, err = s.SaveLyrics(tr.ID, "[00:01.00]Local test"); err != nil {
		t.Fatal(err)
	}
	l, err = s.lyricsForTrack(tr.ID, false)
	if err != nil || !l.Found || !l.Synced || l.Lines[0].Text != "Local test" {
		t.Fatalf("manual text lost: %+v %v", l, err)
	}
}

func TestNativeActiveLyricLine(t *testing.T) {
	lines, _ := parseLyrics("[00:01.00]Test A\n[00:02.50]Test B")
	for _, c := range []struct {
		ms   int64
		want int
	}{{0, -1}, {1000, 0}, {2499, 0}, {2500, 1}, {9000, 1}} {
		if got := lyricActiveLine(lines, c.ms); got != c.want {
			t.Fatalf("%d: got %d want %d", c.ms, got, c.want)
		}
	}
}
