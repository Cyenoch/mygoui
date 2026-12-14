package mygoui_test

import (
	"strings"
	"testing"
	"time"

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

	if !tester.HasText("Preview") || !tester.HasText("Code") {
		t.Fatal("missing Preview | Code tabs")
	}
	if !tester.HasExactText("Select rows to total their spend") {
		t.Fatalf("missing TreeTable initial spend footer")
	}
}

func TestGalleryInspectorHidesAbsentSectionsAndScrollsToTarget(t *testing.T) {
	// Alert defines neither Variants nor Keyboard/A11yNote, so those TOC links must be hidden.
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "Alert"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if _, found := tester.AccessByRole(ui.RoleLink, "Variants & States"); found {
		t.Fatal("On this page exposed dead link for absent Variants & States section")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "Keyboard & A11y"); found {
		t.Fatal("On this page exposed dead link for absent Keyboard & A11y section")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "API & Override"); !found {
		t.Fatal("On this page missing API & Override link")
	}

	// Switch to TreeTable via CommandPalette and verify clicking API & Override actually scrolls the section into view.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("Tree table")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	beforeBounds, ok := tester.AccessByRole(ui.RoleHeading, "API & Override")
	if !ok {
		t.Fatal("missing API & Override heading on TreeTable")
	}
	if err := tester.Click("API & Override"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	afterBounds, _ := tester.AccessByRole(ui.RoleHeading, "API & Override")
	if afterBounds.Bounds.Y >= beforeBounds.Bounds.Y || afterBounds.Bounds.Y < 52 || afterBounds.Bounds.Y > 900 {
		t.Fatalf("On this page link did not scroll API & Override into view: before=%v after=%v", beforeBounds.Bounds, afterBounds.Bounds)
	}
	if err := tester.Click("Back to top"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	resetBounds, _ := tester.AccessByRole(ui.RoleHeading, "API & Override")
	if resetBounds.Bounds.Y <= afterBounds.Bounds.Y {
		t.Fatalf("Back to top did not scroll stage back up: after=%v reset=%v", afterBounds.Bounds, resetBounds.Bounds)
	}
}

func TestGallerySidebarFilterAutoExpandsAndRestoresFoldState(t *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Overlays & Menus starts collapsed, so Dialog is hidden initially.
	if _, found := tester.Find("Dialog"); found {
		t.Fatal("expected Dialog to be hidden inside collapsed Overlays & Menus initially")
	}

	// Typing "Dialog" in Filter components auto-expands Overlays & Menus so it can be clicked.
	if err := tester.Click("Filter components"); err != nil {
		t.Fatal(err)
	}
	tester.Type("Dialog")
	tester.Frame()
	if err := tester.Click("Dialog"); err != nil {
		t.Fatalf("expected auto-expanded Dialog item to be clickable when filtering: %v", err)
	}
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Dialog"); !ok {
		t.Fatal("clicking filtered Dialog item did not navigate to Dialog page")
	}

	// Clearing search restores pre-filter collapsed state for Overlays? Wait: Dialog was clicked,
	// so Overlays & Menus stays open for the active page; check a collapsed sibling like Dates & Color.
	if err := tester.Click("Clear"); err != nil {
		// Clear button inside SearchInput: select and clear via Cmd+A + Backspace if needed.
		_ = tester.Click("Filter components")
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
	}
	tester.Frame()
	if _, found := tester.Find("Range calendar"); found {
		t.Fatal("expected Dates & Color to remain collapsed after clearing filter")
	}

	// Clicking "Filter New" expands collapsed categories containing New items (e.g., Title bar & Window).
	if err := tester.Click("Filter New"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if _, found := tester.Find("Title bar & Window"); !found {
		t.Fatal("expected Desktop & Shell to auto-expand on Filter New")
	}
	if err := tester.Click("Filter All"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if _, found := tester.Find("Title bar & Window"); found {
		t.Fatal("expected Desktop & Shell to restore collapsed state after returning to Filter All")
	}
}

func TestGalleryPreviewCodeViewportAndReset(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "TreeTable"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Select all rows on TreeTable, then click stage Reset and verify interactive state resets.
	if err := tester.Click("Select all rows"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tester.HasExactText("Select rows to total their spend") {
		t.Fatal("expected selecting all rows to update spend summary")
	}
	if err := tester.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Select rows to total their spend") {
		t.Fatalf("stage Reset did not reset interactive TreeTable state: %v", tester.Texts())
	}

	// Navigate to Select via sidebar search filter, switch to Code tab (TabsUnderline), copy code, and test SegmentedControl viewports.
	if err := tester.Click("Filter components"); err != nil {
		t.Fatal(err)
	}
	tester.Type("Select")
	tester.Frame()
	if err := tester.Click("Select"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Select"); !ok {
		t.Fatal("failed to open Select page")
	}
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
	if err := tester.Click("Preview"); err != nil {
		t.Fatal(err)
	}
	for _, vp := range []string{"680", "400", "Full"} {
		if err := tester.Click(vp); err != nil {
			t.Fatalf("viewport segment %s failed: %v", vp, err)
		}
	}
}

func TestGalleryAppearancePopoverPaletteBlockJumpAndZoom(t *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{})
	checkRetained(t, tester)

	// Open Appearance Popover, verify Neutral default, change Accent to Rose, toggle Compact & Reduce motion.
	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	if !tester.HasExactText("Neutral") {
		t.Fatal("expected default Accent readout Neutral inside Appearance popover")
	}
	for _, label := range []string{"Rose", "Compact", "Reduce motion"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("Appearance control %s failed: %v", label, err)
		}
		tester.Advance(time.Second)
	}
	if !tester.HasExactText("Rose") || !tester.Checked("Reduce motion") {
		t.Fatal("Appearance popover did not apply Rose accent and Reduce motion")
	}
	if err := tester.Click("Dark mode"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	if !tester.Checked("Dark mode") {
		t.Fatal("ThemeSwitch did not toggle dark mode")
	}

	// CommandPalette via Cmd+K jumps to a specific Block (ConfirmFlow) and scrolls it into view.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("ConfirmFlow")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	tester.Frame()
	cfBounds, ok := tester.Find("ConfirmFlow")
	if !ok || cfBounds.Y < 52 || cfBounds.Y > 820 {
		t.Fatalf("CommandPalette block jump did not scroll ConfirmFlow into view: found=%v bounds=%v", ok, cfBounds)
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

func TestGalleryBlocksTreeViewAndIconsBrowser(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "TreeView"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// TreeView demo must not drop internal/gallery children due to duplicate key.
	for _, want := range []string{"chrome.go", "stage.go"} {
		if !tester.HasExactText(want) {
			t.Fatalf("TreeView missing %q (duplicate key regression)", want)
		}
	}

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

func TestGalleryResponsiveBreakpointsAndNarrowToggleIsolation(t *testing.T) {
	pages := gallery.Pages()
	if len(pages) < 80 {
		t.Fatalf("expected >= 80 registered component pages, got %d", len(pages))
	}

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

	// Open Drawer via Toggle sidebar at 720px, dismiss with Escape, then resize back to desktop:
	// desktop sidebar must remain open (narrow drawer toggling must not pollute desktop state).
	if err := tester.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("Filter components") {
		t.Fatal("expected compact Drawer to reveal Filter components at 720px")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Resize(1440, 900)
	tester.Frame()
	if !tester.HasText("Filter components") {
		t.Fatal("narrow Toggle sidebar polluted desktop sidebarCollapsed state")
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
