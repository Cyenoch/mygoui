package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestGalleryRoutes(t *testing.T) {
	catalog := buildCatalog()
	if got := catalog.parseHash("#/components").hash(); got != "#/components/tree-table" {
		t.Fatalf("legacy components home = %s", got)
	}
	for section, pages := range map[string][]*docPage{"Headless": catalog.AllHeadless, "Components": catalog.AllPages, "Blocks": catalog.AllBlocks, "Screens": catalog.AllScreens} {
		for _, page := range pages {
			want := route{section: section, id: page.ID}
			if got := catalog.parseHash(want.hash()); got != want {
				t.Errorf("%s resolved as %v", want.hash(), got)
			}
		}
	}
	for _, hash := range []string{"#/headless/button", "#/blocks", "#/blocks/kpi-drilldown", "#/screens", "#/screens/ai-workbench", "#/icons", "#/components/tree-table"} {
		if got := catalog.parseHash(hash).hash(); got != hash {
			t.Errorf("%s resolved as %s", hash, got)
		}
	}
	for _, hash := range []string{"", "#", "#/headless", "#/headless/headless-button", "#/headless/button?x", "#/headless/unknown", "#/screens/unknown", "#/blocks/", "#/icons/foo", "#/blocks/../icons", "#/components/not-real"} {
		if got := catalog.parseHash(hash); got != (route{section: "Headless", id: "HeadlessButton"}) {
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
	if entries[0] != "#/headless/button" {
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
	for _, tc := range []struct{ hash, canonical, section, title string }{
		{"#/components/button", "#/components/button", "UIArc", "Button"},
		{"#/headless/toggle", "#/headless/toggle", "Headless", "Toggle"},
		{"#/headless/invalid", "#/headless/button", "Headless", "Button"},
	} {
		entries[index] = tc.hash
		pop()
		tt.Advance(400 * time.Millisecond)
		tab, ok := tt.AccessByRole(ui.RoleTab, tc.section)
		_, heading := tt.AccessByRole(ui.RoleHeading, tc.title)
		if !ok || !tab.Selected || !heading || entries[index] != tc.canonical || len(entries) != 3 {
			t.Fatalf("pop %s: %v selected=%v heading=%v", tc.hash, entries, tab.Selected, heading)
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

func TestGalleryHeadlessButton(t *testing.T) {
	tt := ui.NewTesterWith(View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	button := buildCatalog().HeadlessByID["HeadlessButton"]
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Button"); !ok || !tt.HasExactText(button.Summary) || !tt.HasText("v0.6 dev") {
		t.Fatal("missing Headless Button landing page")
	}
	for _, entry := range standardSections {
		_, link := tt.AccessByRole(ui.RoleLink, entry.Title)
		_, heading := tt.AccessByRole(ui.RoleHeading, entry.Title)
		if link != button.hasSection(entry.ID) || (entry.ID != "preview" && heading != link) {
			t.Errorf("%s: link=%v heading=%v", entry.Title, link, heading)
		}
	}
	if tt.HasText("Copy code") || tt.HasExactText("Notes for AI") {
		t.Fatal("unexpected template content in preview")
	}
	undo, found := tt.Find("Undo")
	if !found {
		t.Fatal("missing undo button")
	}
	for _, label := range []string{"Save draft", "Code", "Copy code"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !tt.HasText("headless.Button") || !tt.HasText(button.Filename) || tt.Clipboard() != button.Code {
		t.Fatalf("incorrect displayed or copied example for %s", button.ID)
	}
	if err := tt.Click("Preview"); err != nil || !tt.HasExactText("Saved") {
		t.Fatal("preview state lost switching tabs", err)
	}
	if savedUndo, ok := tt.Find("Undo"); !ok || savedUndo != undo {
		t.Errorf("Undo moved after save: %v to %v", undo, savedUndo)
	}
	if err := tt.Click("Reset"); err != nil || !tt.HasExactText("Save draft") {
		t.Fatal("reset did not remount preview", err)
	}
}

func TestGalleryPaletteDistinguishesButtons(t *testing.T) {
	tt := ui.NewTesterWith(func() { ViewWith(Options{}) }, 1280, 840, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	for _, section := range []string{"UIArc", "Headless"} {
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Type("Button")
		if !tt.HasExactText("Button · Headless") || !tt.HasExactText("Button · UIArc") {
			t.Fatal("palette must identify both Button results")
		}
		tt.Type(" " + section)
		tt.Key(0, ui.KeyEnter)
		tab, ok := tt.AccessByRole(ui.RoleTab, section)
		if !ok || !tab.Selected {
			t.Fatalf("%s Button not selected", section)
		}
		if _, ok := tt.AccessByRole(ui.RoleHeading, "Button"); !ok {
			t.Fatalf("%s Button heading missing", section)
		}
	}
}

func TestGalleryHeadlessNarrowNavigation(t *testing.T) {
	tt := ui.NewTesterWith(func() { ViewWith(Options{Page: "HeadlessToggle"}) }, 320, 844, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Toggle"); !ok {
		t.Fatal("HeadlessToggle deep link failed")
	}
	link, ok := tt.AccessByRole(ui.RoleLink, "Headless")
	if !ok {
		t.Fatal("missing Headless breadcrumb")
	}
	tt.ClickAt(link.Bounds.Center())
	if !tt.HasExactText("Save draft") {
		t.Fatal("Headless breadcrumb did not return to Button")
	}
	for _, width := range []float32{320, 390, 640, 780, 960, 1000, 1180, 1440} {
		tt.Resize(width, 844)
		tt.Frame()
		var right float32
		for _, label := range []string{"Headless", "UIArc", "Blocks", "Screens", "Icons"} {
			tab, ok := tt.AccessByRole(ui.RoleTab, label)
			b := tab.Bounds
			if !ok || b.X < right || b.X+b.W > width || b.W == 0 {
				t.Fatalf("%.0f: %s tab overlaps or clipped: %v after %.1f", width, label, b, right)
			}
			right = b.X + b.W
		}
		for _, label := range []string{"Search", "Appearance", "Dark mode", "GitHub", "Save draft"} {
			b, ok := tt.Find(label)
			if !ok || b.X < 0 || b.X+b.W > width {
				t.Fatalf("%.0f: %s clipped: %v", width, label, b)
			}
		}
	}
}

func TestGalleryPaletteReopensCurrentCategory(t *testing.T) {
	tt := ui.NewTesterWith(func() { ViewWith(Options{Page: "Button"}) }, 1280, 840, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	for _, label := range []string{"Controls", "Blocks"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("Button UIArc")
	tt.Key(0, ui.KeyEnter)
	if section, ok := tt.AccessByRole(ui.RoleTreeItem, "Controls"); !ok || !section.Expanded {
		t.Fatal("returning to the current component left its category folded")
	}
}
