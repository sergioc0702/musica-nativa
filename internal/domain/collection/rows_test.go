package collection

import (
	"testing"

	"musica-nativa/internal/domain/library"
)

func TestRowsFiltersAndSortsWithoutChangingSource(t *testing.T) {
	a := []library.Track{{Title: "Z", Artist: "Luna"}, {Title: "A", Artist: "Luna"}, {Title: "B"}}
	b := Rows(a, "LUNA", 0, false)
	if len(b) != 2 || b[0].Title != "A" || a[0].Title != "Z" {
		t.Fatal(b)
	}
}
