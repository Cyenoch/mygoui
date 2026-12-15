package gallery

import (
	"slices"
	"testing"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

func TestHybridCategoryCounts(t *testing.T) {
	c := newIndex([]iconcatalog.Item{
		{ID: "arrow-left", Categories: []string{"navigation"}},
		{ID: "arrow-expand", Categories: []string{"layout"}},
		{ID: "resize", Categories: []string{"layout"}},
	}, "test", "", "")
	got := c.hybrid("arrow", "layout", nil, []string{"test:resize"})
	slices.Sort(got.ids)
	if got.counts["navigation"] != 1 || got.counts["layout"] != 2 || !slices.Equal(got.ids, []string{"arrow-expand", "resize"}) {
		t.Fatalf("selected layout: ids %v, counts %v", got.ids, got.counts)
	}
}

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
