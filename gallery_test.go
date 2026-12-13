package mygoui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery"
	"github.com/egoist/mygo/ui"
)

func TestGalleryNarrowNavigationAndCopy(test *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 600, 720, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	for _, label := range []string{"Dark mode", "Reduce motion"} {
		bounds, found := tester.Find(label)
		if !found || bounds.W <= 0 || bounds.H <= 0 || bounds.X < 0 || bounds.Y < 0 || bounds.X+bounds.W > 600 || bounds.Y+bounds.H > 720 {
			test.Fatalf("%s not fully visible at 600×720: %v", label, bounds)
		}
		tester.ClickAt(bounds.Center())
		if !tester.Checked(label) {
			test.Fatalf("%s did not toggle on click", label)
		}
	}
	if err := tester.Click("Find"); err != nil {
		test.Fatal(err)
	}
	tester.Type("slot")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if err := tester.Click("Copy Go"); err != nil {
		test.Fatal(err)
	}
	tester.Frame()
	if !strings.Contains(tester.Clipboard(), "kit.Override") {
		test.Fatalf("wrong snippet: %q", tester.Clipboard())
	}
	tester.Resize(1220, 840)
	if _, found := tester.AccessByRole(ui.RoleHeading, "Overrides"); !found || !tester.HasExactText("Filter pages") {
		test.Fatal("resizing lost the selected page or sidebar")
	}
}

func TestGalleryNavigation(test *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1220, 840, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	for _, name := range gallery.Pages() {
		if err := tester.Click(name); err != nil {
			test.Fatal(err)
		}
		if _, found := tester.AccessByRole(ui.RoleHeading, name); !found {
			test.Fatalf("missing heading for %s: %v", name, tester.Texts())
		}
	}
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Type("datatable")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !tester.HasExactText("Record 00001") || tester.HasExactText("Record 10000") {
		test.Fatalf("palette did not reach virtual data: %v", tester.Texts())
	}
	tester.Click("Last row")
	if !tester.HasExactText("Record 10000") {
		test.Fatal("table could not jump to the last row")
	}
}

func TestGalleryAppearance(test *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1160, 780, ui.TesterOptions{})
	checkRetained(test, tester)
	for _, label := range []string{"Accent", "Rose", "Density", "Compact", "Reveal", "Eclipse", "Dark mode", "Reduce motion"} {
		if err := tester.Click(label); err != nil {
			test.Fatal(err)
		}
		tester.Advance(time.Second)
	}
	if !tester.HasExactText("Dark · Rose · Compact") || !tester.Checked("Reduce motion") {
		test.Fatalf("appearance not applied: %v", tester.Texts())
	}
	tester.Click("Filter pages")
	tester.Type("slot")
	if !tester.HasExactText("Overrides") || tester.HasExactText("Tables") {
		test.Fatal("navigation filter did not match keywords")
	}
}
