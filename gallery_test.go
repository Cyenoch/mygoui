package mygoui_test

import (
	"math"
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

	// Verify redundant "$ go get ..." CLI bar and "New" badge noise are absent.
	if tester.HasText("go get github.com/Cyenoch/mygoui") {
		t.Fatal("unexpected redundant per-page go get install bar")
	}
	if _, found := tester.Find("Filter New"); found {
		t.Fatal("unexpected sidebar Filter New pill")
	}

	// Verify sidebar child item text left-aligns with section heading text (<= 1px tolerance).
	secRect, okSec := tester.Find("Controls")
	itemRect, okItem := tester.Find("Button")
	if !okSec || !okItem {
		t.Fatalf("missing Controls (%v) or Button (%v) in sidebar", okSec, okItem)
	}
	titleTextX := secRect.X + 8 + 13 + 6
	if math.Abs(float64(titleTextX-itemRect.X)) > 1.0 || itemRect.X <= secRect.X+20 {
		t.Fatalf("sidebar item text misaligned with section heading: titleX=%.1f itemX=%.1f (sec=%v item=%v)",
			titleTextX, itemRect.X, secRect, itemRect)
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
}

func TestGalleryBreadcrumbNavigationAndMotion(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "NumberInput"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: false})
	checkRetained(t, tester)
	tester.Advance(400 * time.Millisecond)

	if _, ok := tester.AccessByRole(ui.RoleHeading, "Number input"); !ok {
		t.Fatalf("expected Number input heading initially, got %v", tester.Texts())
	}
	// Clicking category breadcrumb "Inputs & Form" expands/selects that category's first page.
	catLink, ok := tester.AccessByRole(ui.RoleLink, "Inputs & Form")
	if !ok {
		t.Fatal("missing Inputs & Form breadcrumb link")
	}
	tester.ClickAt(catLink.Bounds.Center())
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Text input"); !ok {
		t.Fatalf("expected clicking Inputs & Form breadcrumb to navigate to category first page Text input, got %v", tester.Texts())
	}

	// Clicking root breadcrumb "Components" returns to Components home (Tree table).
	compLink, ok := tester.AccessByRole(ui.RoleLink, "Components")
	if !ok {
		t.Fatal("missing Components breadcrumb link")
	}
	tester.ClickAt(compLink.Bounds.Center())
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Tree table"); !ok {
		t.Fatalf("expected clicking Components breadcrumb to return to Tree table, got %v", tester.Texts())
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
	for _, vp := range []string{"Phone viewport", "Desktop viewport"} {
		if err := tester.Click(vp); err != nil {
			t.Fatalf("viewport segment %s failed: %v", vp, err)
		}
		tester.Frame()
	}
	if err := tester.Click("Fullscreen preview"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.Find("Fullscreen preview canvas"); !ok {
		t.Fatal("expected Fullscreen preview dialog to open")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Advance(600 * time.Millisecond)
	if _, ok := tester.Find("Fullscreen preview canvas"); ok {
		t.Fatalf("expected Escape to close Fullscreen preview dialog, texts=%v", tester.Texts())
	}
}

func TestGalleryEmbeddedTitleBarAndScaffoldIgnoreHostTrafficLights(t *testing.T) {
	for _, pageID := range []string{"TitleBar", "Scaffold"} {
		tester := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Page: pageID})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, ControlsLeft: 16})
		tester.Frame()

		if pageID == "Scaffold" {
			tog, okTog := tester.Find("Toggle embedded sidebar")
			sbRect, okSB := tester.Find("Embedded sidebar")
			if !okTog || !okSB {
				t.Fatalf("missing embedded Scaffold toggle (%v) or sidebar (%v)", okTog, okSB)
			}
			// Must sit near preview card left edge (~16px), NOT shifted right by 78px host macOS traffic lights.
			if tog.X-sbRect.X > 42 {
				t.Fatalf("embedded Scaffold toggle shifted right by host 78px traffic lights: tog=%v sb=%v", tog, sbRect)
			}
		} else {
			bar, okBar := tester.Find("Workspace · Preview")
			if !okBar || bar.H > 60 {
				t.Fatalf("embedded TitleBar bar unexpected bounds: ok=%v bar=%v", okBar, bar)
			}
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

	// CommandPalette via Cmd+K jumps to a specific Block (KPI drilldown) and renders its detail stage.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("KPI drilldown")
	tester.Key(0, ui.KeyEnter)
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleHeading, "KPI drilldown"); !ok {
		t.Fatalf("CommandPalette block jump did not open KPI drilldown stage, texts=%v", tester.Texts())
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

	// Switch to Blocks tab (Overview shows all 14 blocks across 5 categories).
	if err := tester.Click("Blocks"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	for _, expected := range []string{"KPI drilldown", "Uptime status", "Plan & billing", "Team & access", "AI Copilot panel", "Desktop shell & inspector"} {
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

func TestGalleryCompactDrawerPreservesDesktopSidebarScrollTarget(t *testing.T) {
	// At 960x480 desktop width, bottom Charts sidebar section starts off-screen below Y=480.
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "ActivityHeatmap"})
	}, 960, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Shrink <780px to mount compact Drawer, dismiss Drawer, then widen back to desktop.
	tester.Resize(720, 480)
	tester.Frame()
	if err := tester.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Resize(960, 480)
	tester.Frame()

	// Click "Charts" category breadcrumb: desktop sidebar must still hold valid section elements
	// and scroll "Line chart" into the desktop sidebar viewport (< 480px).
	catLink, ok := tester.AccessByRole(ui.RoleLink, "Charts")
	if !ok {
		t.Fatal("missing Charts breadcrumb link")
	}
	tester.ClickAt(catLink.Bounds.Center())
	tester.Frame()
	lineRect, okLine := tester.Find("Line chart")
	if !okLine || lineRect.Y < 48 || lineRect.Y+lineRect.H > 480 {
		t.Fatalf("expected desktop sidebar to scroll Charts item into view (0..480) after Drawer cycle, got ok=%v rect=%v", okLine, lineRect)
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

func TestGalleryEveryRegisteredBlockMountsCleanly(t *testing.T) {
	blocks := gallery.Blocks()
	if len(blocks) != 14 {
		t.Fatalf("expected 14 registered blocks, got %d (%v)", len(blocks), blocks)
	}
	cats := gallery.BlockCategories()
	if len(cats) != 5 {
		t.Fatalf("expected 5 block categories, got %d (%v)", len(cats), cats)
	}
	for _, blockID := range blocks {
		id := blockID
		t.Run(id, func(t *testing.T) {
			tester := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Blocks", Page: id})
			}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tester)
			tester.Frame()
			if !tester.HasExactText("Live block · sample data") {
				t.Fatalf("missing Live block · sample data label on %s", id)
			}
			if tester.HasExactText("Get Pro") || tester.HasExactText("Sign in") || tester.HasExactText("Pro") {
				t.Fatalf("unexpected commercial badge/button on %s", id)
			}
		})
	}
}

func TestGalleryBlocksSidebarSearchAlignmentAndBreadcrumb(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "KpiDrilldown"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Verify 0px left alignment between Blocks category heading text and child item text.
	secRect, okSec := tester.Find("Analytics")
	itemRect, okItem := tester.Find("KPI drilldown")
	if !okSec || !okItem {
		t.Fatalf("missing Analytics (%v) or KPI drilldown (%v) in Blocks sidebar", okSec, okItem)
	}
	titleTextX := secRect.X + 8 + 13 + 6
	if math.Abs(float64(titleTextX-itemRect.X)) > 1.0 || itemRect.X <= secRect.X+20 {
		t.Fatalf("Blocks sidebar item misaligned with section heading: titleX=%.1f itemX=%.1f", titleTextX, itemRect.X)
	}

	// Desktop Chrome starts collapsed, so Desktop shell & inspector is hidden until searched.
	if _, found := tester.Find("Desktop shell & inspector"); found {
		t.Fatal("expected Desktop Chrome block to start collapsed in sidebar")
	}
	if err := tester.Click("Filter blocks"); err != nil {
		t.Fatal(err)
	}
	tester.Type("Desktop shell")
	tester.Frame()
	if err := tester.Click("Desktop shell & inspector"); err != nil {
		t.Fatalf("expected filtered Desktop shell & inspector to auto-expand and be clickable: %v", err)
	}
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Desktop shell & inspector"); !ok {
		t.Fatal("clicking filtered block did not open Desktop shell & inspector stage")
	}

	// Clearing search restores collapsed state of AI & Developer.
	_ = tester.Click("Filter blocks")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Frame()
	if _, found := tester.Find("Deployments & logs"); found {
		t.Fatal("expected collapsed AI & Developer group to remain collapsed after clearing search")
	}

	// Clicking category breadcrumb "Desktop Chrome" selects first block in that category.
	catLink, ok := tester.AccessByRole(ui.RoleLink, "Desktop Chrome")
	if !ok {
		t.Fatal("missing Desktop Chrome breadcrumb link")
	}
	tester.ClickAt(catLink.Bounds.Center())
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Desktop shell & inspector"); !ok {
		t.Fatal("category breadcrumb did not keep/select Desktop shell & inspector")
	}

	// Clicking root "Blocks" breadcrumb returns to Blocks Overview.
	blocksLink, ok := tester.AccessByRole(ui.RoleLink, "Blocks")
	if !ok {
		t.Fatal("missing Blocks breadcrumb link")
	}
	tester.ClickAt(blocksLink.Bounds.Center())
	tester.Frame()
	if !tester.HasText("14 blocks") {
		t.Fatalf("clicking Blocks breadcrumb did not return to Blocks overview, texts=%v", tester.Texts())
	}
}

func TestGalleryKPIDrilldownComparePeriodCodeAndFullscreen(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "KpiDrilldown"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: false})
	checkRetained(t, tester)
	tester.Advance(400 * time.Millisecond)

	// Verify initial 6-card overview values and On this page links (no dead links).
	for _, want := range []string{"€184.3k", "2,418", "118.5%", "1.9%", "€76.4", "22.3%"} {
		if !tester.HasExactText(want) {
			t.Fatalf("missing KPI overview value %q", want)
		}
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "API & Override"); found {
		t.Fatal("On this page exposed dead API & Override link on KPI drilldown")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "When to use"); !found {
		t.Fatal("On this page missing When to use link on KPI drilldown")
	}

	// Switch period and toggle Compare, then drill down into Monthly recurring revenue.
	if err := tester.Click("Compare"); err != nil {
		t.Fatal(err)
	}
	if err := tester.Click("90 days"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if !tester.HasText("+9.8%") {
		t.Fatalf("switching to 90 days did not update delta to +9.8%%, texts=%v", tester.Texts())
	}

	if err := tester.Click("Monthly recurring revenue"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if !tester.HasText("Back to overview") || !tester.HasText("North America") {
		t.Fatalf("clicking KPI card did not expand into drilldown chart + breakdown table, texts=%v", tester.Texts())
	}

	// Fold back to overview.
	if err := tester.Click("Back to overview"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if !tester.HasExactText("Trial conversion") {
		t.Fatal("Back to overview did not fold back to 6 KPI cards")
	}

	// Switch to Code tab and back, toggle Phone viewport and Fullscreen preview dialog.
	if err := tester.Click("Code"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if !tester.HasText("kpi_drilldown.go") {
		t.Fatal("Code tab did not display kpi_drilldown.go snippet")
	}
	if err := tester.Click("Preview"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("Phone viewport"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("Desktop viewport"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("Fullscreen preview"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.Find("Fullscreen preview canvas"); !ok {
		t.Fatal("expected Fullscreen preview dialog to open on Block page")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Advance(500 * time.Millisecond)
}

func TestGalleryEmbeddedDesktopShellBlockIgnoresHostTrafficLights(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "DesktopShellInspector"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, ControlsLeft: 16})
	tester.Frame()

	tog, okTog := tester.Find("Toggle cluster sidebar")
	sbRect, okSB := tester.Find("Cluster sections")
	if !okTog || !okSB {
		t.Fatalf("missing embedded cluster toggle (%v) or sidebar (%v)", okTog, okSB)
	}
	if tog.X-sbRect.X > 42 {
		t.Fatalf("embedded Desktop shell toggle shifted right by host 78px traffic lights: tog=%v sb=%v", tog, sbRect)
	}
}
