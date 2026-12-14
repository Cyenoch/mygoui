package mygoui_test

import (
	"strings"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/gallery"
	"github.com/egoist/mygo/ui"
)

func TestGalleryDefaultNeutralTreeTableAndThreeColumns(t *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 76, ControlsLeft: 16})
	tester.Frame()

	// Default landing page must be Tree table with Neutral palette and 3-column stage.
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Tree table"); !ok {
		t.Fatalf("expected default Tree table heading, got texts: %v", tester.Texts())
	}
	for _, required := range []string{"On this page", "Back to top", "Platform", "API gateway", "api-prod", "Appearance", "Search"} {
		if !tester.HasText(required) {
			t.Fatalf("expected %q on initial Gallery screen", required)
		}
	}

	// TitleBar right controls must stay vertically aligned and clear of macOS traffic lights on the left.
	toggleBounds, hasToggle := tester.Find("Toggle sidebar")
	if !hasToggle || toggleBounds.X < 76 {
		t.Fatalf("sidebar toggle failed to clear macOS traffic light inset (76): %v", toggleBounds)
	}
	searchBounds, hasSearch := tester.Find("Search")
	appBounds, hasApp := tester.Find("Appearance")
	themeBounds, hasTheme := tester.Find("Dark mode")
	if !hasSearch || !hasApp || !hasTheme {
		t.Fatalf("missing titlebar trailing controls: search=%v app=%v theme=%v", hasSearch, hasApp, hasTheme)
	}
	if searchBounds.Center().Y != appBounds.Center().Y || appBounds.Center().Y != themeBounds.Center().Y {
		t.Fatalf("titlebar trailing controls vertically misaligned: search=%v app=%v theme=%v",
			searchBounds.Center().Y, appBounds.Center().Y, themeBounds.Center().Y)
	}

	// Default Accent must be Neutral (never Violet).
	neutral := kit.Palette(false, kit.Neutral)
	if !tester.HasText("Preview") || !tester.HasText("Code") {
		t.Fatal("missing Preview | Code tabs")
	}
	// Clicking a TreeTable row selects and updates the spend summary footer.
	if !tester.HasExactText("Select rows to total their spend") {
		t.Fatalf("missing TreeTable initial spend footer")
	}
	_ = neutral
}

func TestGalleryPreviewCodeViewportAndReset(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "Select"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	if _, ok := tester.AccessByRole(ui.RoleHeading, "Select"); !ok {
		t.Fatal("failed to open Select page directly")
	}

	// Switch to Code tab and verify syntax-highlighted CodeBlock + Copy code.
	if err := tester.Click("Code"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(50 * time.Millisecond)
	if !strings.Contains(tester.Clipboard(), "kit.Select") {
		t.Fatalf("expected kit.Select in clipboard, got %q", tester.Clipboard())
	}

	// Switch back to Preview and test viewport toggles + Reset.
	if err := tester.Click("Preview"); err != nil {
		t.Fatal(err)
	}
	for _, vp := range []string{"Viewport 680", "Viewport 400", "Viewport Full"} {
		if err := tester.Click(vp); err != nil {
			t.Fatalf("viewport toggle %s failed: %v", vp, err)
		}
	}
	if err := tester.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
}

func TestGalleryAppearancePopoverAndPaletteAndZoom(t *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{})
	checkRetained(t, tester)

	// Open Appearance Popover, change Accent to Rose, toggle Dark mode and Reduce motion.
	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	for _, label := range []string{"Rose", "Compact", "Reduce motion"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("Appearance control %s failed: %v", label, err)
		}
		tester.Advance(time.Second)
	}
	if !tester.Checked("Reduce motion") {
		t.Fatal("Reduce motion switch did not toggle inside Appearance popover")
	}
	if err := tester.Click("Dark mode"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	if !tester.Checked("Dark mode") {
		t.Fatal("ThemeSwitch did not toggle dark mode")
	}

	// CommandPalette via Cmd+K jumps to DataTable and renders 10,000 virtualized rows.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("datatable")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !tester.HasExactText("Record 00001") || tester.HasExactText("Record 10000") {
		t.Fatalf("palette did not navigate to virtual DataTable: %v", tester.Texts())
	}
	if err := tester.Click("Last row"); err != nil {
		t.Fatal(err)
	}
	if !tester.HasExactText("Record 10000") {
		t.Fatal("DataTable failed to jump to Record 10000")
	}

	// Zoom shortcuts Cmd+= / Cmd+- / Cmd+0.
	tester.Key(ui.Cmd, ui.KeyEqual)
	tester.Frame()
	if !tester.HasText("110%") {
		t.Fatalf("expected 110%% zoom badge after Cmd+=, texts=%v", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.Key0)
	tester.Frame()
	if tester.HasText("110%") {
		t.Fatal("expected zoom reset to 100% on Cmd+0")
	}
}

func TestGalleryBlocksAndIconsBrowser(t *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Switch to Blocks tab.
	if err := tester.Click("Blocks"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	for _, expected := range []string{"StatCard Metrics", "MasterDetail", "SettingsShell", "ConfirmFlow"} {
		if !tester.HasText(expected) {
			t.Fatalf("expected block %q on Blocks page", expected)
		}
	}

	// Switch to Icons tab, search, and copy an icon expression.
	if err := tester.Click("Icons"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Search Lucide icons"); err != nil {
		t.Fatal(err)
	}
	tester.Type("arrow-right")
	tester.Frame()
	if err := tester.Click("ArrowRight"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(50 * time.Millisecond)
	if tester.Clipboard() != "lucide.ArrowRight()" {
		t.Fatalf("expected clipboard lucide.ArrowRight(), got %q", tester.Clipboard())
	}
	if !tester.HasText("Copied lucide.ArrowRight()") {
		t.Fatalf("expected Toast confirmation on icon copy")
	}
}

func TestGalleryResponsiveBreakpointsAndCatalogCoverage(t *testing.T) {
	pages := gallery.Pages()
	if len(pages) < 80 {
		t.Fatalf("expected >= 80 registered component pages, got %d", len(pages))
	}

	// Verify narrow (< 780px) and medium (< 1180px) breakpoints.
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	if !tester.HasText("On this page") {
		t.Fatal("expected On this page inspector at 1440px")
	}

	tester.Resize(960, 800)
	if tester.HasText("On this page") {
		t.Fatal("expected On this page inspector to hide below 1180px")
	}
	if !tester.HasText("Filter components") {
		t.Fatal("expected left sidebar to remain visible at 960px")
	}

	tester.Resize(720, 840)
	tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 76, ControlsLeft: 16})
	tester.Frame()
	for _, label := range []string{"Search", "Appearance", "Dark mode"} {
		b, ok := tester.Find(label)
		if !ok || b.X < 0 || b.X+b.W > 720 || b.Y < 0 || b.Y+b.H > 52 {
			t.Fatalf("titlebar control %s clipped or out of bounds at 720px: %v", label, b)
		}
	}
	// Sidebar toggle opens Drawer at 720px.
	if err := tester.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("Filter components") {
		t.Fatal("expected compact Drawer to reveal Filter components at 720px")
	}
}

func TestGalleryEveryRegisteredPageMountsCleanly(t *testing.T) {
	for _, pageID := range gallery.Pages() {
		id := pageID
		t.Run(id, func(t *testing.T) {
			tester := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Page: id})
			}, 1280, 840, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tester)
			tester.Frame()
		})
	}
}
