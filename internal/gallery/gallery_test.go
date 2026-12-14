package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGalleryRoutes(t *testing.T) {
	catalog := buildCatalog()
	for section, pages := range map[string][]*docPage{"Components": catalog.AllPages, "Blocks": catalog.AllBlocks, "Screens": catalog.AllScreens} {
		for _, page := range pages {
			want := route{section: section, id: page.ID}
			if got := catalog.parseHash(want.hash()); got != want {
				t.Errorf("%s resolved as %v", want.hash(), got)
			}
		}
	}
	for _, hash := range []string{"#/blocks", "#/blocks/kpi-drilldown", "#/screens", "#/screens/ai-workbench", "#/icons", "#/components/tree-table"} {
		if got := catalog.parseHash(hash).hash(); got != hash {
			t.Errorf("%s resolved as %s", hash, got)
		}
	}
	for _, hash := range []string{"", "#", "#/components", "#/screens/unknown", "#/blocks/", "#/icons/foo", "#/blocks/../icons", "#/components/not-real"} {
		if got := catalog.parseHash(hash); got != (route{section: "Components", id: "TreeTable"}) {
			t.Errorf("%s resolved as %v", hash, got)
		}
	}
}

func TestGalleryHistory(t *testing.T) {
	entries := []string{"#/invalid"}
	index := 0
	var pop func()
	history := &browserHistory{
		read: func() string { return entries[index] },
		write: func(hash string, replace bool) {
			if !replace {
				index++
				entries = append(entries[:index], hash)
			} else {
				entries[index] = hash
			}
		},
		listen: func(fn func()) { pop = fn },
	}
	tt := ui.NewTesterWith(func() { viewWith(Options{}, history) }, 390, 844, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if entries[0] != "#/components/tree-table" {
		t.Fatal(entries)
	}
	for _, label := range []string{"Screens", "Screens", "Metrics dashboard"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if len(entries) != 3 || entries[2] != "#/screens/metrics-dashboard" {
		t.Fatal(entries)
	}
	for _, at := range []int{1, 0, 1, 2} {
		index = at
		pop()
		pop()
		tt.Frame()
		if len(entries) != 3 || index != at {
			t.Fatalf("history mutated on pop %v", entries)
		}
		if tt.HasText("Fullscreen preview") != (at != 1) {
			t.Fatalf("unexpected stage for %s", entries[at])
		}
	}
}

func TestIconRoutes(t *testing.T) {
	c := buildCatalog()
	for input, want := range map[string]string{"#/icons/home": "#/icons/house", "#/icons/search?q=arrow+up&cat=ui,arrows,ui": "#/icons/search?q=arrow+up&cat=arrows,ui", "#/icons?q=arrow&cat=arrows,ui": "#/icons?q=arrow&cat=arrows,ui"} {
		if got := c.parseHash(input).hash(); got != want {
			t.Errorf("%s -> %s", input, got)
		}
	}
}
