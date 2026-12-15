package gallery

import (
	"slices"
	"testing"
)

func TestHybridDraw(t *testing.T) {
	text := []string{"mdi:clock", "tabler:clock", "lucide:clock"}
	sketch := []string{"tabler:clock", "mdi:circle", "mdi:clock"}
	if got := fuse(text, sketch); got[0] != "tabler:clock" || len(got) != 4 {
		t.Fatal(got)
	}
	if got := jointMatches(sketch, text); !slices.Equal(got, []string{"tabler:clock", "mdi:clock", "lucide:clock"}) {
		t.Fatal(got)
	}
}
