package collection

import (
	"bytes"
	"crypto/sha256"
	"sort"

	"musica-nativa/internal/domain/library"
)

func DailyMix(rows []library.Track, day string) []library.Track {
	type ranked struct {
		track library.Track
		key   [32]byte
	}
	var items []ranked
	seen := map[string]bool{}
	for _, t := range rows {
		if t.Available && !seen[t.ID] && t.ID != "" {
			seen[t.ID] = true
			items = append(items, ranked{t, sha256.Sum256([]byte(day + "\x00" + t.ID))})
		}
	}
	sort.Slice(items, func(i, j int) bool { return bytes.Compare(items[i].key[:], items[j].key[:]) < 0 })
	list := make([]library.Track, 0, min(20, len(items)))
	for _, v := range items[:min(20, len(items))] {
		list = append(list, v.track)
	}
	return list
}
