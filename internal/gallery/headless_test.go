package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHeadlessExamples(t *testing.T) {
	catalog := buildCatalog()
	files, err := exampleSources.ReadDir("headlessexamples")
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.HeadlessByID) != len(catalog.AllHeadless) || len(files) != len(catalog.AllHeadless) {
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

func TestRepeatedToastPreview(t *testing.T) {
	dark := true
	tt := ui.NewTester(func() { ViewWith(Options{Page: "HeadlessToast", Dark: &dark}) }, 1440, 900)
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	show := func() {
		t.Helper()
		if err := tt.Click("Show stack"); err != nil {
			t.Fatal(err)
		}
	}
	show()
	for range 2 {
		tt.Frame()
	}
	entering, ok := tt.Find("Link copied")
	show()
	if refreshed, found := tt.Find("Link copied"); !ok || !found || refreshed != entering {
		t.Fatalf("refresh interrupted entry: %v -> %v", entering, refreshed)
	}
	tt.Advance(time.Second)
	front, ok := tt.Find("Link copied")
	if !ok {
		t.Fatal("missing front card")
	}
	for frame := range 36 {
		if frame%6 == 0 {
			show()
		} else {
			tt.Frame()
		}
		if got, ok := tt.Find("Link copied"); !ok || got != front {
			t.Fatalf("frame %d: front moved %v -> %v", frame, front, got)
		}
		assertToastLabel(t, tt, front, frame)
	}
	tt.Advance(5 * time.Second)
	if tt.HasExactText("Link copied") || tt.HasExactText("Draft saved") {
		t.Fatal("expired stack resurfaced")
	}
}

func TestToastPreviewRestoresStackOrder(t *testing.T) {
	for _, page := range []string{"HeadlessToast", "ToastStack"} {
		for _, reduced := range []bool{false, true} {
			t.Run(page, func(t *testing.T) {
				dark := true
				var window *ui.Context
				tt := ui.NewTesterWith(func() { window = ui.Current(); ViewWith(Options{Page: page, Dark: &dark}) }, 1440, 900, ui.TesterOptions{ReduceMotion: reduced})
				defer tt.Close()
				click := func(name string) {
					t.Helper()
					if err := tt.Click(name); err != nil {
						t.Fatal(err)
					}
					tt.Advance(500 * time.Millisecond)
				}
				click("Show stack")
				front, ok := tt.Find("Link copied")
				if !ok {
					t.Fatal("no front notification")
				}
				replay := func() {
					t.Helper()
					if err := tt.Click("Show stack"); err != nil {
						t.Fatal(err)
					}
					for frame := range 16 {
						got, ok := tt.Find("Link copied")
						if !ok || got.H < front.H-1 || got.Y > front.Y+1 || got.Y < front.Y-1 {
							t.Fatalf("frame %d: front %v", frame, got)
						}
						assertToastLabel(t, tt, front, frame)
						tt.Frame()
					}
				}
				window.CloseToast("sync-paused")
				tt.Advance(300 * time.Millisecond)
				replay()
				if page == "ToastStack" {
					click("Show success toast")
					for range 3 {
						replay()
					}
					window.CloseToast("link-copied")
					tt.Advance(300 * time.Millisecond)
					if _, ok := tt.AccessByRole(ui.RoleStatus, "Deployment #1 succeeded"); !ok {
						t.Fatal("unrelated notification was discarded")
					}
				}
			})
		}
	}
}

// Sample the foreground text independently of the icon and close button.
func assertToastLabel(t *testing.T, tt *ui.Tester, front ui.Rect, frame int) {
	t.Helper()
	img := tt.Image()
	var bright uint8
	for y := int(front.Y) + 8; y < int(front.Y+front.H)-8; y++ {
		for x := int(front.X) + 44; x < int(front.X)+135; x++ {
			bright = max(bright, img.RGBAAt(x, y).R)
		}
	}
	if bright < 150 {
		t.Fatalf("frame %d: missing foreground, brightness %d", frame, bright)
	}
}
