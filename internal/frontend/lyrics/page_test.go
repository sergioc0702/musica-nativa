package lyrics

import (
	"testing"

	"musica-nativa/internal/domain/lyrics"
)

func TestNativeActiveLyricLine(t *testing.T) {
	lines, _ := lyrics.Parse("[00:01.00]Test A\n[00:02.50]Test B")
	for _, c := range []struct {
		ms   int64
		want int
	}{{0, -1}, {1000, 0}, {2499, 0}, {2500, 1}, {9000, 1}} {
		if got := LyricActiveLine(lines, c.ms); got != c.want {
			t.Fatalf("%d: got %d want %d", c.ms, got, c.want)
		}
	}
}
