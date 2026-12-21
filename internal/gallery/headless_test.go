package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHeadlessExamples(t *testing.T) {
	catalog := buildCatalog()
	files, err := exampleSources.ReadDir("headlessexamples")
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.HeadlessByID) != 39 || len(files) != len(catalog.AllHeadless) {
		t.Fatalf("got %d pages for %d examples", len(catalog.HeadlessByID), len(files))
	}
	for _, page := range catalog.AllHeadless {
		t.Run(page.ID, func(t *testing.T) {
			if len(page.Related) == 0 {
				t.Fatal("missing UIArc example")
			}
			for _, id := range page.Related {
				if target := catalog.ByID[id]; target == nil || target.Preview == nil {
					t.Fatalf("missing UIArc preview %s", id)
				}
			}
			name := strings.TrimPrefix(page.ID, "Headless")
			if !strings.Contains(page.Code, "func "+name+"()") || !strings.Contains(page.Code, "headless."+name) {
				t.Fatalf("%s does not show the implementation of %s", page.Filename, name)
			}
			for _, width := range []float32{320, 1440} {
				tt := ui.NewTesterWith(func() { ViewWith(Options{Page: page.ID}) }, width, 900, ui.TesterOptions{ReduceMotion: true})
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleHeading, page.Title); !ok {
					t.Errorf("missing heading at width %g", width)
				}
				tt.Close()
				assertCleanDiagnostics(t, tt)
			}
		})
	}
}

func TestHeadlessSwitchPreview(t *testing.T) {
	tt := ui.NewTesterWith(func() { ViewWith(Options{Page: "HeadlessSwitch"}) }, 320, 840, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	const name = "Auto-save drafts"
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, name); !ok || !sw.Checked {
		t.Fatal("expected an enabled auto-save switch")
	}
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, name); !ok || sw.Checked {
		t.Fatal("auto-save did not turn off")
	}
}
